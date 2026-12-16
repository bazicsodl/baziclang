import type {
  CompilerDiagnostic,
  ElementSelection,
  LLMProvider,
  ThemePreset,
} from "@bazic-studio/contracts";
import { BAZIC_SYSTEM_PROMPT } from "./bazicContext.js";
import {
  generateLocalApp,
  healSourceFromDiagnostics,
  type GeneratedBundle,
} from "./localArchitect.js";

export interface LLMClientConfig {
  provider?: LLMProvider;
  apiKey?: string;
  baseUrl?: string;
  model?: string;
}

function parseJsonFromModelText(raw: string): GeneratedBundle | null {
  const cleaned = raw
    .trim()
    .replace(/^```(?:json)?\s*/i, "")
    .replace(/\s*```$/i, "")
    .trim();
  try {
    const parsed = JSON.parse(cleaned) as GeneratedBundle;
    if (parsed && parsed.files && typeof parsed.files["main.bz"] === "string") {
      return parsed;
    }
  } catch {
    const start = cleaned.indexOf("{");
    const end = cleaned.lastIndexOf("}");
    if (start !== -1 && end > start) {
      try {
        const parsed = JSON.parse(cleaned.slice(start, end + 1)) as GeneratedBundle;
        if (parsed && parsed.files && typeof parsed.files["main.bz"] === "string") {
          return parsed;
        }
      } catch {
        return null;
      }
    }
  }
  return null;
}

export class StudioLLMClient {
  private provider: LLMProvider;
  private apiKey: string;
  private baseUrl: string;
  private model: string;

  constructor(cfg?: LLMClientConfig) {
    const envGemini = process.env.GEMINI_API_KEY || "";
    const envOpenAI = process.env.OPENAI_API_KEY || process.env.STUDIO_LLM_API_KEY || "";

    if (cfg?.provider) {
      this.provider = cfg.provider;
    } else if (envGemini) {
      this.provider = "gemini";
    } else if (envOpenAI) {
      this.provider = "openai";
    } else {
      this.provider = "local-architect";
    }

    this.apiKey = cfg?.apiKey ?? (this.provider === "gemini" ? envGemini : envOpenAI);
    this.baseUrl = (
      cfg?.baseUrl ??
      process.env.STUDIO_LLM_BASE_URL ??
      (this.provider === "gemini"
        ? "https://generativelanguage.googleapis.com/v1beta"
        : "https://api.openai.com/v1")
    ).replace(/\/$/, "");
    this.model =
      cfg?.model ??
      process.env.STUDIO_LLM_MODEL ??
      (this.provider === "gemini" ? "gemini-2.5-flash" : "gpt-4o-mini");
  }

  updateConfig(cfg: LLMClientConfig): void {
    if (cfg.provider !== undefined) this.provider = cfg.provider;
    if (cfg.apiKey !== undefined) this.apiKey = cfg.apiKey.trim();
    if (cfg.baseUrl !== undefined && cfg.baseUrl.trim()) {
      this.baseUrl = cfg.baseUrl.trim().replace(/\/$/, "");
    } else if (cfg.provider === "gemini") {
      this.baseUrl = "https://generativelanguage.googleapis.com/v1beta";
    } else if (cfg.provider === "openai") {
      this.baseUrl = "https://api.openai.com/v1";
    }
    if (cfg.model !== undefined && cfg.model.trim()) {
      this.model = cfg.model.trim();
    } else if (cfg.provider === "gemini") {
      this.model = "gemini-2.5-flash";
    } else if (cfg.provider === "openai") {
      this.model = "gpt-4o-mini";
    }
  }

  get activeProvider(): LLMProvider {
    return this.provider;
  }

  get mode(): "live" | "local-architect" {
    if (this.provider === "local-architect") return "local-architect";
    if (this.provider === "custom" && this.baseUrl) return "live"; // allows local Ollama without API key
    return this.apiKey ? "live" : "local-architect";
  }

  private async callGeminiJSON(userPrompt: string): Promise<GeneratedBundle | null> {
    if (!this.apiKey) return null;
    try {
      const url = `${this.baseUrl}/models/${encodeURIComponent(this.model)}:generateContent?key=${encodeURIComponent(this.apiKey)}`;
      const resp = await fetch(url, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          systemInstruction: { parts: [{ text: BAZIC_SYSTEM_PROMPT }] },
          contents: [{ role: "user", parts: [{ text: userPrompt }] }],
          generationConfig: {
            temperature: 0.2,
            responseMimeType: "application/json",
          },
        }),
      });
      if (!resp.ok) return null;
      const data = (await resp.json()) as {
        candidates?: Array<{ content?: { parts?: Array<{ text?: string }> } }>;
      };
      const raw = data.candidates?.[0]?.content?.parts?.[0]?.text;
      if (!raw) return null;
      return parseJsonFromModelText(raw);
    } catch {
      return null;
    }
  }

  private async callOpenAICompatJSON(userPrompt: string): Promise<GeneratedBundle | null> {
    if (!this.apiKey && this.provider !== "custom") return null;
    try {
      const headers: Record<string, string> = { "Content-Type": "application/json" };
      if (this.apiKey) headers["Authorization"] = `Bearer ${this.apiKey}`;
      const resp = await fetch(`${this.baseUrl}/chat/completions`, {
        method: "POST",
        headers,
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
      return parseJsonFromModelText(raw);
    } catch {
      return null;
    }
  }

  private async callLiveModel(userPrompt: string): Promise<GeneratedBundle | null> {
    if (this.mode !== "live") return null;
    if (this.provider === "gemini") return this.callGeminiJSON(userPrompt);
    return this.callOpenAICompatJSON(userPrompt);
  }

  async generate(args: {
    prompt: string;
    theme: ThemePreset;
    currentFiles?: Record<string, string>;
    selectedElement?: ElementSelection;
  }): Promise<GeneratedBundle> {
    if (this.mode === "live") {
      const fileEntries = Object.entries(args.currentFiles ?? {})
        .slice(0, 6)
        .map(([p, c]) => `File: ${p}\n\`\`\`bazic\n${c.slice(0, 12000)}\n\`\`\``)
        .join("\n\n");

      const userMsg = [
        `User request: ${args.prompt}`,
        `Target theme preset: ${args.theme}`,
        args.selectedElement
          ? `User clicked element in preview: ${JSON.stringify(args.selectedElement)}. Make a targeted edit to this element while preserving the rest of the app.`
          : "",
        fileEntries ? `Current workspace files:\n${fileEntries}` : "",
      ]
        .filter(Boolean)
        .join("\n\n");

      const live = await this.callLiveModel(userMsg);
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
    if (this.mode === "live") {
      const userMsg = [
        `The Bazic compiler rejected main.bz on attempt ${args.attempt}.`,
        `Structured compiler diagnostics JSON:\n${JSON.stringify(args.diagnostics, null, 2)}`,
        `Current main.bz:\n\`\`\`bazic\n${args.currentSource}\n\`\`\``,
        `Fix every diagnostic cleanly and return valid Bazic code in JSON format.`,
      ].join("\n\n");

      const live = await this.callLiveModel(userMsg);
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
