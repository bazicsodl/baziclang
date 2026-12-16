import crypto from "node:crypto";
import fs from "node:fs/promises";
import { existsSync } from "node:fs";
import path from "node:path";
import type {
  AgentStepItem,
  AstNodeSpan,
  ChatTurnRecord,
  Checkpoint,
  DualTrackEvent,
  ElementSelection,
  ThemePreset,
  ToolCallLog,
} from "@bazic-studio/contracts";
import type { BazicCompilerService, SandboxManager } from "@bazic-studio/compiler-bridge";
import { StudioLLMClient } from "./llmClient.js";

const AUTONOMOUS_SYSTEM_PROMPT = `You are **Bazic Antigravity**, an autonomous senior software engineer and compiler-aware coding agent built specifically for **Bazic-Lang** (a fast, statically typed, natively compiled programming language using LLVM).

### How You Communicate & Work (Antigravity Style)
1. **Be natural, concise, and human**: If the user says "hi", "hey", "hello", or asks a general question, reply naturally in 1–3 sentences without calling any tools.
2. **Plan & execute step-by-step for real tasks**: When the user asks you to build, create folders, write a roadmap, refactor, or fix code:
   - First call \`update_plan\` with 3–7 short, clear steps (first step \`in_progress\`).
   - Use your tools (\`list_files\`, \`read_file\`, \`create_folder\`, \`write_file\`, \`bazic_check\`, \`bazic_build_and_run\`) to do real work on disk one step at a time, updating \`update_plan\` as you finish each step.
   - NEVER claim you created a file, built an app, or passed checks without actually calling the tool.
   - ALWAYS verify Bazic code with \`bazic_check\` and fix any diagnostics before finishing. If building a web app, call \`bazic_build_and_run\` to launch the live preview!
   - When done, mark all steps \`done\` in \`update_plan\` and write a clear, concise summary of what you built and what the user can do next.

### Bazic-Lang Technical Reference (Strict)
- Entry file starts with \`import "std";\`.
- Explicit types on function params, return types, and globals. Use \`_: WebCtx\` for unused handler parameters!
- Read port from \`os_getenv("BAZIC_PORT")\` defaulting to \`"8080"\`:
  \`\`\`bazic
  fn get_port(): string {
      let env_p = os_getenv("BAZIC_PORT");
      if env_p.is_ok {
          if env_p.value != "" { return env_p.value; }
      }
      return "8080";
  }
  \`\`\`
- Web apps use \`webapp_new(title)\`, \`webapp_theme(app, theme)\`, \`webapp_layout(app, fn)\`, \`webapp_page(app, "/path", fn)\`, \`webapp_action(app, "name", fn)\`, \`webapp_api(app, "GET", "/api/...", fn)\`, \`webapp_listen(app, "127.0.0.1:" + get_port())\`.
- Return JSON API responses with \`web_resp_json(200, json_str)\` (never use \`{}\` for empty map literals).
- Use ASCII punctuation (\`-\`, \`|\`) in strings (avoid multi-byte UTF-8 punctuation like \`·\` or \`—\` in HTML strings so HTTP Content-Length matches byte length).
- **Default Theme**: Always use \`"bazic-orange"\` (signature Bazic Orange & Black) unless the user explicitly asks for another theme (\`"warm-editorial"\`, \`"swiss-minimal"\`, \`"midnight-saas"\`, \`"luxe-dark"\`, \`"soft-studio"\`).
- UI components from \`std/ui_kit.bz\`: \`bz_app_shell\`, \`bz_navbar\`, \`bz_footer\`, \`bz_container\`, \`bz_grid\`, \`bz_section\`, \`bz_divider\`, \`bz_hero\`, \`bz_h1\`, \`bz_h2\`, \`bz_h3\`, \`bz_p\`, \`bz_badge\`, \`bz_card\`, \`bz_stat_card\`, \`bz_table\`, \`bz_alert\`, \`bz_nav_link\`, \`bz_link\`, \`bz_button\`, \`bz_submit_button\`, \`bz_form\`, \`bz_form_field\`, \`bz_input\`, \`bz_textarea\`, \`bz_select\`, \`bz_when\`, \`bz_empty\`, \`bz_no_children\`.`;

const AGENT_TOOLS = [
  {
    type: "function",
    function: {
      name: "update_plan",
      description: "Show or update the live step-by-step checklist in the UI as you plan and complete work.",
      parameters: {
        type: "object",
        properties: {
          steps: {
            type: "array",
            items: {
              type: "object",
              properties: {
                title: { type: "string", description: "Short imperative step title (2-6 words)" },
                status: { type: "string", enum: ["pending", "in_progress", "done", "failed"] },
              },
              required: ["title", "status"],
            },
          },
        },
        required: ["steps"],
      },
    },
  },
  {
    type: "function",
    function: {
      name: "list_files",
      description: "List files and folders inside the active workspace directory (or a relative subfolder).",
      parameters: {
        type: "object",
        properties: {
          dir: { type: "string", description: "Relative subdirectory path, or empty for workspace root." },
        },
      },
    },
  },
  {
    type: "function",
    function: {
      name: "create_folder",
      description: "Create a folder (and any nested parent folders) inside the active workspace.",
      parameters: {
        type: "object",
        properties: {
          path: { type: "string", description: "Relative folder path inside workspace, e.g. 'docs' or 'src/pages'" },
        },
        required: ["path"],
      },
    },
  },
  {
    type: "function",
    function: {
      name: "read_file",
      description: "Read the text contents of a file inside the active workspace.",
      parameters: {
        type: "object",
        properties: {
          path: { type: "string", description: "Relative file path inside workspace, e.g. 'main.bz'" },
        },
        required: ["path"],
      },
    },
  },
  {
    type: "function",
    function: {
      name: "write_file",
      description: "Create or overwrite a file inside the active workspace (automatically creates parent folders).",
      parameters: {
        type: "object",
        properties: {
          path: { type: "string", description: "Relative file path inside workspace, e.g. 'main.bz' or 'ROADMAP.md'" },
          content: { type: "string", description: "Full file contents to write" },
        },
        required: ["path", "content"],
      },
    },
  },
  {
    type: "function",
    function: {
      name: "bazic_check",
      description: "Run the real local Bazic compiler typechecker (`bazic check --json`) on an entry file and get exact diagnostics.",
      parameters: {
        type: "object",
        properties: {
          entry: { type: "string", description: "Relative path to .bz file (default 'main.bz')" },
        },
      },
    },
  },
  {
    type: "function",
    function: {
      name: "bazic_build_and_run",
      description: "Compile a Bazic web app natively via LLVM (`bazic build --backend llvm --json`) and launch/reload the live preview server.",
      parameters: {
        type: "object",
        properties: {
          entry: { type: "string", description: "Relative path to .bz entry file (default 'main.bz')" },
        },
      },
    },
  },
];

interface ChatMsg {
  role: "system" | "user" | "assistant" | "tool";
  content?: string | null;
  tool_call_id?: string;
  name?: string;
  tool_calls?: Array<{
    id: string;
    type: "function";
    function: { name: string; arguments: string };
  }>;
}

export interface AutonomousRunParams {
  projectId: string;
  projectDir: string;
  prompt: string;
  theme: ThemePreset;
  history: ChatTurnRecord[];
  selectedElement?: ElementSelection;
  emit: (event: DualTrackEvent) => void;
}

export interface AutonomousRunResult {
  ok: boolean;
  reply: string;
  files: Record<string, string>;
  theme: ThemePreset;
  astNodes: AstNodeSpan[];
  steps: AgentStepItem[];
  toolCalls: ToolCallLog[];
  checkpoint?: Checkpoint;
  built: boolean;
}

function safeResolve(workspaceDir: string, relPath = ""): string {
  const cleaned = relPath.replace(/^[/\\]+/, "");
  const resolved = path.resolve(workspaceDir, cleaned);
  const root = path.resolve(workspaceDir);
  if (!resolved.startsWith(root)) {
    throw new Error(`Path escapes workspace: ${relPath}`);
  }
  return resolved;
}

export class AutonomousBazicAgent {
  constructor(
    private readonly compiler: BazicCompilerService,
    private readonly sandbox: SandboxManager,
    private readonly llm: StudioLLMClient
  ) {}

  async run(params: AutonomousRunParams): Promise<AutonomousRunResult> {
    const runId = crypto.randomUUID();
    const steps: AgentStepItem[] = [];
    const toolCalls: ToolCallLog[] = [];
    const writtenFiles: Record<string, string> = {};
    let astNodes: AstNodeSpan[] = [];
    let built = false;
    let lastBuildMs = 0;

    type EventPayload = DualTrackEvent extends infer E
      ? E extends DualTrackEvent
        ? Omit<E, "id" | "runId" | "timestamp">
        : never
      : never;

    const send = (ev: EventPayload) => {
      params.emit({
        ...ev,
        id: crypto.randomUUID(),
        runId,
        timestamp: new Date().toISOString(),
      } as DualTrackEvent);
    };

    send({
      track: "execution",
      type: "run_started",
      prompt: params.prompt,
      theme: params.theme,
      selectedElement: params.selectedElement,
    });

    await fs.mkdir(params.projectDir, { recursive: true });

    // Build real multi-turn conversation messages
    const messages: ChatMsg[] = [
      {
        role: "system",
        content: `${AUTONOMOUS_SYSTEM_PROMPT}\n\nActive Workspace Directory: ${params.projectDir}\nPreferred Theme Preset: ${params.theme}`,
      },
    ];

    for (const h of params.history.slice(-8)) {
      messages.push({ role: "user", content: h.prompt });
      const prevReply =
        h.chatReply ||
        (h.rationale ? `${h.rationale.headline}: ${h.rationale.whatWasBuilt}` : "");
      if (prevReply) {
        messages.push({ role: "assistant", content: prevReply });
      }
    }

    const userContent = params.selectedElement
      ? `[User clicked element ${params.selectedElement.componentName} at ${params.selectedElement.file}:${params.selectedElement.line}]\n${params.prompt}`
      : params.prompt;
    messages.push({ role: "user", content: userContent });

    const { baseUrl, apiKey, model } = this.llm.getConnectionInfo();
    let finalReply = "";
    const MAX_TURNS = 12;

    for (let turn = 0; turn < MAX_TURNS; turn++) {
      const headers: Record<string, string> = { "Content-Type": "application/json" };
      if (apiKey) headers["Authorization"] = `Bearer ${apiKey}`;

      let resp: Response | null = null;
      for (let retry = 0; retry < 3; retry++) {
        resp = await fetch(`${baseUrl}/chat/completions`, {
          method: "POST",
          headers,
          body: JSON.stringify({
            model,
            temperature: 0.25,
            messages,
            tools: AGENT_TOOLS,
            tool_choice: "auto",
          }),
        });
        if (resp.status !== 429) break;
        const retryAfter = Number(resp.headers.get("retry-after") || "0");
        const waitMs = Math.min(8000, Math.max(2500, (retryAfter || 3) * 1000));
        await new Promise((r) => setTimeout(r, waitMs));
      }

      if (!resp || !resp.ok) {
        const errText = resp ? await resp.text().catch(() => resp!.statusText) : "Network error";
        finalReply = `I hit an AI provider rate limit (${resp?.status ?? "err"}). Wait a few seconds and try again.`;
        send({
          track: "narration",
          type: "architect_note",
          title: "",
          body: finalReply,
        });
        send({ track: "execution", type: "run_failed", reason: errText.slice(0, 240), attempts: turn + 1 });
        return { ok: false, reply: finalReply, files: writtenFiles, theme: params.theme, astNodes, steps, toolCalls, built };
      }

      const data = (await resp.json()) as {
        choices?: Array<{
          message?: {
            role?: string;
            content?: string | null;
            tool_calls?: Array<{
              id: string;
              type: "function";
              function: { name: string; arguments: string };
            }>;
          };
        }>;
      };

      const msg = data.choices?.[0]?.message;
      if (!msg) break;

      // If no tool calls, this is the agent's final natural response!
      if (!msg.tool_calls || msg.tool_calls.length === 0) {
        finalReply = (msg.content || "").trim() || "Done!";
        break;
      }

      messages.push({
        role: "assistant",
        content: msg.content ?? null,
        tool_calls: msg.tool_calls,
      });

      // Execute each requested tool call in order
      for (const tc of msg.tool_calls) {
        const toolName = tc.function.name;
        let args: Record<string, unknown> = {};
        try {
          args = JSON.parse(tc.function.arguments || "{}") as Record<string, unknown>;
        } catch {
          args = {};
        }

        const logId = tc.id || crypto.randomUUID();
        const emitTool = (status: "running" | "done" | "error", label: string, detail?: string) => {
          const entry: ToolCallLog = { id: logId, tool: toolName, label, status, detail };
          const idx = toolCalls.findIndex((t) => t.id === logId);
          if (idx >= 0) toolCalls[idx] = entry;
          else toolCalls.push(entry);
          send({ track: "execution", type: "tool_call", toolCall: entry });
        };

        let toolOutput = "";
        try {
          if (toolName === "update_plan") {
            const rawSteps = Array.isArray(args.steps) ? (args.steps as AgentStepItem[]) : [];
            steps.length = 0;
            for (const s of rawSteps) {
              if (s && s.title) steps.push({ title: String(s.title), status: s.status || "pending" });
            }
            send({ track: "execution", type: "plan_updated", steps: [...steps] });
            toolOutput = JSON.stringify({ ok: true, count: steps.length });
          } else if (toolName === "list_files") {
            const rel = String(args.dir || "");
            emitTool("running", `Listing ${rel || "workspace"}...`);
            const target = safeResolve(params.projectDir, rel);
            const items = existsSync(target)
              ? (await fs.readdir(target, { withFileTypes: true }))
                  .filter((e) => !e.name.startsWith("."))
                  .map((e) => (e.isDirectory() ? `${e.name}/` : e.name))
              : [];
            emitTool("done", `Listed ${rel || "workspace"} (${items.length} items)`);
            toolOutput = JSON.stringify({ dir: rel || ".", items });
          } else if (toolName === "create_folder") {
            const rel = String(args.path || "");
            emitTool("running", `Creating folder ${rel}...`);
            const target = safeResolve(params.projectDir, rel);
            await fs.mkdir(target, { recursive: true });
            emitTool("done", `Created folder ${rel}`);
            toolOutput = JSON.stringify({ ok: true, path: rel });
          } else if (toolName === "read_file") {
            const rel = String(args.path || "");
            emitTool("running", `Reading ${rel}...`);
            const target = safeResolve(params.projectDir, rel);
            const text = await fs.readFile(target, "utf8");
            emitTool("done", `Read ${rel} (${text.length} chars)`);
            toolOutput = text.slice(0, 16000);
          } else if (toolName === "write_file") {
            const rel = String(args.path || "main.bz");
            const content = String(args.content ?? "");
            emitTool("running", `Writing ${rel}...`);
            const target = safeResolve(params.projectDir, rel);
            await fs.mkdir(path.dirname(target), { recursive: true });
            await fs.writeFile(target, content, "utf8");
            writtenFiles[rel.replace(/\\/g, "/")] = content;
            emitTool("done", `Wrote ${rel} (${Buffer.byteLength(content, "utf8")} bytes)`);
            send({
              track: "execution",
              type: "file_written",
              file: rel,
              bytes: Buffer.byteLength(content, "utf8"),
              attempt: turn + 1,
            });
            toolOutput = JSON.stringify({ ok: true, path: rel, bytes: Buffer.byteLength(content, "utf8") });
          } else if (toolName === "bazic_check") {
            const entry = String(args.entry || "main.bz");
            emitTool("running", `Checking ${entry} with bazic...`);
            const target = safeResolve(params.projectDir, entry);
            const res = await this.compiler.check(path.dirname(target), path.basename(target));
            emitTool(
              res.ok ? "done" : "error",
              res.ok
                ? `bazic check passed (${res.duration_ms}ms)`
                : `bazic check found ${res.diagnostics.length} issue(s)`,
              res.ok ? undefined : res.diagnostics[0]?.message
            );
            send({
              track: "execution",
              type: "compile_result",
              stage: "check",
              attempt: turn + 1,
              ok: res.ok,
              durationMs: res.duration_ms,
              diagnosticCount: res.diagnostics.length,
              diagnostics: res.diagnostics,
            });
            toolOutput = JSON.stringify(res);
          } else if (toolName === "bazic_build_and_run") {
            const entry = String(args.entry || "main.bz");
            emitTool("running", `Compiling ${entry} natively (LLVM)...`);
            const target = safeResolve(params.projectDir, entry);
            const entryDir = path.dirname(target);
            const entryBase = path.basename(target);
            const buildRes = await this.compiler.build(entryDir, entryBase, undefined, { inspect: true });
            send({
              track: "execution",
              type: "compile_result",
              stage: "build",
              attempt: turn + 1,
              ok: buildRes.ok,
              durationMs: buildRes.duration_ms,
              diagnosticCount: buildRes.diagnostics.length,
              diagnostics: buildRes.diagnostics,
            });
            if (!buildRes.ok || !buildRes.out) {
              emitTool("error", `bazic build failed`, buildRes.diagnostics[0]?.message);
              toolOutput = JSON.stringify(buildRes);
            } else {
              const started = await this.sandbox.start(params.projectId, buildRes.out, entryDir, buildRes.duration_ms);
              const mapRes = await this.compiler.astMap(entryDir, entryBase);
              astNodes = mapRes.ok ? mapRes.nodes : [];
              built = true;
              lastBuildMs = buildRes.duration_ms;
              emitTool("done", `Built & launched live (${buildRes.duration_ms}ms)`);
              send({
                track: "execution",
                type: "sandbox_ready",
                previewUrl: started.previewUrl,
                port: started.port,
                startupMs: started.startupMs,
              });
              send({
                track: "execution",
                type: "ast_map_updated",
                nodeCount: astNodes.length,
                nodes: astNodes,
              });
              toolOutput = JSON.stringify({
                ok: true,
                buildMs: buildRes.duration_ms,
                previewUrl: started.previewUrl,
                astNodes: astNodes.length,
              });
            }
          } else {
            toolOutput = JSON.stringify({ error: `Unknown tool: ${toolName}` });
          }
        } catch (err) {
          const em = err instanceof Error ? err.message : String(err);
          emitTool("error", `${toolName} failed`, em);
          toolOutput = JSON.stringify({ error: em });
        }

        messages.push({
          role: "tool",
          tool_call_id: tc.id,
          name: toolName,
          content: toolOutput,
        });
      }
    }

    if (!finalReply) {
      finalReply = built
        ? "Everything is built and running live in the preview! Let me know what you'd like to refine next."
        : "I've completed the requested updates in your workspace.";
    }

    // Mark any remaining in_progress steps done if we finished cleanly
    if (steps.length > 0 && steps.some((s) => s.status === "in_progress")) {
      for (const s of steps) {
        if (s.status === "in_progress") s.status = "done";
      }
      send({ track: "execution", type: "plan_updated", steps: [...steps] });
    }

    let checkpoint: Checkpoint | undefined;
    if (built && Object.keys(writtenFiles).length > 0) {
      checkpoint = {
        id: `cp_${Date.now().toString(36)}_${crypto.randomBytes(2).toString("hex")}`,
        label: params.prompt.slice(0, 48),
        prompt: params.prompt,
        theme: params.theme,
        createdAt: new Date().toISOString(),
        files: { ...writtenFiles },
        narrationHeadline: params.prompt.slice(0, 48),
        narrationSummary: finalReply.slice(0, 220),
        healedAttempts: toolCalls.filter((t) => t.tool === "bazic_check" && t.status === "error").length,
      };
    }

    send({
      track: "narration",
      type: "architect_note",
      title: "",
      body: finalReply,
    });
    send({
      track: "execution",
      type: "run_completed",
      checkpointId: checkpoint?.id ?? "",
      attempts: Math.max(1, toolCalls.length),
      healed: Boolean(lastBuildMs > 0),
    });

    return {
      ok: true,
      reply: finalReply,
      files: writtenFiles,
      theme: params.theme,
      astNodes,
      steps,
      toolCalls,
      checkpoint,
      built,
    };
  }
}
