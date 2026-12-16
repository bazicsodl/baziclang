import crypto from "node:crypto";
import fs from "node:fs/promises";
import path from "node:path";
import type {
  AstNodeSpan,
  Checkpoint,
  CompilerDiagnostic,
  DualTrackEvent,
  ElementSelection,
  ThemePreset,
} from "@bazic-studio/contracts";
import type { BazicCompilerService, SandboxManager } from "@bazic-studio/compiler-bridge";
import { inferThemeFromPrompt } from "./bazicContext.js";
import { StudioLLMClient } from "./llmClient.js";

export interface RunAgentParams {
  projectId: string;
  projectDir: string;
  prompt: string;
  theme?: ThemePreset;
  currentFiles?: Record<string, string>;
  selectedElement?: ElementSelection;
  /** Optional broken/custom seed source to force real compiler self-healing */
  seedSource?: string;
  maxHealRetries?: number;
  emit: (event: DualTrackEvent) => void;
}

export interface RunAgentResult {
  ok: boolean;
  files: Record<string, string>;
  theme: ThemePreset;
  astNodes: AstNodeSpan[];
  checkpoint?: Checkpoint;
  attempts: number;
  healed: boolean;
  previewUrl?: string;
  port?: number;
  error?: string;
}

const CALM_HEAL_MESSAGES = [
  "Double-checking the page connections and adjusting a small detail so everything fits together smoothly.",
  "Refining one of the screen components to make sure every button and data field lines up cleanly.",
  "Running a final polish pass on the layout before launching your live preview.",
];

function isConversationalOnly(prompt: string, selectedElement?: ElementSelection): boolean {
  if (selectedElement) return false;
  const p = prompt.trim().toLowerCase();
  if (!p) return true;
  // Pure greetings / short social messages
  if (/^(hi|hey|hello|yo|sup|hiya|heyy+|hii+|good\s+(morning|afternoon|evening)|how\s+are\s+you|what'?s\s+up|thanks|thank\s+you|ok|okay|cool|nice|awesome|test|testing)[\s!?.]*$/i.test(p)) {
    return true;
  }
  // Explicit build/code action verbs -> always build
  if (/\b(build|create|make|generate|design|add|change|update|edit|fix|refactor|switch|remove|delete|style|theme|page|website|app|dashboard|form|button|api|route|store|booking|portfolio|landing)\b/i.test(p)) {
    return false;
  }
  // Short questions or general chat without build intent
  if (p.length < 140 && (/^(what|who|why|how|can you|do you|tell me|explain)\b/i.test(p) || p.endsWith("?"))) {
    return true;
  }
  return false;
}

export class DualTrackAgentLoop {
  constructor(
    private readonly compiler: BazicCompilerService,
    private readonly sandbox: SandboxManager,
    private readonly llm: StudioLLMClient
  ) {}

  async run(params: RunAgentParams): Promise<RunAgentResult> {
    const runId = crypto.randomUUID();
    const maxRetries = params.maxHealRetries ?? 3;
    const maxAttempts = maxRetries + 1; // 1 initial + up to 3 automatic self-heal retries
    const theme = params.theme ?? inferThemeFromPrompt(params.prompt, "bazic-orange");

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

    // Track A: run started
    send({
      track: "execution",
      type: "run_started",
      prompt: params.prompt,
      theme,
      selectedElement: params.selectedElement,
    });

    // Natural conversational turn (greetings / questions) — reply naturally without rebuilding!
    if (!params.seedSource && isConversationalOnly(params.prompt, params.selectedElement)) {
      const reply = await this.llm.chat({
        prompt: params.prompt,
        workspaceDir: params.projectDir,
        hasExistingApp: Boolean(params.currentFiles && Object.keys(params.currentFiles).length > 0),
      });
      send({
        track: "narration",
        type: "architect_note",
        title: "",
        body: reply,
      });
      send({
        track: "execution",
        type: "run_completed",
        checkpointId: "",
        attempts: 0,
        healed: false,
      });
      return {
        ok: true,
        files: params.currentFiles ?? {},
        theme,
        astNodes: [],
        attempts: 0,
        healed: false,
      };
    }

    // Track B: plain-English architectural plan
    send({
      track: "narration",
      type: "plan_announced",
      headline: params.selectedElement
        ? `Refining the ${params.selectedElement.componentName.replace(/^bz_/, "")} component`
        : "Designing your full-stack app",
      summary: params.selectedElement
        ? `I'm making a targeted update to the element you selected while keeping the rest of your app intact.`
        : `I'm structuring your pages, interactive forms, and backend routes using the ${theme} studio design system.`,
      highlights: [
        `Applying the ${theme} visual design system`,
        "Verifying every screen and route through the Bazic compiler",
        "Launching a live interactive preview you can click to edit",
      ],
    });

    await this.compiler.ensureProjectWorkspace(params.projectDir, `studio_${params.projectId.replace(/[^a-z0-9_]/gi, "_")}`);

    // Initial generation (or optional seedSource for self-healing verification)
    const generated = await this.llm.generate({
      prompt: params.prompt,
      theme,
      currentFiles: params.currentFiles,
      selectedElement: params.selectedElement,
    });

    const files: Record<string, string> = { ...generated.files };
    if (params.seedSource !== undefined) {
      files["main.bz"] = params.seedSource;
    }

    let attempt = 1;
    let healed = false;
    let lastDiagnostics: CompilerDiagnostic[] = [];
    let buildOutExe: string | undefined;
    let lastBuildMs = 0;

    while (attempt <= maxAttempts) {
      // Write all project files to disk
      for (const [relPath, content] of Object.entries(files)) {
        const abs = path.join(params.projectDir, relPath);
        await fs.mkdir(path.dirname(abs), { recursive: true });
        await fs.writeFile(abs, content, "utf8");
        send({
          track: "execution",
          type: "file_written",
          file: relPath,
          bytes: Buffer.byteLength(content, "utf8"),
          attempt,
        });
      }

      // 1. Real `bazic check --json`
      send({
        track: "execution",
        type: "compile_started",
        stage: "check",
        attempt,
        maxAttempts,
      });
      const checkRes = await this.compiler.check(params.projectDir, "main.bz");
      send({
        track: "execution",
        type: "compile_result",
        stage: "check",
        attempt,
        ok: checkRes.ok,
        durationMs: checkRes.duration_ms,
        diagnosticCount: checkRes.diagnostics.length,
        diagnostics: checkRes.diagnostics,
      });

      if (!checkRes.ok) {
        lastDiagnostics = checkRes.diagnostics;
        if (attempt > maxRetries) {
          break;
        }
        send({
          track: "execution",
          type: "self_heal_attempt",
          attempt,
          maxAttempts: maxRetries,
          diagnosticCount: checkRes.diagnostics.length,
          summary: `Feeding ${checkRes.diagnostics.length} structured diagnostic(s) back to agent`,
        });
        // Track B: calm, plain-English narration (NEVER raw diagnostics!)
        send({
          track: "narration",
          type: "healing_explained",
          attempt,
          message: CALM_HEAL_MESSAGES[(attempt - 1) % CALM_HEAL_MESSAGES.length],
        });

        const fix = await this.llm.heal({
          prompt: params.prompt,
          theme,
          currentSource: files["main.bz"] || "",
          diagnostics: checkRes.diagnostics,
          attempt,
        });
        files["main.bz"] = fix.source;
        healed = true;
        attempt += 1;
        continue;
      }

      // 2. Real `bazic build --backend llvm --json` (with BAZIC_STUDIO_INSPECT=1)
      send({
        track: "execution",
        type: "compile_started",
        stage: "build",
        attempt,
        maxAttempts,
      });
      const buildRes = await this.compiler.build(params.projectDir, "main.bz", undefined, {
        inspect: true,
      });
      send({
        track: "execution",
        type: "compile_result",
        stage: "build",
        attempt,
        ok: buildRes.ok,
        durationMs: buildRes.duration_ms,
        diagnosticCount: buildRes.diagnostics.length,
        diagnostics: buildRes.diagnostics,
      });

      if (!buildRes.ok) {
        lastDiagnostics = buildRes.diagnostics;
        if (attempt > maxRetries) {
          break;
        }
        send({
          track: "execution",
          type: "self_heal_attempt",
          attempt,
          maxAttempts: maxRetries,
          diagnosticCount: buildRes.diagnostics.length,
          summary: `Build failed; feeding ${buildRes.diagnostics.length} diagnostic(s) back to agent`,
        });
        send({
          track: "narration",
          type: "healing_explained",
          attempt,
          message: CALM_HEAL_MESSAGES[(attempt - 1) % CALM_HEAL_MESSAGES.length],
        });

        const fix = await this.llm.heal({
          prompt: params.prompt,
          theme,
          currentSource: files["main.bz"] || "",
          diagnostics: buildRes.diagnostics,
          attempt,
        });
        files["main.bz"] = fix.source;
        healed = true;
        attempt += 1;
        continue;
      }

      buildOutExe = buildRes.out;
      lastBuildMs = buildRes.duration_ms;
      break;
    }

    if (!buildOutExe) {
      const reason = `Could not compile cleanly after ${maxRetries} automatic repair attempts.`;
      send({
        track: "execution",
        type: "run_failed",
        reason,
        attempts: attempt,
      });
      send({
        track: "narration",
        type: "architect_note",
        title: "Need a quick adjustment",
        body: "I wasn't able to finalize this change automatically. Try rephrasing what you'd like on the screen, or restore your previous checkpoint on the left.",
      });
      return {
        ok: false,
        files,
        theme,
        astNodes: [],
        attempts: attempt,
        healed,
        error: `${reason} Last diagnostic: ${lastDiagnostics[0]?.message ?? "unknown"}`,
      };
    }

    // 3. Hot-reload real native sandbox
    send({
      track: "execution",
      type: "sandbox_reloading",
      message: "Starting compiled native Bazic server...",
    });
    const started = await this.sandbox.start(
      params.projectId,
      buildOutExe,
      params.projectDir,
      lastBuildMs
    );
    send({
      track: "execution",
      type: "sandbox_ready",
      previewUrl: started.previewUrl,
      port: started.port,
      startupMs: started.startupMs,
    });

    // 4. Fetch exact AST map from `bazic ast-map --json`
    const mapRes = await this.compiler.astMap(params.projectDir, "main.bz");
    const astNodes = mapRes.ok ? mapRes.nodes : [];
    send({
      track: "execution",
      type: "ast_map_updated",
      nodeCount: astNodes.length,
      nodes: astNodes,
    });

    // 5. Create immutable checkpoint
    const checkpoint: Checkpoint = {
      id: `cp_${Date.now().toString(36)}_${crypto.randomBytes(2).toString("hex")}`,
      label: generated.narration.headline,
      prompt: params.prompt,
      theme,
      createdAt: new Date().toISOString(),
      files: { ...files },
      narrationHeadline: generated.narration.headline,
      narrationSummary: generated.narration.whatWasBuilt,
      healedAttempts: healed ? attempt - 1 : 0,
    };

    // Track B: plain-English architectural summary & next suggestions
    send({
      track: "narration",
      type: "design_rationale",
      theme,
      headline: generated.narration.headline,
      whatWasBuilt: generated.narration.whatWasBuilt,
      whyStructuredThisWay: generated.narration.whyStructuredThisWay,
      nextSuggestions: generated.narration.nextSuggestions,
    });

    // Track A: run completed
    send({
      track: "execution",
      type: "run_completed",
      checkpointId: checkpoint.id,
      attempts: attempt,
      healed,
    });

    return {
      ok: true,
      files,
      theme,
      astNodes,
      checkpoint,
      attempts: attempt,
      healed,
      previewUrl: started.previewUrl,
      port: started.port,
    };
  }
}
