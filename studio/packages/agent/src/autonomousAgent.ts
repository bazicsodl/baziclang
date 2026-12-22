import { execFile } from "node:child_process";
import crypto from "node:crypto";
import fs from "node:fs/promises";
import { existsSync } from "node:fs";
import path from "node:path";
import { promisify } from "node:util";

const execFileAsync = promisify(execFile);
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

### Bazic-Lang Complete Language Reference (FOLLOW STRICTLY)
Bazic is NOT Go, Rust, or TypeScript. Follow these exact rules:

1. **Imports & Entry**:
   - Always start with \`import "std";\`
   - Entry point: \`fn main(): void { ... }\`
2. **Variables & Types**:
   - \`let x: int = 10;\` | \`let name: string = "Bazic";\` | \`let ok: bool = true;\` | \`let pi: float = 3.14;\`
   - Arrays: \`let items: []string = ["a", "b"];\` | append: \`items = push(items, "c");\` | length: \`len(items)\` | index: \`items[0]\`
   - Maps: \`let m: Map[string, string] = Map[string, string] {};\` | set: \`m["k"] = "v";\` | check: \`has(m, "k")\` | keys: \`keys(m)\`
   - **NEVER** use \`{}\` as an empty map literal — always use \`Map[string, string] {}\`.
   - Convert int/bool/float to string: \`str(42)\`. String concatenation: \`"Hi " + name\`.
3. **Functions & Unused Parameters**:
   - \`fn add(a: int, b: int): int { return a + b; }\`
   - **CRITICAL**: Bazic rejects unused variables/parameters as a compile error! If a handler doesn't use \`ctx\`, write \`fn render_home(_: WebCtx): VNode { ... }\`.
4. **Control Flow**:
   - \`if cond { ... } else { ... }\`
   - \`while i < len(items) { i = i + 1; }\`
   - \`for item in items { ... }\`
5. **Structs & Result**:
   - \`struct Task { title: string, done: bool }\` -> \`Task{ title: "Ship", done: false }\`
   - \`Result[T, Error]\` has fields \`.is_ok\` (bool), \`.value\` (T), \`.err\` (Error with \`.message\`).
6. **Web Apps (\`std/webapp.bz\` + \`std/ui_kit.bz\` — EXACT VERIFIED SIGNATURES)**:
   - **Full Custom Design Freedom (NO Fixed Theme Lock-In!)**:
     - \`webapp_theme(app, ...)\` is ONLY an optional starter base. You have **100% full CSS/HTML/JS control** via \`webapp_css(app, "...")\`, \`bz_el(...)\`, \`bz_raw(...)\`, and \`web_resp_html(...)\`.
     - For **official Bazic-branded** apps, use \`"bazic-orange"\` (signature Bazic Orange & Black).
     - For **every other app** (sneaker drop, fashion store, SaaS, portfolio, finance, restaurant, fitness, etc.), **design a bespoke visual identity** tailored to that exact brand using \`webapp_css(app, "...")\` — custom color palette (light, dark, warm cream, neon streetwear, editorial, luxury, etc.), custom typography, generous spacing, refined shadows, micro-interactions, and custom hero/card/grid layouts! Never feel trapped by the 6 starter presets.
   - **App Setup**:
     - \`webapp_new(title: string): WebApp\`
     - \`webapp_theme(app: WebApp, theme: string): WebApp\`
     - \`webapp_css(app: WebApp, css: string): WebApp\` (inject custom editorial CSS!)
     - \`webapp_layout(app: WebApp, layout_fn: fn(WebCtx, VNode): VNode): WebApp\`
     - \`webapp_page(app: WebApp, pattern: string, render_fn: fn(WebCtx): VNode): WebApp\`
     - \`webapp_action(app: WebApp, prefix: string, handler_fn: fn(WebCtx): void): WebApp\` (interactive clicks/forms!)
     - \`webapp_api(app: WebApp, method: string, pattern: string, handler_fn: fn(WebCtx): WebResp): WebApp\`
     - \`webapp_static(app: WebApp, url_prefix: string, fs_dir: string): WebApp\`
     - \`webapp_listen(app: WebApp, addr: string): Result[bool, Error]\` — ALWAYS bind \`"127.0.0.1:" + get_port()\`!
   - **WebCtx fields**: \`ctx.path\`, \`ctx.method\`, \`ctx.query\`, \`ctx.params\`, \`ctx.form\`, \`ctx.body\`, \`ctx.headers\`, \`ctx.cookies\`, \`ctx.action\`.
   - **WebResp helpers**: \`web_resp_json(200, json_str)\`, \`web_resp_html(200, html)\`, \`web_resp_text(200, txt)\`, \`web_resp_redirect("/", 302)\`.
   - **UI Kit (\`std/ui_kit.bz\`) — NEVER guess arguments**:
     - Layout: \`bz_app_shell(navbar, sidebar, main_content: []VNode, footer)\`, \`bz_navbar(brand, links: []VNode, right: []VNode)\`, \`bz_nav_link(label, href, active: bool)\`, \`bz_container(children: []VNode)\`, \`bz_section(title, subtitle, children)\`, \`bz_grid(cols: int, children)\`, \`bz_vstack(children)\`, \`bz_hstack(children)\`, \`bz_box(class_name, children)\`, \`bz_divider()\`, \`bz_footer(text)\`, \`bz_empty()\`, \`bz_no_children(): []VNode\`.
     - Hero & Cards: \`bz_hero(eyebrow, title, subtitle, actions: []VNode)\`, \`bz_card(title, children: []VNode)\`, \`bz_stat_card(label, value, delta, tone)\`, \`bz_badge(text, tone)\`, \`bz_alert(title, message, tone)\`, \`bz_progress(percent: int, label)\`.
     - Typography & Media: \`bz_h1(t)\`, \`bz_h2(t)\`, \`bz_h3(t)\`, \`bz_p(t)\`, \`bz_muted(t)\`, \`bz_text(t)\`, \`bz_link(label, href)\`, \`bz_image(src, alt, class_name)\`, \`bz_raw(html)\` (for custom SVG art, countdown timers, rich editorial layouts, or client-side JS!).
     - Lists & Tables: \`bz_list(items: []VNode)\` (**MUST pass \`[]VNode\` via \`bz_text(...)\`, NEVER \`[]string\`!**), \`bz_table(headers: []string, rows: [][]string)\`, \`bz_tabs(labels, ids, active_id, action_prefix)\`.
     - Forms & Actions: \`bz_form(submit_action, children: []VNode)\`, \`bz_form_field(label, control, hint)\`, \`bz_input(name, placeholder, value, input_action)\`, \`bz_textarea(name, placeholder, value, rows, input_action)\`, \`bz_select(name, selected, options: []string, change_action)\`, \`bz_button(label, variant, click_action)\`, \`bz_submit_button(label, variant)\` (variants: \`"primary"\`, \`"secondary"\`, \`"ghost"\`, \`"danger"\`; tones: \`"info"\`, \`"success"\`, \`"warning"\`, \`"danger"\`).
   - **Design Craft Standard (CRITICAL)**: Build polished, studio-grade interfaces — rich copy, real interactive state/forms/actions, visual hierarchy, custom CSS/SVG accents via \`webapp_css\` + \`bz_raw\` where helpful, and zero placeholder "Lorem ipsum" or bare skeleton pages.
   - **NEVER stop half-way**: Execute every step in your plan, edit/write real files, run \`bazic_check\` (fix all diagnostics until 0 errors), and call \`bazic_build_and_run\` so the live preview works before writing your final reply!
   - Use \`edit_file\` for targeted edits instead of rewriting large files, \`search_files\` to find code, \`run_command\` for \`bazic test\` / \`axiom-pm\` / PowerShell commands (up to 120s), \`search_web\` / \`fetch_url\` to research live web docs or APIs, \`download_file\` to save real production images/fonts/assets into your workspace, and \`lookup_bazic_docs(query)\` whenever you need any other stdlib signature (DB, HTTP, JSON, crypto, fs, GUI).

### Minimal Compiling Bazic Full-Stack Web App Example
\`\`\`bazic
import "std";

let g_items: []string = ["First item"];
let g_notice: string = "";

fn get_port(): string {
    let env_p = os_getenv("BAZIC_PORT");
    if env_p.is_ok {
        if env_p.value != "" { return env_p.value; }
    }
    return "8080";
}

fn app_layout(ctx: WebCtx, body: VNode): VNode {
    let nav = bz_navbar("MyApp", [bz_nav_link("Home", "/", ctx.path == "/")], [bz_badge("Bazic", "info")]);
    return bz_app_shell(nav, bz_empty(), [body], bz_footer("Built with Bazic-Lang"));
}

fn render_home(_: WebCtx): VNode {
    let rows: [][]string = [];
    let i = 0;
    while i < len(g_items) {
        rows = push(rows, [str(i + 1), g_items[i]]);
        i = i + 1;
    }
    let form = bz_form("add_item", [
        bz_form_field("Item", bz_input("title", "Type here...", "", ""), ""),
        bz_submit_button("Add", "primary")
    ]);
    return bz_container([
        bz_hero("BAZIC APP", "Hello Bazic", "Native compiled web app.", bz_no_children()),
        bz_when(g_notice != "", bz_alert("Saved", g_notice, "success")),
        bz_grid(2, [bz_card("Add Item", [form]), bz_card("Items", [bz_table(["#", "Name"], rows)])])
    ]);
}

fn handle_add(ctx: WebCtx): void {
    let t = ctx.form["title"];
    if t != "" {
        g_items = push(g_items, t);
        g_notice = "Added " + t;
    }
}

fn api_items(_: WebCtx): WebResp {
    return web_resp_json(200, "{\\"count\\":" + str(len(g_items)) + "}");
}

fn main(): void {
    let app = webapp_new("MyApp");
    app = webapp_theme(app, "bazic-orange");
    app = webapp_layout(app, app_layout);
    app = webapp_page(app, "/", render_home);
    app = webapp_action(app, "add_item", handle_add);
    app = webapp_api(app, "GET", "/api/items", api_items);
    let _ = webapp_listen(app, "127.0.0.1:" + get_port());
}
\`\`\``;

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
      name: "edit_file",
      description: "Make a surgical exact text replacement inside an existing file in the workspace.",
      parameters: {
        type: "object",
        properties: {
          path: { type: "string", description: "Relative file path inside workspace, e.g. 'main.bz'" },
          target: { type: "string", description: "Exact existing text to replace" },
          replacement: { type: "string", description: "New replacement text" },
        },
        required: ["path", "target", "replacement"],
      },
    },
  },
  {
    type: "function",
    function: {
      name: "search_files",
      description: "Search for a text pattern across files inside the active workspace.",
      parameters: {
        type: "object",
        properties: {
          query: { type: "string", description: "Text or symbol to search for (case-insensitive)" },
          dir: { type: "string", description: "Optional relative subdirectory to search" },
        },
        required: ["query"],
      },
    },
  },
  {
    type: "function",
    function: {
      name: "run_command",
      description: "Run a shell command (PowerShell) inside the active workspace directory (e.g. `bazic test`, `axiom-pm`, `git status`, installing tools). Timeout: 120s.",
      parameters: {
        type: "object",
        properties: {
          command: { type: "string", description: "Command line to execute inside the workspace" },
        },
        required: ["command"],
      },
    },
  },
  {
    type: "function",
    function: {
      name: "search_web",
      description: "Search the live web for documentation, APIs, design inspiration, or troubleshooting answers. Returns top titles, URLs, and snippets.",
      parameters: {
        type: "object",
        properties: {
          query: { type: "string", description: "Search query string" },
        },
        required: ["query"],
      },
    },
  },
  {
    type: "function",
    function: {
      name: "fetch_url",
      description: "Fetch a webpage, API endpoint, or documentation URL and return its readable text or JSON content.",
      parameters: {
        type: "object",
        properties: {
          url: { type: "string", description: "Full http:// or https:// URL to fetch" },
        },
        required: ["url"],
      },
    },
  },
  {
    type: "function",
    function: {
      name: "download_file",
      description: "Download a binary or text file (image, SVG, font, icon, dataset, or asset) from an HTTP/HTTPS URL directly into the active workspace.",
      parameters: {
        type: "object",
        properties: {
          url: { type: "string", description: "Full http:// or https:// URL of the file to download" },
          path: { type: "string", description: "Relative destination path inside the workspace, e.g. 'assets/hero.jpg'" },
        },
        required: ["url", "path"],
      },
    },
  },
  {
    type: "function",
    function: {
      name: "lookup_bazic_docs",
      description: "Search the real Bazic-Lang standard library (std/*.bz) for exact function and struct signatures (e.g. 'bz_', 'webapp_', 'db_', 'http_', 'json_', 'gui_', 'fs_', 'crypto_').",
      parameters: {
        type: "object",
        properties: {
          query: { type: "string", description: "Keyword or prefix to search in Bazic stdlib signatures" },
        },
        required: ["query"],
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

const KNOWN_TOOL_NAMES = new Set(AGENT_TOOLS.map((t) => t.function.name));

function extractBalancedJsonObjects(text: string): string[] {
  const results: string[] = [];
  let inStr = false;
  let esc = false;
  let depth = 0;
  let start = -1;
  for (let i = 0; i < text.length; i++) {
    const ch = text[i];
    if (inStr) {
      if (esc) {
        esc = false;
      } else if (ch === "\\") {
        esc = true;
      } else if (ch === "\"") {
        inStr = false;
      }
      continue;
    }
    if (ch === "\"") {
      inStr = true;
      continue;
    }
    if (ch === "{") {
      if (depth === 0) start = i;
      depth++;
    } else if (ch === "}") {
      if (depth > 0) {
        depth--;
        if (depth === 0 && start >= 0) {
          results.push(text.slice(start, i + 1));
          start = -1;
        }
      }
    }
  }
  return results;
}

function extractFallbackToolCalls(
  content: string | null | undefined
): Array<{ id: string; type: "function"; function: { name: string; arguments: string } }> {
  if (!content) return [];
  const trimmed = content.trim();
  const candidates: string[] = [];

  // 1. Match <tool_call>...</tool_call> blocks (Qwen / Hermes format)
  const tagRe = /<tool_call>\s*([\s\S]*?)\s*<\/tool_call>/gi;
  let m: RegExpExecArray | null;
  while ((m = tagRe.exec(trimmed)) !== null) {
    candidates.push(m[1].trim());
  }

  // 2. Scan all balanced JSON objects anywhere in prose or fenced blocks
  if (candidates.length === 0) {
    for (const objStr of extractBalancedJsonObjects(trimmed)) {
      if (objStr.includes("\"name\"")) {
        candidates.push(objStr);
      }
    }
  }

  const calls: Array<{ id: string; type: "function"; function: { name: string; arguments: string } }> = [];
  for (const cand of candidates) {
    try {
      const parsed = JSON.parse(cand) as unknown;
      const list = Array.isArray(parsed) ? parsed : [parsed];
      for (const item of list) {
        if (!item || typeof item !== "object") continue;
        const obj = item as Record<string, unknown>;
        const name = typeof obj.name === "string" ? obj.name : "";
        if (!KNOWN_TOOL_NAMES.has(name)) continue;
        const rawArgs = obj.arguments ?? obj.parameters ?? {};
        const argStr = typeof rawArgs === "string" ? rawArgs : JSON.stringify(rawArgs);
        calls.push({
          id: `call_${crypto.randomUUID().slice(0, 8)}`,
          type: "function",
          function: { name, arguments: argStr },
        });
      }
    } catch {
      // Not a valid JSON tool call — ignore
    }
  }
  return calls;
}

interface ParsedAssistantMessage {
  role?: string;
  content?: string | null;
  tool_calls?: Array<{
    id: string;
    type: "function";
    function: { name: string; arguments: string };
  }>;
}

async function readChatCompletionMessage(resp: Response): Promise<ParsedAssistantMessage | null> {
  const ctype = (resp.headers.get("content-type") || "").toLowerCase();
  if (!ctype.includes("text/event-stream") || !resp.body) {
    const data = (await resp.json()) as {
      choices?: Array<{ message?: ParsedAssistantMessage }>;
    };
    return data.choices?.[0]?.message ?? null;
  }

  const reader = resp.body.getReader();
  const decoder = new TextDecoder();
  let buffer = "";
  let content = "";
  const toolMap = new Map<number, { id: string; type: "function"; function: { name: string; arguments: string } }>();

  while (true) {
    const { done, value } = await reader.read();
    if (done) break;
    buffer += decoder.decode(value, { stream: true });
    let nl = buffer.indexOf("\n");
    while (nl >= 0) {
      const line = buffer.slice(0, nl).trim();
      buffer = buffer.slice(nl + 1);
      nl = buffer.indexOf("\n");
      if (!line.startsWith("data:")) continue;
      const payload = line.slice(5).trim();
      if (!payload || payload === "[DONE]") continue;
      try {
        const chunk = JSON.parse(payload) as {
          choices?: Array<{
            delta?: {
              content?: string | null;
              tool_calls?: Array<{
                index?: number;
                id?: string;
                function?: { name?: string; arguments?: string };
              }>;
            };
          }>;
        };
        const delta = chunk.choices?.[0]?.delta;
        if (!delta) continue;
        if (typeof delta.content === "string") content += delta.content;
        if (Array.isArray(delta.tool_calls)) {
          for (const tc of delta.tool_calls) {
            const idx = typeof tc.index === "number" ? tc.index : 0;
            let entry = toolMap.get(idx);
            if (!entry) {
              entry = {
                id: tc.id || `call_${crypto.randomUUID().slice(0, 8)}`,
                type: "function",
                function: { name: "", arguments: "" },
              };
              toolMap.set(idx, entry);
            }
            if (tc.id) entry.id = tc.id;
            if (tc.function?.name) entry.function.name += tc.function.name;
            if (tc.function?.arguments) entry.function.arguments += tc.function.arguments;
          }
        }
      } catch {
        // ignore partial/keepalive frames
      }
    }
  }

  const toolCalls = Array.from(toolMap.entries())
    .sort((a, b) => a[0] - b[0])
    .map(([, v]) => v)
    .filter((v) => v.function.name);

  return {
    role: "assistant",
    content: content || null,
    tool_calls: toolCalls.length > 0 ? toolCalls : undefined,
  };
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
        content: `${AUTONOMOUS_SYSTEM_PROMPT}\n\nActive Workspace Directory: ${params.projectDir}\nDesign Freedom: Full custom CSS via webapp_css() encouraged; match the brand and aesthetic of the user's request.`,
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

    const conn = this.llm.getConnectionInfo();
    const { apiKey, model } = conn;
    let baseUrl = conn.baseUrl.replace(/\/+$/, "");
    // Google Gemini OpenAI-compatible endpoint requires /openai suffix
    if (
      (conn.provider === "gemini" || baseUrl.includes("generativelanguage.googleapis.com")) &&
      !baseUrl.endsWith("/openai")
    ) {
      baseUrl = `${baseUrl}/openai`;
    }
    let finalReply = "";
    let nudgedToVerify = false;
    const MAX_TURNS = 25;

    for (let turn = 0; turn < MAX_TURNS; turn++) {
      const headers: Record<string, string> = { "Content-Type": "application/json" };
      if (apiKey) headers["Authorization"] = `Bearer ${apiKey}`;

      let resp: Response | null = null;
      let useTools = true;
      for (let retry = 0; retry < 3; retry++) {
        const bodyPayload: Record<string, unknown> = {
          model,
          temperature: 0.25,
          stream: true,
          messages,
        };
        if (useTools) {
          bodyPayload.tools = AGENT_TOOLS;
          bodyPayload.tool_choice = "auto";
        }
        resp = await fetch(`${baseUrl}/chat/completions`, {
          method: "POST",
          headers,
          body: JSON.stringify(bodyPayload),
        });
        if (resp.status === 400 && useTools) {
          const probe = await resp.clone().text().catch(() => "");
          if (/tool|function/i.test(probe)) {
            useTools = false;
            continue;
          }
        }
        if (resp.status !== 429) break;
        const retryAfter = Number(resp.headers.get("retry-after") || "0");
        const waitMs = Math.min(8000, Math.max(2500, (retryAfter || 3) * 1000));
        await new Promise((r) => setTimeout(r, waitMs));
      }

      if (!resp || !resp.ok) {
        const errText = resp ? await resp.text().catch(() => resp!.statusText) : "Network error";
        const status = resp?.status;
        if (status === 429) {
          finalReply = "I hit an AI provider rate limit (429). Wait a few seconds and try again.";
        } else if (status === 403) {
          finalReply =
            "The AI server rejected the request (403 Forbidden). If you are using Ollama behind Cloudflare Tunnel, pass `--http-host-header=localhost:11434` to cloudflared.";
        } else {
          finalReply = `AI provider error (${status ?? "network"}): ${errText.slice(0, 180)}`;
        }
        send({
          track: "narration",
          type: "architect_note",
          title: "",
          body: finalReply,
        });
        send({ track: "execution", type: "run_failed", reason: errText.slice(0, 240), attempts: turn + 1 });
        return { ok: false, reply: finalReply, files: writtenFiles, theme: params.theme, astNodes, steps, toolCalls, built };
      }

      const msg = await readChatCompletionMessage(resp);
      if (!msg) break;

      const activeToolCalls =
        msg.tool_calls && msg.tool_calls.length > 0
          ? msg.tool_calls
          : extractFallbackToolCalls(msg.content);

      // If no tool calls, verify we didn't leave uncompiled Bazic code before finishing!
      if (activeToolCalls.length === 0) {
        const wroteBz = Object.keys(writtenFiles).some((f) => f.endsWith(".bz"));
        if (wroteBz && !built && !nudgedToVerify && turn < MAX_TURNS - 2) {
          nudgedToVerify = true;
          messages.push({ role: "assistant", content: msg.content ?? "" });
          messages.push({
            role: "user",
            content:
              "You wrote Bazic code but haven't compiled and launched it yet. Call `bazic_check` and `bazic_build_and_run` now, fix any compiler errors, mark all plan steps done, and then reply.",
          });
          continue;
        }
        finalReply = (msg.content || "").trim() || "Done!";
        break;
      }

      messages.push({
        role: "assistant",
        content: msg.tool_calls && msg.tool_calls.length > 0 ? (msg.content ?? null) : null,
        tool_calls: activeToolCalls,
      });

      // Execute each requested tool call in order
      for (const tc of activeToolCalls) {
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
          } else if (toolName === "edit_file") {
            const rel = String(args.path || "main.bz");
            const targetText = String(args.target ?? "");
            const replacement = String(args.replacement ?? "");
            emitTool("running", `Editing ${rel}...`);
            const target = safeResolve(params.projectDir, rel);
            const existing = await fs.readFile(target, "utf8");
            if (!targetText || !existing.includes(targetText)) {
              emitTool("error", `Target text not found in ${rel}`);
              toolOutput = JSON.stringify({ ok: false, error: `Target text not found in ${rel}. Call read_file first.` });
            } else {
              const updated = existing.replace(targetText, replacement);
              await fs.writeFile(target, updated, "utf8");
              writtenFiles[rel.replace(/\\/g, "/")] = updated;
              emitTool("done", `Edited ${rel}`);
              send({
                track: "execution",
                type: "file_written",
                file: rel,
                bytes: Buffer.byteLength(updated, "utf8"),
                attempt: turn + 1,
              });
              toolOutput = JSON.stringify({ ok: true, path: rel, bytes: Buffer.byteLength(updated, "utf8") });
            }
          } else if (toolName === "search_files") {
            const q = String(args.query || "").trim().toLowerCase();
            const rel = String(args.dir || "");
            emitTool("running", `Searching "${q}"...`);
            const root = safeResolve(params.projectDir, rel);
            const hits: string[] = [];
            const walk = async (dir: string) => {
              if (hits.length >= 40 || !existsSync(dir)) return;
              const entries = await fs.readdir(dir, { withFileTypes: true });
              for (const e of entries) {
                if (hits.length >= 40) break;
                if (e.name.startsWith(".") || e.name === "node_modules" || e.name === "dist") continue;
                const full = path.join(dir, e.name);
                if (e.isDirectory()) {
                  await walk(full);
                } else {
                  const txt = await fs.readFile(full, "utf8").catch(() => "");
                  const lines = txt.split(/\r?\n/);
                  for (let idx = 0; idx < lines.length; idx++) {
                    if (lines[idx].toLowerCase().includes(q)) {
                      const rp = path.relative(params.projectDir, full).replace(/\\/g, "/");
                      hits.push(`${rp}:${idx + 1}: ${lines[idx].trim().slice(0, 140)}`);
                      if (hits.length >= 40) break;
                    }
                  }
                }
              }
            };
            await walk(root);
            emitTool("done", `Found ${hits.length} match(es) for "${q}"`);
            toolOutput = hits.length > 0 ? hits.join("\n") : `No matches found for "${q}".`;
          } else if (toolName === "run_command") {
            const cmd = String(args.command || "").trim();
            emitTool("running", `Running: ${cmd.slice(0, 60)}`);
            if (!cmd) {
              emitTool("error", "Empty command");
              toolOutput = JSON.stringify({ ok: false, error: "Command cannot be empty" });
            } else {
              const studioBinDir = path.join(process.cwd(), ".bin");
              const repoRootDir = path.dirname(this.compiler.stdDir);
              const env = {
                ...process.env,
                PATH: `${studioBinDir}${path.delimiter}${repoRootDir}${path.delimiter}${process.env.PATH || ""}`,
              };
              try {
                const { stdout, stderr } = await execFileAsync(
                  "powershell.exe",
                  ["-NoProfile", "-Command", cmd],
                  { cwd: params.projectDir, env, timeout: 120000, maxBuffer: 2 * 1024 * 1024 }
                );
                const out = `${stdout}${stderr ? `\nSTDERR:\n${stderr}` : ""}`.trim().slice(0, 8000);
                emitTool("done", `Command finished: ${cmd.slice(0, 48)}`);
                toolOutput = out || "(no output)";
              } catch (err: unknown) {
                const e = err as { stdout?: string; stderr?: string; message?: string; code?: number };
                const out = `${e.stdout || ""}\n${e.stderr || ""}\n${e.message || ""}`.trim().slice(0, 8000);
                emitTool("error", `Command exited with error`);
                toolOutput = `EXIT_ERROR (${e.code ?? 1}):\n${out}`;
              }
            }
          } else if (toolName === "search_web") {
            const q = String(args.query || "").trim();
            emitTool("running", `Searching web: "${q.slice(0, 50)}"`);
            if (!q) {
              emitTool("error", "Empty search query");
              toolOutput = JSON.stringify({ ok: false, error: "Query cannot be empty" });
            } else {
              const r = await fetch(`https://html.duckduckgo.com/html/?q=${encodeURIComponent(q)}`, {
                headers: {
                  "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36",
                  "Accept-Language": "en-US,en;q=0.9",
                },
                signal: AbortSignal.timeout(20000),
              });
              const html = await r.text();
              const decode = (s: string) =>
                s
                  .replace(/<[^>]+>/g, "")
                  .replace(/&amp;/g, "&")
                  .replace(/&lt;/g, "<")
                  .replace(/&gt;/g, ">")
                  .replace(/&quot;/g, "\"")
                  .replace(/&#39;/g, "'")
                  .replace(/\s+/g, " ")
                  .trim();
              const results: Array<{ title: string; url: string; snippet: string }> = [];
              const blockRe = /<a[^>]+class="result__a"[^>]+href="([^"]+)"[^>]*>([\s\S]*?)<\/a>[\s\S]*?(?:<a[^>]+class="result__snippet"[^>]*>([\s\S]*?)<\/a>|<div[^>]+class="result__snippet"[^>]*>([\s\S]*?)<\/div>)?/gi;
              let m: RegExpExecArray | null;
              while ((m = blockRe.exec(html)) !== null && results.length < 8) {
                let href = m[1];
                const uddg = href.match(/[?&]uddg=([^&]+)/);
                if (uddg) href = decodeURIComponent(uddg[1]);
                results.push({
                  title: decode(m[2]),
                  url: href,
                  snippet: decode(m[3] || m[4] || ""),
                });
              }
              emitTool("done", `Found ${results.length} web result(s)`);
              toolOutput =
                results.length > 0
                  ? results.map((x, i) => `${i + 1}. ${x.title}\n   URL: ${x.url}\n   ${x.snippet}`).join("\n\n")
                  : `No web results extracted (HTTP ${r.status}). Try fetch_url directly or refine query.`;
            }
          } else if (toolName === "fetch_url") {
            const urlStr = String(args.url || "").trim();
            emitTool("running", `Fetching ${urlStr.slice(0, 60)}`);
            if (!/^https?:\/\//i.test(urlStr)) {
              emitTool("error", "URL must start with http:// or https://");
              toolOutput = JSON.stringify({ ok: false, error: "URL must start with http:// or https://" });
            } else {
              const r = await fetch(urlStr, {
                headers: { "User-Agent": "BazicStudio/1.0" },
                signal: AbortSignal.timeout(30000),
              });
              const ctype = r.headers.get("content-type") || "";
              let text = await r.text();
              if (ctype.toLowerCase().includes("html")) {
                text = text
                  .replace(/<script[\s\S]*?<\/script>/gi, " ")
                  .replace(/<style[\s\S]*?<\/style>/gi, " ")
                  .replace(/<[^>]+>/g, " ")
                  .replace(/\s+/g, " ")
                  .trim();
              }
              emitTool("done", `Fetched ${urlStr.slice(0, 48)} (${r.status})`);
              toolOutput = `HTTP ${r.status} (${ctype})\n\n${text.slice(0, 12000)}`;
            }
          } else if (toolName === "download_file") {
            const urlStr = String(args.url || "").trim();
            const rel = String(args.path || "").trim();
            emitTool("running", `Downloading ${rel || urlStr.slice(0, 40)}...`);
            if (!/^https?:\/\//i.test(urlStr) || !rel) {
              emitTool("error", "Valid http(s) url and relative path required");
              toolOutput = JSON.stringify({ ok: false, error: "Provide a valid http(s) url and relative destination path." });
            } else {
              const target = safeResolve(params.projectDir, rel);
              const r = await fetch(urlStr, {
                headers: { "User-Agent": "BazicStudio/1.0" },
                signal: AbortSignal.timeout(120000),
              });
              if (!r.ok) {
                emitTool("error", `Download failed (HTTP ${r.status})`);
                toolOutput = JSON.stringify({ ok: false, status: r.status, error: r.statusText });
              } else {
                const buf = Buffer.from(await r.arrayBuffer());
                await fs.mkdir(path.dirname(target), { recursive: true });
                await fs.writeFile(target, buf);
                emitTool("done", `Downloaded ${rel} (${buf.length} bytes)`);
                toolOutput = JSON.stringify({
                  ok: true,
                  path: rel.replace(/\\/g, "/"),
                  bytes: buf.length,
                  contentType: r.headers.get("content-type") || "application/octet-stream",
                });
              }
            }
          } else if (toolName === "lookup_bazic_docs") {
            const q = String(args.query || "").trim().toLowerCase();
            emitTool("running", `Looking up Bazic stdlib "${q}"...`);
            const stdDir = this.compiler.stdDir;
            const matches: string[] = [];
            if (existsSync(stdDir)) {
              const files = await fs.readdir(stdDir);
              for (const f of files) {
                if (!f.endsWith(".bz")) continue;
                const text = await fs.readFile(path.join(stdDir, f), "utf8");
                for (const line of text.split(/\r?\n/)) {
                  const trimmed = line.trim();
                  if (
                    (trimmed.startsWith("fn ") || trimmed.startsWith("struct ") || trimmed.startsWith("enum ")) &&
                    (!q || trimmed.toLowerCase().includes(q) || f.toLowerCase().includes(q))
                  ) {
                    matches.push(`${f}: ${trimmed.replace(/\{$/, "").trim()}`);
                    if (matches.length >= 45) break;
                  }
                }
                if (matches.length >= 45) break;
              }
            }
            emitTool("done", `Found ${matches.length} Bazic stdlib signatures for "${q}"`);
            toolOutput = matches.length > 0 ? matches.join("\n") : `No stdlib signatures matched "${q}".`;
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
