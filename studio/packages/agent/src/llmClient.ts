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

  getConnectionInfo(): { provider: LLMProvider; baseUrl: string; apiKey: string; model: string } {
    return {
      provider: this.provider,
      baseUrl: this.baseUrl,
      apiKey: this.apiKey,
      model: this.model,
    };
  }

  get mode(): "live" | "local-architect" {
    if (this.provider === "local-architect") return "local-architect";
    if (this.provider === "custom" && this.baseUrl) return "live"; // allows local Ollama without API key
    return this.apiKey ? "live" : "local-architect";
  }

  private async callGeminiJSON(userPrompt: string): Promise<GeneratedBundle | null> {
    if (!this.apiKey) return null;
    try {
      const effectiveBase =
        this.apiKey.startsWith("AQ.") && this.baseUrl.includes("generativelanguage.googleapis.com")
          ? "https://aiplatform.googleapis.com/v1/publishers/google"
          : this.baseUrl;
      const url = `${effectiveBase}/models/${encodeURIComponent(this.model)}:generateContent?key=${encodeURIComponent(this.apiKey)}`;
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

  /**
   * Natural conversational reply (for greetings, questions, brainstorming) without triggering a build.
   */
  async chat(args: {
    prompt: string;
    history?: Array<{ prompt: string; reply?: string }>;
    workspaceDir?: string;
    hasExistingApp?: boolean;
  }): Promise<string> {
    const sys = `You are Bazic Antigravity, a friendly, concise AI senior engineer inside Bazic Studio (an IDE for the native compiled Bazic-Lang).
Reply naturally and conversationally in 1-3 short sentences—no walls of text, no code dumps unless asked.
If the user says hi/hey/hello, greet them warmly and ask what they'd like to build or work on today.`;

    if (this.mode === "live") {
      try {
        if (this.provider === "gemini" && this.apiKey) {
          const effectiveBase =
            this.apiKey.startsWith("AQ.") && this.baseUrl.includes("generativelanguage.googleapis.com")
              ? "https://aiplatform.googleapis.com/v1/publishers/google"
              : this.baseUrl;
          const url = `${effectiveBase}/models/${encodeURIComponent(this.model)}:generateContent?key=${encodeURIComponent(this.apiKey)}`;
          const resp = await fetch(url, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({
              systemInstruction: { parts: [{ text: sys }] },
              contents: [{ role: "user", parts: [{ text: args.prompt }] }],
              generationConfig: { temperature: 0.7 },
            }),
          });
          if (resp.ok) {
            const data = (await resp.json()) as {
              candidates?: Array<{ content?: { parts?: Array<{ text?: string }> } }>;
            };
            const txt = data.candidates?.[0]?.content?.parts?.[0]?.text?.trim();
            if (txt) return txt;
          }
        } else {
          const headers: Record<string, string> = { "Content-Type": "application/json" };
          if (this.apiKey) headers["Authorization"] = `Bearer ${this.apiKey}`;
          const msgs: Array<{ role: string; content: string }> = [{ role: "system", content: sys }];
          for (const h of (args.history ?? []).slice(-4)) {
            msgs.push({ role: "user", content: h.prompt });
            if (h.reply) msgs.push({ role: "assistant", content: h.reply });
          }
          msgs.push({ role: "user", content: args.prompt });
          const resp = await fetch(`${this.baseUrl}/chat/completions`, {
            method: "POST",
            headers,
            body: JSON.stringify({ model: this.model, temperature: 0.7, messages: msgs }),
          });
          if (resp.ok) {
            const data = (await resp.json()) as {
              choices?: Array<{ message?: { content?: string } }>;
            };
            const txt = data.choices?.[0]?.message?.content?.trim();
            if (txt) return txt;
          }
        }
      } catch {
        // fall through to local friendly reply
      }
    }

    const p = args.prompt.trim().toLowerCase();
    if (/^(hi|hey|hello|yo|sup|hiya|good morning|good afternoon|good evening)\b/.test(p)) {
      return "Hey! I'm Bazic Antigravity. Tell me what you want to build or open a folder on the left and we'll get right into it.";
    }
    if (p.includes("how are you") || p.includes("what's up")) {
      return "Doing great and ready to build! What app or idea do you want to bring to life in Bazic today?";
    }
    return "I'm right here! Describe an app you want me to build, click an element in the preview to tweak it, or ask me anything about your Bazic project.";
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
