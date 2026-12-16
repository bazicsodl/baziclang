import fs from "node:fs/promises";
import { existsSync } from "node:fs";
import http from "node:http";
import path from "node:path";
import type {
  AstNodeSpan,
  Checkpoint,
  DualTrackEvent,
  GenerateRequest,
  ProjectState,
  RestoreCheckpointResponse,
  ThemePreset,
} from "@bazic-studio/contracts";
import { BazicCompilerService, SandboxManager } from "@bazic-studio/compiler-bridge";
import { DualTrackAgentLoop, StudioLLMClient } from "@bazic-studio/agent";

export interface StudioServerOptions {
  repoRoot: string;
  projectsRoot?: string;
  webDistDir?: string;
  port?: number;
  host?: string;
  bazicBin?: string;
  clangPath?: string;
}

interface StoredProject {
  id: string;
  name: string;
  theme: ThemePreset;
  files: Record<string, string>;
  astNodes: AstNodeSpan[];
  checkpoints: Checkpoint[];
  activeCheckpointId: string | null;
}

function sendJSON(res: http.ServerResponse, status: number, payload: unknown): void {
  const body = JSON.stringify(payload);
  res.writeHead(status, {
    "Content-Type": "application/json; charset=utf-8",
    "Access-Control-Allow-Origin": "*",
    "Access-Control-Allow-Methods": "GET,POST,OPTIONS",
    "Access-Control-Allow-Headers": "Content-Type",
    "Cache-Control": "no-store",
  });
  res.end(body);
}

async function readJSONBody<T>(req: http.IncomingMessage): Promise<T> {
  const chunks: Buffer[] = [];
  for await (const chunk of req) {
    chunks.push(Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk));
  }
  const raw = Buffer.concat(chunks).toString("utf8").trim();
  if (!raw) return {} as T;
  return JSON.parse(raw) as T;
}

const MIME_TYPES: Record<string, string> = {
  ".html": "text/html; charset=utf-8",
  ".js": "application/javascript; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".json": "application/json; charset=utf-8",
  ".svg": "image/svg+xml",
  ".png": "image/png",
  ".ico": "image/x-icon",
};

export interface StudioServerInstance {
  server: http.Server;
  compiler: BazicCompilerService;
  sandbox: SandboxManager;
  listen: () => Promise<{ host: string; port: number; url: string }>;
  close: () => Promise<void>;
}

export function createStudioServer(opts: StudioServerOptions): StudioServerInstance {
  const repoRoot = path.resolve(opts.repoRoot);
  const projectsRoot = path.resolve(opts.projectsRoot ?? path.join(repoRoot, "studio", ".projects"));
  const webDistDir = opts.webDistDir ?? path.join(repoRoot, "studio", "apps", "web", "dist");
  const host = opts.host ?? "127.0.0.1";
  const requestedPort = opts.port ?? 4170;

  const compiler = new BazicCompilerService({
    repoRoot,
    bazicBin: opts.bazicBin,
    clangPath: opts.clangPath,
    defaultBackend: "llvm",
  });
  const sandbox = new SandboxManager();
  const llm = new StudioLLMClient();
  const agent = new DualTrackAgentLoop(compiler, sandbox, llm);

  const projects = new Map<string, StoredProject>();

  function getProjectDir(id: string): string {
    const safe = id.replace(/[^a-zA-Z0-9_-]/g, "_");
    return path.join(projectsRoot, safe);
  }

  function getOrCreateProject(id: string): StoredProject {
    let p = projects.get(id);
    if (!p) {
      p = {
        id,
        name: id === "default" ? "My Bazic App" : id,
        theme: "warm-editorial",
        files: {},
        astNodes: [],
        checkpoints: [],
        activeCheckpointId: null,
      };
      projects.set(id, p);
    }
    return p;
  }

  function toProjectState(p: StoredProject): ProjectState {
    return {
      id: p.id,
      name: p.name,
      theme: p.theme,
      files: p.files,
      astNodes: p.astNodes,
      checkpoints: p.checkpoints,
      activeCheckpointId: p.activeCheckpointId,
      sandbox: sandbox.getStatus(p.id),
      llmMode: llm.mode,
    };
  }

  const server = http.createServer(async (req, res) => {
    try {
      const url = new URL(req.url || "/", `http://${req.headers.host || "127.0.0.1"}`);
      const pathname = url.pathname;

      if (req.method === "OPTIONS") {
        res.writeHead(204, {
          "Access-Control-Allow-Origin": "*",
          "Access-Control-Allow-Methods": "GET,POST,OPTIONS",
          "Access-Control-Allow-Headers": "Content-Type",
        });
        res.end();
        return;
      }

      if (pathname === "/api/health") {
        sendJSON(res, 200, { ok: true, llmMode: llm.mode });
        return;
      }

      // Live Preview Reverse-Proxy: /preview/:id/*
      const previewMatch = pathname.match(/^\/preview\/([^/]+)(\/.*)?$/);
      if (previewMatch) {
        const projectId = decodeURIComponent(previewMatch[1]);
        const subPath = (previewMatch[2] || "/") + url.search;
        await sandbox.proxyRequest(projectId, req, res, subPath);
        return;
      }

      // Project API routes
      const projMatch = pathname.match(/^\/api\/projects\/([^/]+)(?:\/(.*))?$/);
      if (projMatch) {
        const projectId = decodeURIComponent(projMatch[1]);
        const sub = projMatch[2] || "";
        const project = getOrCreateProject(projectId);
        const projectDir = getProjectDir(projectId);

        if (req.method === "GET" && sub === "") {
          sendJSON(res, 200, toProjectState(project));
          return;
        }

        if (req.method === "GET" && sub === "checkpoints") {
          sendJSON(res, 200, { checkpoints: project.checkpoints, activeCheckpointId: project.activeCheckpointId });
          return;
        }

        if (req.method === "GET" && sub === "ast-map") {
          sendJSON(res, 200, { ok: true, nodes: project.astNodes });
          return;
        }

        // POST /api/projects/:id/generate (Dual-Track SSE stream)
        if (req.method === "POST" && sub === "generate") {
          const body = await readJSONBody<GenerateRequest>(req);
          if (!body.prompt || !body.prompt.trim()) {
            sendJSON(res, 400, { error: "prompt is required" });
            return;
          }

          res.writeHead(200, {
            "Content-Type": "text/event-stream; charset=utf-8",
            "Cache-Control": "no-cache, no-transform",
            Connection: "keep-alive",
            "Access-Control-Allow-Origin": "*",
          });

          const writeSSE = (event: DualTrackEvent) => {
            res.write(`data: ${JSON.stringify(event)}\n\n`);
          };

          const result = await agent.run({
            projectId,
            projectDir,
            prompt: body.prompt.trim(),
            theme: body.theme,
            currentFiles: Object.keys(project.files).length > 0 ? project.files : undefined,
            selectedElement: body.selectedElement,
            seedSource: body.seedSource,
            emit: writeSSE,
          });

          if (result.ok && result.checkpoint) {
            project.files = result.files;
            project.theme = result.theme;
            project.astNodes = result.astNodes;
            project.checkpoints.unshift(result.checkpoint);
            project.activeCheckpointId = result.checkpoint.id;
          }

          res.write(`event: done\ndata: ${JSON.stringify({ ok: result.ok, project: toProjectState(project) })}\n\n`);
          res.end();
          return;
        }

        // POST /api/projects/:id/checkpoints/:cpId/restore
        const restoreMatch = sub.match(/^checkpoints\/([^/]+)\/restore$/);
        if (req.method === "POST" && restoreMatch) {
          const cpId = decodeURIComponent(restoreMatch[1]);
          const cp = project.checkpoints.find((c) => c.id === cpId);
          if (!cp) {
            sendJSON(res, 404, { error: `Checkpoint '${cpId}' not found` });
            return;
          }

          await compiler.ensureProjectWorkspace(projectDir);
          for (const [relPath, content] of Object.entries(cp.files)) {
            const abs = path.join(projectDir, relPath);
            await fs.mkdir(path.dirname(abs), { recursive: true });
            await fs.writeFile(abs, content, "utf8");
          }

          const buildRes = await compiler.build(projectDir, "main.bz", undefined, { inspect: true });
          if (!buildRes.ok || !buildRes.out) {
            sendJSON(res, 500, { error: "Failed to recompile checkpoint", diagnostics: buildRes.diagnostics });
            return;
          }
          await sandbox.start(projectId, buildRes.out, projectDir, buildRes.duration_ms);
          const mapRes = await compiler.astMap(projectDir, "main.bz");

          project.files = { ...cp.files };
          project.theme = cp.theme;
          project.astNodes = mapRes.ok ? mapRes.nodes : [];
          project.activeCheckpointId = cp.id;

          const response: RestoreCheckpointResponse = {
            ok: true,
            checkpoint: cp,
            project: toProjectState(project),
          };
          sendJSON(res, 200, response);
          return;
        }
      }

      // Serve built Web IDE assets if available
      if (existsSync(webDistDir)) {
        const rel = pathname === "/" ? "index.html" : pathname.replace(/^\/+/, "");
        const candidate = path.join(webDistDir, rel);
        const safePath = candidate.startsWith(webDistDir) && existsSync(candidate)
          ? candidate
          : path.join(webDistDir, "index.html");
        if (existsSync(safePath)) {
          const ext = path.extname(safePath).toLowerCase();
          const data = await fs.readFile(safePath);
          res.writeHead(200, { "Content-Type": MIME_TYPES[ext] || "application/octet-stream" });
          res.end(data);
          return;
        }
      }

      sendJSON(res, 404, { error: "Not found" });
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      if (!res.headersSent) {
        sendJSON(res, 500, { error: msg });
      } else {
        res.end();
      }
    }
  });

  return {
    server,
    compiler,
    sandbox,
    listen: () =>
      new Promise((resolve, reject) => {
        server.once("error", reject);
        server.listen(requestedPort, host, () => {
          const addr = server.address();
          const port = typeof addr === "object" && addr ? addr.port : requestedPort;
          resolve({ host, port, url: `http://${host}:${port}` });
        });
      }),
    close: async () => {
      await sandbox.stopAll();
      await new Promise<void>((resolve) => server.close(() => resolve()));
    },
  };
}
