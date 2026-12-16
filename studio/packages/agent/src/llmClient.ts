import type {
  CompilerDiagnostic,
  ElementSelection,
  ThemePreset,
} from "@bazic-studio/contracts";
import { BAZIC_SYSTEM_PROMPT } from "./bazicContext.js";
import {
  generateLocalApp,
  healSourceFromDiagnostics,
  type GeneratedBundle,
} from "./localArchitect.js";

export interface LLMClientConfig {
  openaiApiKey?: string;
  baseUrl?: string;
  model?: string;
}

export class StudioLLMClient {
  private readonly apiKey: string | undefined;
  private readonly baseUrl: string;
  private readonly model: string;

  constructor(cfg?: LLMClientConfig) {
    this.apiKey = cfg?.openaiApiKey ?? process.env.OPENAI_API_KEY ?? process.env.STUDIO_LLM_API_KEY;
    this.baseUrl = (cfg?.baseUrl ?? process.env.STUDIO_LLM_BASE_URL ?? "https://api.openai.com/v1").replace(/\/$/, "");
    this.model = cfg?.model ?? process.env.STUDIO_LLM_MODEL ?? "gpt-4o-mini";
  }

  get mode(): "live" | "local-architect" {
    return this.apiKey ? "live" : "local-architect";
  }

  private async callChatJSON(userPrompt: string): Promise<GeneratedBundle | null> {
    if (!this.apiKey) return null;
    try {
      const resp = await fetch(`${this.baseUrl}/chat/completions`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${this.apiKey}`,
        },
        body: JSON.stringify({
          model: this.model,
          temperature: 0.2,
          response_format: { type: "json_object" },
          messages: [
            { role: "system", content: BAZIC_SYSTEM_PROMPT },
            { role: "user", content: userPrompt },
          ],
        }),
      });
      if (!resp.ok) return null;
      const data = (await resp.json()) as {
        choices?: Array<{ message?: { content?: string } }>;
      };
      const raw = data.choices?.[0]?.message?.content;
      if (!raw) return null;
      const parsed = JSON.parse(raw) as GeneratedBundle;
      if (!parsed.files || typeof parsed.files["main.bz"] !== "string") return null;
      return parsed;
    } catch {
      return null;
    }
  }

  async generate(args: {
    prompt: string;
    theme: ThemePreset;
    currentFiles?: Record<string, string>;
    selectedElement?: ElementSelection;
  }): Promise<GeneratedBundle> {
    if (this.apiKey) {
      const currentMain = args.currentFiles?.["main.bz"];
      const userMsg = [
        `User request: ${args.prompt}`,
        `Target theme preset: ${args.theme}`,
        args.selectedElement
          ? `User clicked element in preview: ${JSON.stringify(args.selectedElement)}. Make a targeted edit to this element while preserving the rest of the app.`
          : "",
        currentMain ? `Existing main.bz:\n\`\`\`bazic\n${currentMain}\n\`\`\`` : "",
      ]
        .filter(Boolean)
        .join("\n\n");

      const live = await this.callChatJSON(userMsg);
      if (live) return live;
    }

    return generateLocalApp(
      args.prompt,
      args.theme,
      args.currentFiles?.["main.bz"],
      args.selectedElement
    );
  }

  async heal(args: {
    prompt: string;
    theme: ThemePreset;
    currentSource: string;
    diagnostics: CompilerDiagnostic[];
    attempt: number;
  }): Promise<{ source: string; fixSummary: string }> {
    if (this.apiKey) {
      const userMsg = [
        `The Bazic compiler rejected main.bz on attempt ${args.attempt}.`,
        `Structured compiler diagnostics JSON:\n${JSON.stringify(args.diagnostics, null, 2)}`,
        `Current main.bz:\n\`\`\`bazic\n${args.currentSource}\n\`\`\``,
        `Fix every diagnostic cleanly and return valid Bazic code in JSON format.`,
      ].join("\n\n");

      const live = await this.callChatJSON(userMsg);
      if (live && live.files["main.bz"]) {
        return {
          source: live.files["main.bz"],
          fixSummary: live.narration?.headline || "Refined code to satisfy type checks",
        };
      }
    }

    return healSourceFromDiagnostics(
      args.currentSource,
      args.diagnostics,
      args.theme,
      args.prompt
    );
  }
}
