/**
 * Shared TypeScript & API contracts for Bazic Studio (Antigravity for Bazic).
 * Connects the Web IDE, Platform API Server, Dual-Track AI Agent,
 * and the real local Bazic-Lang Compiler & Sandbox Bridge.
 */

export type ThemePreset =
  | "bazic-orange"
  | "warm-editorial"
  | "swiss-minimal"
  | "midnight-saas"
  | "luxe-dark"
  | "soft-studio";

export interface ThemePresetMeta {
  id: ThemePreset;
  label: string;
  tagline: string;
  swatchBg: string;
  swatchAccent: string;
  swatchText: string;
}

export const STUDIO_THEMES: ThemePresetMeta[] = [
  {
    id: "bazic-orange",
    label: "Bazic Orange",
    tagline: "Signature obsidian black canvas, charcoal cards, blazing Bazic orange accent",
    swatchBg: "#09090b",
    swatchAccent: "#f97316",
    swatchText: "#fafafa",
  },
  {
    id: "warm-editorial",
    label: "Warm Editorial",
    tagline: "Ivory paper, crisp ink, terracotta accent, serif headlines",
    swatchBg: "#fbf7f0",
    swatchAccent: "#c2410c",
    swatchText: "#1c1917",
  },
  {
    id: "swiss-minimal",
    label: "Swiss Minimal",
    tagline: "Pure gallery white, razor hairline borders, minimal focus",
    swatchBg: "#ffffff",
    swatchAccent: "#18181b",
    swatchText: "#0a0a0a",
  },
  {
    id: "midnight-saas",
    label: "Midnight SaaS",
    tagline: "Deep slate canvas, luminous indigo accents, high-contrast UI",
    swatchBg: "#0b1120",
    swatchAccent: "#6366f1",
    swatchText: "#f1f5f9",
  },
  {
    id: "luxe-dark",
    label: "Luxe Dark",
    tagline: "Obsidian charcoal, champagne gold highlights, editorial poise",
    swatchBg: "#0c0a09",
    swatchAccent: "#d97706",
    swatchText: "#fafaf9",
  },
  {
    id: "soft-studio",
    label: "Soft Studio",
    tagline: "Airy alabaster cards, sage-emerald accent, calm generous spacing",
    swatchBg: "#f6f8f7",
    swatchAccent: "#059669",
    swatchText: "#111827",
  },
];

// ============================================================================
// 1. Compiler CLI JSON Contracts (matches `internal/cli/studio_hooks.go`)
// ============================================================================

export interface CompilerDiagnostic {
  code: string;
  severity: "error" | "warning" | string;
  kind: string;
  message: string;
  file: string;
  line: number;
  col: number;
  end_line: number;
  end_col: number;
  snippet?: string;
}

export interface CompilerCheckResult {
  ok: boolean;
  duration_ms: number;
  out?: string;
  diagnostics: CompilerDiagnostic[];
}

export interface CompilerBuildResult extends CompilerCheckResult {
  out?: string;
  backend: "llvm" | "go";
}

export type AstNodeKind =
  | "ui_component"
  | "webapp_route"
  | "function"
  | "struct"
  | "enum"
  | "global";

export interface AstNodeSpan {
  id: string;
  kind: AstNodeKind | string;
  name: string;
  file: string;
  line: number;
  col: number;
  end_line: number;
  end_col: number;
  snippet?: string;
}

export interface AstMapResult {
  ok: boolean;
  file: string;
  nodes: AstNodeSpan[];
  error?: string;
}

// ============================================================================
// 2. Visual Click-to-Edit Inspector Contract
// ============================================================================

export interface ElementSelection {
  astId: string;
  componentName: string;
  file: string;
  line: number;
  col: number;
  endLine?: number;
  snippet?: string;
  tagName?: string;
  textPreview?: string;
}

// ============================================================================
// 3. Dual-Track Agent Event Stream (SSE)
// ============================================================================

export interface BaseStreamEvent {
  id: string;
  runId: string;
  timestamp: string;
}

export interface AgentStepItem {
  title: string;
  status: "pending" | "in_progress" | "done" | "failed";
}

export interface ToolCallLog {
  id: string;
  tool: string;
  label: string;
  status: "running" | "done" | "error";
  detail?: string;
}

export type ExecutionEvent =
  | (BaseStreamEvent & {
      track: "execution";
      type: "plan_updated";
      steps: AgentStepItem[];
    })
  | (BaseStreamEvent & {
      track: "execution";
      type: "tool_call";
      toolCall: ToolCallLog;
    })
  | (BaseStreamEvent & {
      track: "execution";
      type: "run_started";
      prompt: string;
      theme: ThemePreset;
      selectedElement?: ElementSelection;
    })
  | (BaseStreamEvent & {
      track: "execution";
      type: "file_written";
      file: string;
      bytes: number;
      attempt: number;
    })
  | (BaseStreamEvent & {
      track: "execution";
      type: "compile_started";
      stage: "check" | "build";
      attempt: number;
      maxAttempts: number;
    })
  | (BaseStreamEvent & {
      track: "execution";
      type: "compile_result";
      stage: "check" | "build";
      attempt: number;
      ok: boolean;
      durationMs: number;
      diagnosticCount: number;
      diagnostics: CompilerDiagnostic[];
    })
  | (BaseStreamEvent & {
      track: "execution";
      type: "self_heal_attempt";
      attempt: number;
      maxAttempts: number;
      diagnosticCount: number;
      summary: string;
    })
  | (BaseStreamEvent & {
      track: "execution";
      type: "sandbox_reloading";
      message: string;
    })
  | (BaseStreamEvent & {
      track: "execution";
      type: "sandbox_ready";
      previewUrl: string;
      port: number;
      startupMs: number;
    })
  | (BaseStreamEvent & {
      track: "execution";
      type: "ast_map_updated";
      nodeCount: number;
      nodes: AstNodeSpan[];
    })
  | (BaseStreamEvent & {
      track: "execution";
      type: "run_completed";
      checkpointId: string;
      attempts: number;
      healed: boolean;
    })
  | (BaseStreamEvent & {
      track: "execution";
      type: "run_failed";
      reason: string;
      attempts: number;
    });

export type NarrationEvent =
  | (BaseStreamEvent & {
      track: "narration";
      type: "plan_announced";
      headline: string;
      summary: string;
      highlights: string[];
    })
  | (BaseStreamEvent & {
      track: "narration";
      type: "architect_note";
      title: string;
      body: string;
    })
  | (BaseStreamEvent & {
      track: "narration";
      type: "healing_explained";
      attempt: number;
      message: string;
    })
  | (BaseStreamEvent & {
      track: "narration";
      type: "design_rationale";
      theme: ThemePreset;
      headline: string;
      whatWasBuilt: string;
      whyStructuredThisWay: string;
      nextSuggestions: string[];
    });

export type DualTrackEvent = ExecutionEvent | NarrationEvent;

// ============================================================================
// 4. Conversations, Chat History, Filesystem & Settings
// ============================================================================

export interface ChatTurnRecord {
  runId: string;
  prompt: string;
  theme: ThemePreset;
  createdAt: string;
  selectedElement?: ElementSelection;
  status: "running" | "done" | "failed";
  planHeadline?: string;
  planSummary?: string;
  chatReply?: string;
  steps?: AgentStepItem[];
  toolCalls?: ToolCallLog[];
  healNotes: string[];
  rationale?: {
    headline: string;
    whatWasBuilt: string;
    whyStructuredThisWay: string;
    nextSuggestions: string[];
  };
  executionLogs: string[];
  healedCount: number;
  buildMs?: number;
}

export interface Checkpoint {
  id: string;
  label: string;
  prompt: string;
  theme: ThemePreset;
  createdAt: string;
  files: Record<string, string>;
  narrationHeadline: string;
  narrationSummary: string;
  healedAttempts: number;
}

export interface SandboxStatus {
  running: boolean;
  previewUrl: string | null;
  port: number | null;
  lastBuildMs: number | null;
}

export interface ConversationSummary {
  id: string;
  title: string;
  workspaceDir: string;
  theme: ThemePreset;
  updatedAt: string;
  messageCount: number;
  checkpointCount: number;
}

export interface ProjectState {
  id: string;
  name: string;
  workspaceDir: string;
  theme: ThemePreset;
  files: Record<string, string>;
  astNodes: AstNodeSpan[];
  messages: ChatTurnRecord[];
  checkpoints: Checkpoint[];
  activeCheckpointId: string | null;
  sandbox: SandboxStatus;
  llmMode: "live" | "local-architect";
  llmProvider: LLMProvider;
}

export interface FileTreeEntry {
  name: string;
  path: string;
  relativePath: string;
  type: "file" | "dir";
  size?: number;
  children?: FileTreeEntry[];
}

export interface FolderBrowseResult {
  currentDir: string;
  parentDir: string | null;
  directories: Array<{ name: string; path: string }>;
}

export type LLMProvider = "local-architect" | "gemini" | "openai" | "custom";

export interface StudioSettings {
  provider: LLMProvider;
  apiKey: string;
  baseUrl: string;
  model: string;
  defaultWorkspaceRoot: string;
}

export interface PublicStudioSettings {
  provider: LLMProvider;
  hasApiKey: boolean;
  apiKeyPreview: string;
  baseUrl: string;
  model: string;
  defaultWorkspaceRoot: string;
  llmMode: "live" | "local-architect";
}

export interface GenerateRequest {
  prompt: string;
  theme?: ThemePreset;
  selectedElement?: ElementSelection;
  seedSource?: string;
}

export interface RestoreCheckpointResponse {
  ok: boolean;
  checkpoint: Checkpoint;
  project: ProjectState;
}
