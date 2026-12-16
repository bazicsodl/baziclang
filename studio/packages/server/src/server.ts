import crypto from "node:crypto";
import fs from "node:fs/promises";
import { existsSync, readFileSync, mkdirSync, writeFileSync } from "node:fs";
import http from "node:http";
import os from "node:os";
import path from "node:path";
import type {
  AstNodeSpan,
  ChatTurnRecord,
  Checkpoint,
  ConversationSummary,
  DualTrackEvent,
  FileTreeEntry,
  FolderBrowseResult,
  GenerateRequest,
  ProjectState,
  PublicStudioSettings,
  RestoreCheckpointResponse,
  StudioSettings,
  ThemePreset,
} from "@bazic-studio/contracts";
import { BazicCompilerService, SandboxManager } from "@bazic-studio/compiler-bridge";
import { AutonomousBazicAgent, DualTrackAgentLoop, StudioLLMClient } from "@bazic-studio/agent";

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
  workspaceDir: string;
  theme: ThemePreset;
  files: Record<string, string>;
  astNodes: AstNodeSpan[];
  messages: ChatTurnRecord[];
  checkpoints: Checkpoint[];
  activeCheckpointId: string | null;
  updatedAt: string;
}

interface PersistedState {
  settings: StudioSettings;
  projects: StoredProject[];
}

function sendJSON(res: http.ServerResponse, status: number, payload: unknown): void {
  const body = JSON.stringify(payload);
  res.writeHead(status, {
    "Content-Type": "application/json; charset=utf-8",
    "Access-Control-Allow-Origin": "*",
    "Access-Control-Allow-Methods": "GET,POST,PATCH,DELETE,OPTIONS",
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

const IGNORED_DIRS = new Set([
  "node_modules",
  ".git",
  ".bazic",
  ".studio-build",
  ".studio-data",
  "dist",
  ".bin",
]);

async function buildFileTree(rootDir: string, currentDir = rootDir, depth = 0): Promise<FileTreeEntry[]> {
  if (depth > 4 || !existsSync(currentDir)) return [];
  let entries;
  try {
    entries = await fs.readdir(currentDir, { withFileTypes: true });
  } catch {
    return [];
  }
  const result: FileTreeEntry[] = [];
  const sorted = entries.sort((a, b) => {
    if (a.isDirectory() && !b.isDirectory()) return -1;
    if (!a.isDirectory() && b.isDirectory()) return 1;
    return a.name.localeCompare(b.name);
  });

  for (const ent of sorted) {
    if (IGNORED_DIRS.has(ent.name)) continue;
    const full = path.join(currentDir, ent.name);
    const rel = path.relative(rootDir, full).replace(/\\/g, "/");
    if (ent.isDirectory()) {
      const children = await buildFileTree(rootDir, full, depth + 1);
      result.push({ name: ent.name, path: full, relativePath: rel, type: "dir", children });
    } else if (ent.isFile()) {
      let size = 0;
      try {
        size = (await fs.stat(full)).size;
      } catch {
        // ignore
      }
      result.push({ name: ent.name, path: full, relativePath: rel, type: "file", size });
    }
  }
  return result;
}

async function loadBazicFilesFromDir(dir: string): Promise<Record<string, string>> {
  const out: Record<string, string> = {};
  if (!existsSync(dir)) return out;
  try {
    const entries = await fs.readdir(dir, { withFileTypes: true });
    for (const ent of entries) {
      if (ent.isFile() && ent.name.endsWith(".bz")) {
        const content = await fs.readFile(path.join(dir, ent.name), "utf8");
        out[ent.name] = content;
      }
    }
  } catch {
    // ignore
  }
  return out;
}

function maskKey(k: string): string {
  if (!k) return "";
  if (k.length <= 8) return "••••";
  return `${k.slice(0, 4)}••••${k.slice(-4)}`;
}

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
  const stateFile = path.join(projectsRoot, ".studio-state.json");
  const webDistDir = opts.webDistDir ?? path.join(repoRoot, "studio", "apps", "web", "dist");
  const host = opts.host ?? "127.0.0.1";
  const requestedPort = opts.port ?? 4170;
  const defaultDocsDir = existsSync(path.join(os.homedir(), "Documents"))
    ? path.join(os.homedir(), "Documents")
    : os.homedir();

  const compiler = new BazicCompilerService({
    repoRoot,
    bazicBin: opts.bazicBin,
    clangPath: opts.clangPath,
    defaultBackend: "llvm",
  });
  const sandbox = new SandboxManager();
  const llm = new StudioLLMClient();
  const agent = new DualTrackAgentLoop(compiler, sandbox, llm);
  const autonomousAgent = new AutonomousBazicAgent(compiler, sandbox, llm);

  let settings: StudioSettings = {
    provider: llm.activeProvider,
    apiKey: "",
    baseUrl:
      llm.activeProvider === "gemini"
        ? "https://generativelanguage.googleapis.com/v1beta"
        : "https://api.openai.com/v1",
    model: llm.activeProvider === "gemini" ? "gemini-2.5-flash" : "gpt-4o-mini",
    defaultWorkspaceRoot: defaultDocsDir,
  };

  const projects = new Map<string, StoredProject>();

  function getDefaultProjectDir(id: string): string {
    const safe = id.replace(/[^a-zA-Z0-9_-]/g, "_");
    return path.join(projectsRoot, safe);
  }

  function loadPersistedState(): void {
    if (!existsSync(stateFile)) return;
    try {
      const raw = JSON.parse(readFileSync(stateFile, "utf8")) as Partial<PersistedState>;
      if (raw.settings) {
        settings = { ...settings, ...raw.settings };
        llm.updateConfig({
          provider: settings.provider,
          apiKey: settings.apiKey,
          baseUrl: settings.baseUrl,
          model: settings.model,
        });
      }
      if (Array.isArray(raw.projects)) {
        for (const p of raw.projects) {
          if (p && p.id) {
            projects.set(p.id, {
              ...p,
              workspaceDir: p.workspaceDir || getDefaultProjectDir(p.id),
              messages: Array.isArray(p.messages) ? p.messages : [],
              checkpoints: Array.isArray(p.checkpoints) ? p.checkpoints : [],
              astNodes: Array.isArray(p.astNodes) ? p.astNodes : [],
              files: p.files || {},
              updatedAt: p.updatedAt || new Date().toISOString(),
            });
          }
        }
      }
    } catch {
      // ignore corrupted state file
    }
  }

  function savePersistedState(): void {
    try {
      mkdirSync(path.dirname(stateFile), { recursive: true });
      const payload: PersistedState = {
        settings,
        projects: Array.from(projects.values()),
      };
      writeFileSync(stateFile, JSON.stringify(payload, null, 2), "utf8");
    } catch {
      // best effort
    }
  }

  loadPersistedState();

  function getOrCreateProject(id: string, workspaceDir?: string, name?: string, theme?: ThemePreset): StoredProject {
    let p = projects.get(id);
    if (!p) {
      const dir = workspaceDir ? path.resolve(workspaceDir) : getDefaultProjectDir(id);
      p = {
        id,
        name: name || (id === "default" ? "New Bazic App" : id),
        workspaceDir: dir,
        theme: theme || "bazic-orange",
        files: {},
        astNodes: [],
        messages: [],
        checkpoints: [],
        activeCheckpointId: null,
        updatedAt: new Date().toISOString(),
      };
      projects.set(id, p);
      savePersistedState();
    }
    return p;
  }

  function toPublicSettings(): PublicStudioSettings {
    return {
      provider: settings.provider,
      hasApiKey: Boolean(settings.apiKey || llm.mode === "live"),
      apiKeyPreview: maskKey(settings.apiKey),
      baseUrl: settings.baseUrl,
      model: settings.model,
      defaultWorkspaceRoot: settings.defaultWorkspaceRoot,
      llmMode: llm.mode,
    };
  }

  function toConversationSummary(p: StoredProject): ConversationSummary {
    return {
      id: p.id,
      title: p.name,
      workspaceDir: p.workspaceDir,
      theme: p.theme,
      updatedAt: p.updatedAt,
      messageCount: p.messages.length,
      checkpointCount: p.checkpoints.length,
    };
  }

  async function toProjectState(p: StoredProject): Promise<ProjectState> {
    const diskFiles = await loadBazicFilesFromDir(p.workspaceDir);
    const mergedFiles = Object.keys(diskFiles).length > 0 ? { ...p.files, ...diskFiles } : p.files;
    p.files = mergedFiles;
    return {
      id: p.id,
      name: p.name,
      workspaceDir: p.workspaceDir,
      theme: p.theme,
      files: mergedFiles,
      astNodes: p.astNodes,
      messages: p.messages,
      checkpoints: p.checkpoints,
      activeCheckpointId: p.activeCheckpointId,
      sandbox: sandbox.getStatus(p.id),
      llmMode: llm.mode,
      llmProvider: llm.activeProvider,
    };
  }

  const server = http.createServer(async (req, res) => {
    try {
      const url = new URL(req.url || "/", `http://${req.headers.host || "127.0.0.1"}`);
      const pathname = url.pathname;

      if (req.method === "OPTIONS") {
        res.writeHead(204, {
          "Access-Control-Allow-Origin": "*",
          "Access-Control-Allow-Methods": "GET,POST,PATCH,DELETE,OPTIONS",
          "Access-Control-Allow-Headers": "Content-Type",
        });
        res.end();
        return;
      }

      if (pathname === "/api/health") {
        sendJSON(res, 200, { ok: true, llmMode: llm.mode, llmProvider: llm.activeProvider });
        return;
      }

      // Settings API
      if (pathname === "/api/settings") {
        if (req.method === "GET") {
          sendJSON(res, 200, toPublicSettings());
          return;
        }
        if (req.method === "POST") {
          const body = await readJSONBody<Partial<StudioSettings>>(req);
          settings = {
            ...settings,
            provider: body.provider ?? settings.provider,
            apiKey: body.apiKey !== undefined ? body.apiKey : settings.apiKey,
            baseUrl: body.baseUrl !== undefined ? body.baseUrl : settings.baseUrl,
            model: body.model !== undefined ? body.model : settings.model,
            defaultWorkspaceRoot: body.defaultWorkspaceRoot ?? settings.defaultWorkspaceRoot,
          };
          llm.updateConfig({
            provider: settings.provider,
            apiKey: settings.apiKey,
            baseUrl: settings.baseUrl,
            model: settings.model,
          });
          savePersistedState();
          sendJSON(res, 200, toPublicSettings());
          return;
        }
      }

      // Filesystem & Directory Access APIs
      if (pathname === "/api/fs/browse" && req.method === "GET") {
        const reqDir = url.searchParams.get("dir") || settings.defaultWorkspaceRoot || defaultDocsDir;
        const resolved = path.resolve(reqDir);
        const parent = path.dirname(resolved);
        const directories: Array<{ name: string; path: string }> = [];
        try {
          const entries = await fs.readdir(resolved, { withFileTypes: true });
          for (const ent of entries) {
            if (ent.isDirectory() && !ent.name.startsWith(".")) {
              directories.push({ name: ent.name, path: path.join(resolved, ent.name) });
            }
          }
          directories.sort((a, b) => a.name.localeCompare(b.name));
        } catch {
          // ignore unreadable dir
        }
        const out: FolderBrowseResult = {
          currentDir: resolved,
          parentDir: parent !== resolved ? parent : null,
          directories,
        };
        sendJSON(res, 200, out);
        return;
      }

      if (pathname === "/api/fs/tree" && req.method === "GET") {
        const dir = url.searchParams.get("dir");
        if (!dir) {
          sendJSON(res, 400, { error: "dir query parameter is required" });
          return;
        }
        const resolved = path.resolve(dir);
        await fs.mkdir(resolved, { recursive: true });
        const tree = await buildFileTree(resolved);
        sendJSON(res, 200, { dir: resolved, entries: tree });
        return;
      }

      if (pathname === "/api/fs/read" && req.method === "GET") {
        const filePath = url.searchParams.get("path");
        if (!filePath) {
          sendJSON(res, 400, { error: "path query parameter is required" });
          return;
        }
        const resolved = path.resolve(filePath);
        const st = await fs.stat(resolved);
        if (st.size > 512 * 1024) {
          sendJSON(res, 413, { error: "File too large to open in editor (>512 KB)" });
          return;
        }
        const content = await fs.readFile(resolved, "utf8");
        sendJSON(res, 200, { path: resolved, content });
        return;
      }

      if (pathname === "/api/fs/write" && req.method === "POST") {
        const body = await readJSONBody<{ path: string; content: string }>(req);
        if (!body.path || typeof body.content !== "string") {
          sendJSON(res, 400, { error: "path and content are required" });
          return;
        }
        const resolved = path.resolve(body.path);
        await fs.mkdir(path.dirname(resolved), { recursive: true });
        await fs.writeFile(resolved, body.content, "utf8");
        sendJSON(res, 200, { ok: true, path: resolved, bytes: Buffer.byteLength(body.content, "utf8") });
        return;
      }

      if (pathname === "/api/fs/mkdir" && req.method === "POST") {
        const body = await readJSONBody<{ path: string }>(req);
        if (!body.path) {
          sendJSON(res, 400, { error: "path is required" });
          return;
        }
        const resolved = path.resolve(body.path);
        await fs.mkdir(resolved, { recursive: true });
        sendJSON(res, 200, { ok: true, path: resolved });
        return;
      }

      // Conversations Collection API
      if (pathname === "/api/conversations") {
        if (req.method === "GET") {
          if (projects.size === 0) {
            getOrCreateProject("default");
          }
          const list = Array.from(projects.values())
            .sort((a, b) => b.updatedAt.localeCompare(a.updatedAt))
            .map(toConversationSummary);
          sendJSON(res, 200, { conversations: list });
          return;
        }
        if (req.method === "POST") {
          const body = await readJSONBody<{ name?: string; workspaceDir?: string; theme?: ThemePreset }>(req);
          const id = `chat_${Date.now().toString(36)}_${crypto.randomBytes(2).toString("hex")}`;
          const created = getOrCreateProject(id, body.workspaceDir, body.name || "New Bazic App", body.theme || "bazic-orange");
          await fs.mkdir(created.workspaceDir, { recursive: true });
          sendJSON(res, 201, await toProjectState(created));
          return;
        }
      }

      // Live Preview Reverse-Proxy: /preview/:id/*
      const previewMatch = pathname.match(/^\/preview\/([^/]+)(\/.*)?$/);
      if (previewMatch) {
        const projectId = decodeURIComponent(previewMatch[1]);
        const subPath = (previewMatch[2] || "/") + url.search;
        await sandbox.proxyRequest(projectId, req, res, subPath);
        return;
      }

      // Conversation & Project API routes (`/api/conversations/:id/*` and `/api/projects/:id/*`)
      const projMatch = pathname.match(/^\/api\/(?:projects|conversations)\/([^/]+)(?:\/(.*))?$/);
      if (projMatch) {
        const projectId = decodeURIComponent(projMatch[1]);
        const sub = projMatch[2] || "";

        if (req.method === "DELETE" && sub === "") {
          await sandbox.stop(projectId);
          projects.delete(projectId);
          savePersistedState();
          sendJSON(res, 200, { ok: true });
          return;
        }

        const project = getOrCreateProject(projectId);

        if (req.method === "GET" && sub === "") {
          sendJSON(res, 200, await toProjectState(project));
          return;
        }

        if (req.method === "PATCH" && sub === "") {
          const body = await readJSONBody<{ name?: string; workspaceDir?: string; theme?: ThemePreset }>(req);
          if (body.name && body.name.trim()) project.name = body.name.trim();
          if (body.theme) project.theme = body.theme;
          if (body.workspaceDir && body.workspaceDir.trim()) {
            project.workspaceDir = path.resolve(body.workspaceDir.trim());
            await fs.mkdir(project.workspaceDir, { recursive: true });
            project.files = await loadBazicFilesFromDir(project.workspaceDir);
          }
          project.updatedAt = new Date().toISOString();
          savePersistedState();
          sendJSON(res, 200, await toProjectState(project));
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

        // POST /api/conversations/:id/build — compile & launch current workspace main.bz directly
        if (req.method === "POST" && sub === "build") {
          const entryPath = path.join(project.workspaceDir, "main.bz");
          if (!existsSync(entryPath)) {
            sendJSON(res, 400, { error: "No main.bz found in this workspace directory." });
            return;
          }
          const buildRes = await compiler.build(project.workspaceDir, "main.bz", undefined, { inspect: true });
          if (!buildRes.ok || !buildRes.out) {
            sendJSON(res, 422, { ok: false, diagnostics: buildRes.diagnostics });
            return;
          }
          const started = await sandbox.start(projectId, buildRes.out, project.workspaceDir, buildRes.duration_ms);
          const mapRes = await compiler.astMap(project.workspaceDir, "main.bz");
          project.astNodes = mapRes.ok ? mapRes.nodes : [];
          project.files = await loadBazicFilesFromDir(project.workspaceDir);
          project.updatedAt = new Date().toISOString();
          savePersistedState();
          sendJSON(res, 200, {
            ok: true,
            buildMs: buildRes.duration_ms,
            previewUrl: started.previewUrl,
            project: await toProjectState(project),
          });
          return;
        }

        // POST /api/conversations/:id/generate (Dual-Track SSE stream)
        if (req.method === "POST" && sub === "generate") {
          const body = await readJSONBody<GenerateRequest>(req);
          if (!body.prompt || !body.prompt.trim()) {
            sendJSON(res, 400, { error: "prompt is required" });
            return;
          }

          const promptText = body.prompt.trim();
          const diskFiles = await loadBazicFilesFromDir(project.workspaceDir);
          const currentFiles =
            Object.keys(diskFiles).length > 0
              ? { ...project.files, ...diskFiles }
              : Object.keys(project.files).length > 0
                ? project.files
                : undefined;

          res.writeHead(200, {
            "Content-Type": "text/event-stream; charset=utf-8",
            "Cache-Control": "no-cache, no-transform",
            Connection: "keep-alive",
            "Access-Control-Allow-Origin": "*",
          });

          const turn: ChatTurnRecord = {
            runId: crypto.randomUUID(),
            prompt: promptText,
            theme: body.theme || project.theme,
            createdAt: new Date().toISOString(),
            selectedElement: body.selectedElement,
            status: "running",
            steps: [],
            toolCalls: [],
            healNotes: [],
            executionLogs: [],
            healedCount: 0,
          };

          const writeSSE = (event: DualTrackEvent) => {
            turn.runId = event.runId;
            if (event.track === "narration") {
              if (event.type === "plan_announced") {
                turn.planHeadline = event.headline;
                turn.planSummary = event.summary;
              } else if (event.type === "architect_note") {
                turn.chatReply = event.body;
              } else if (event.type === "healing_explained") {
                turn.healNotes.push(event.message);
              } else if (event.type === "design_rationale") {
                turn.rationale = {
                  headline: event.headline,
                  whatWasBuilt: event.whatWasBuilt,
                  whyStructuredThisWay: event.whyStructuredThisWay,
                  nextSuggestions: event.nextSuggestions,
                };
              }
            } else {
              if (event.type === "plan_updated") {
                turn.steps = event.steps;
              } else if (event.type === "tool_call") {
                if (!turn.toolCalls) turn.toolCalls = [];
                const idx = turn.toolCalls.findIndex((t) => t.id === event.toolCall.id);
                if (idx >= 0) turn.toolCalls[idx] = event.toolCall;
                else turn.toolCalls.push(event.toolCall);
              } else if (event.type === "file_written") {
                turn.executionLogs.push(`Wrote ${event.file} (${event.bytes} bytes, attempt ${event.attempt})`);
              } else if (event.type === "compile_started") {
                turn.executionLogs.push(`bazic ${event.stage} --json (attempt ${event.attempt}/${event.maxAttempts})`);
              } else if (event.type === "compile_result") {
                turn.executionLogs.push(
                  `bazic ${event.stage}: ${event.ok ? "PASSED" : `FAILED (${event.diagnosticCount} diagnostic)`} in ${event.durationMs}ms`
                );
                if (event.stage === "build" && event.ok) turn.buildMs = event.durationMs;
              } else if (event.type === "self_heal_attempt") {
                turn.healedCount += 1;
                turn.executionLogs.push(`Self-heal retry ${event.attempt}/${event.maxAttempts}: ${event.summary}`);
              } else if (event.type === "sandbox_ready") {
                turn.executionLogs.push(`Native binary live on port ${event.port} (${event.startupMs}ms)`);
              } else if (event.type === "ast_map_updated") {
                turn.executionLogs.push(`Indexed ${event.nodeCount} AST nodes for click-to-edit`);
              } else if (event.type === "run_completed") {
                turn.status = "done";
              } else if (event.type === "run_failed") {
                turn.status = "failed";
                turn.executionLogs.push(`Failed: ${event.reason}`);
              }
            }
            res.write(`data: ${JSON.stringify(event)}\n\n`);
          };

          let runOk = false;
          const useAutonomous =
            !body.seedSource &&
            llm.mode === "live" &&
            llm.activeProvider !== "gemini";

          if (useAutonomous) {
            const autoRes = await autonomousAgent.run({
              projectId,
              projectDir: project.workspaceDir,
              prompt: promptText,
              theme: body.theme || project.theme,
              history: project.messages,
              selectedElement: body.selectedElement,
              emit: writeSSE,
            });
            runOk = autoRes.ok;
            if (Object.keys(autoRes.files).length > 0) {
              project.files = { ...project.files, ...autoRes.files };
            }
            if (autoRes.astNodes.length > 0) {
              project.astNodes = autoRes.astNodes;
            }
            if (autoRes.checkpoint) {
              project.checkpoints.unshift(autoRes.checkpoint);
              project.activeCheckpointId = autoRes.checkpoint.id;
            }
            if (project.messages.length === 0) {
              project.name = promptText.slice(0, 36);
            }
          } else {
            const result = await agent.run({
              projectId,
              projectDir: project.workspaceDir,
              prompt: promptText,
              theme: body.theme,
              currentFiles,
              selectedElement: body.selectedElement,
              seedSource: body.seedSource,
              emit: writeSSE,
            });
            runOk = result.ok;
            if (result.ok && result.checkpoint) {
              project.files = result.files;
              project.theme = result.theme;
              project.astNodes = result.astNodes;
              project.checkpoints.unshift(result.checkpoint);
              project.activeCheckpointId = result.checkpoint.id;
              if (project.messages.length === 0 && result.checkpoint.narrationHeadline) {
                project.name = result.checkpoint.narrationHeadline;
              }
            }
          }
          project.messages.push(turn);
          project.updatedAt = new Date().toISOString();
          savePersistedState();

          res.write(`event: done\ndata: ${JSON.stringify({ ok: runOk, project: await toProjectState(project) })}\n\n`);
          res.end();
          return;
        }

        // POST /api/conversations/:id/checkpoints/:cpId/restore
        const restoreMatch = sub.match(/^checkpoints\/([^/]+)\/restore$/);
        if (req.method === "POST" && restoreMatch) {
          const cpId = decodeURIComponent(restoreMatch[1]);
          const cp = project.checkpoints.find((c) => c.id === cpId);
          if (!cp) {
            sendJSON(res, 404, { error: `Checkpoint '${cpId}' not found` });
            return;
          }

          await compiler.ensureProjectWorkspace(project.workspaceDir);
          for (const [relPath, content] of Object.entries(cp.files)) {
            const abs = path.join(project.workspaceDir, relPath);
            await fs.mkdir(path.dirname(abs), { recursive: true });
            await fs.writeFile(abs, content, "utf8");
          }

          const buildRes = await compiler.build(project.workspaceDir, "main.bz", undefined, { inspect: true });
          if (!buildRes.ok || !buildRes.out) {
            sendJSON(res, 500, { error: "Failed to recompile checkpoint", diagnostics: buildRes.diagnostics });
            return;
          }
          await sandbox.start(projectId, buildRes.out, project.workspaceDir, buildRes.duration_ms);
          const mapRes = await compiler.astMap(project.workspaceDir, "main.bz");

          project.files = { ...cp.files };
          project.theme = cp.theme;
          project.astNodes = mapRes.ok ? mapRes.nodes : [];
          project.activeCheckpointId = cp.id;
          project.updatedAt = new Date().toISOString();
          savePersistedState();

          const response: RestoreCheckpointResponse = {
            ok: true,
            checkpoint: cp,
            project: await toProjectState(project),
          };
          sendJSON(res, 200, response);
          return;
        }
      }

      // Serve built Web IDE assets
      if (existsSync(webDistDir)) {
        const rel = pathname === "/" ? "index.html" : pathname.replace(/^\/+/, "");
        const candidate = path.join(webDistDir, rel);
        const safePath =
          candidate.startsWith(webDistDir) && existsSync(candidate)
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
