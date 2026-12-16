import React, { useEffect, useRef, useState } from "react";
import {
  STUDIO_THEMES,
  type DualTrackEvent,
  type ElementSelection,
  type ProjectState,
  type ThemePreset,
} from "@bazic-studio/contracts";

const PROJECT_ID = "default";

interface RunFeedItem {
  runId: string;
  prompt: string;
  theme: ThemePreset;
  selectedElement?: ElementSelection;
  status: "running" | "done" | "failed";
  planHeadline?: string;
  planSummary?: string;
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

const STARTER_PROMPTS = [
  'Build me a booking website for "Atelier Sol" with a warm editorial theme and explain what you built in simple terms.',
  'Create a SaaS analytics dashboard for "Pulseline" in a midnight dark theme with team invites and pricing.',
  'Build a calm wellness studio booking app for "Verdant Spa" using the Soft Studio theme.',
];

export function App() {
  const [project, setProject] = useState<ProjectState | null>(null);
  const [theme, setTheme] = useState<ThemePreset>("warm-editorial");
  const [prompt, setPrompt] = useState("");
  const [runs, setRuns] = useState<RunFeedItem[]>([]);
  const [expandedRun, setExpandedRun] = useState<Record<string, boolean>>({});
  const [isRunning, setIsRunning] = useState(false);
  const [leftTab, setLeftTab] = useState<"architect" | "history" | "code">("architect");
  const [inspectMode, setInspectMode] = useState(false);
  const [viewport, setViewport] = useState<"desktop" | "tablet" | "mobile">("desktop");
  const [selectedElement, setSelectedElement] = useState<ElementSelection | null>(null);
  const [previewNonce, setPreviewNonce] = useState(0);

  const iframeRef = useRef<HTMLIFrameElement | null>(null);
  const textareaRef = useRef<HTMLTextAreaElement | null>(null);

  useEffect(() => {
    fetch(`/api/projects/${PROJECT_ID}`)
      .then((r) => r.json())
      .then((data: ProjectState) => {
        setProject(data);
        if (data.theme) setTheme(data.theme);
      })
      .catch(() => {});
  }, []);

  // Sync click-to-edit inspector mode with preview iframe
  const syncInspectToIframe = (enabled: boolean) => {
    iframeRef.current?.contentWindow?.postMessage(
      { type: "bazic-studio:set-inspect", enabled },
      "*"
    );
  };

  useEffect(() => {
    syncInspectToIframe(inspectMode);
  }, [inspectMode, previewNonce]);

  // Receive clicked DOM element -> exact Bazic AST node from preview iframe
  useEffect(() => {
    const onMsg = (ev: MessageEvent) => {
      if (!ev.data || ev.data.type !== "bazic-studio:element-selected") return;
      const p = ev.data.payload as ElementSelection;
      const matched = project?.astNodes.find((n) => n.id === p.astId);
      setSelectedElement({
        ...p,
        snippet: matched?.snippet,
        endLine: matched?.end_line,
      });
      setInspectMode(false);
      textareaRef.current?.focus();
    };
    window.addEventListener("message", onMsg);
    return () => window.removeEventListener("message", onMsg);
  }, [project]);

  const runPrompt = async (textOverride?: string) => {
    const text = (textOverride ?? prompt).trim();
    if (!text || isRunning) return;
    setPrompt("");
    setIsRunning(true);
    setLeftTab("architect");

    const tempRunId = `pending_${Date.now()}`;
    const currentSelected = selectedElement ?? undefined;
    setSelectedElement(null);

    setRuns((prev) => [
      ...prev,
      {
        runId: tempRunId,
        prompt: text,
        theme,
        selectedElement: currentSelected,
        status: "running",
        healNotes: [],
        executionLogs: ["Starting Dual-Track Agent..."],
        healedCount: 0,
      },
    ]);

    try {
      const resp = await fetch(`/api/projects/${PROJECT_ID}/generate`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          prompt: text,
          theme,
          selectedElement: currentSelected,
        }),
      });
      if (!resp.body) throw new Error("No event stream received");
      const reader = resp.body.getReader();
      const decoder = new TextDecoder();
      let buffer = "";

      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        buffer += decoder.decode(value, { stream: true });
        const parts = buffer.split("\n\n");
        buffer = parts.pop() || "";

        for (const chunk of parts) {
          const lines = chunk.split("\n");
          let eventName = "message";
          let dataLine = "";
          for (const line of lines) {
            if (line.startsWith("event:")) eventName = line.slice(6).trim();
            if (line.startsWith("data:")) dataLine += line.slice(5).trim();
          }
          if (!dataLine) continue;

          if (eventName === "done") {
            const donePayload = JSON.parse(dataLine) as { ok: boolean; project: ProjectState };
            setProject(donePayload.project);
            setTheme(donePayload.project.theme);
            if (donePayload.ok) {
              setPreviewNonce((n) => n + 1);
            }
            continue;
          }

          const ev = JSON.parse(dataLine) as DualTrackEvent;
          setRuns((prev) =>
            prev.map((item) => {
              if (item.runId !== tempRunId && item.runId !== ev.runId) return item;
              const next: RunFeedItem = {
                ...item,
                runId: ev.runId,
                healNotes: [...item.healNotes],
                executionLogs: [...item.executionLogs],
              };
              if (ev.track === "narration") {
                if (ev.type === "plan_announced") {
                  next.planHeadline = ev.headline;
                  next.planSummary = ev.summary;
                } else if (ev.type === "healing_explained") {
                  next.healNotes.push(ev.message);
                } else if (ev.type === "design_rationale") {
                  next.rationale = {
                    headline: ev.headline,
                    whatWasBuilt: ev.whatWasBuilt,
                    whyStructuredThisWay: ev.whyStructuredThisWay,
                    nextSuggestions: ev.nextSuggestions,
                  };
                }
              } else {
                if (ev.type === "file_written") {
                  next.executionLogs.push(`Wrote ${ev.file} (${ev.bytes} bytes, attempt ${ev.attempt})`);
                } else if (ev.type === "compile_started") {
                  next.executionLogs.push(`Running real bazic ${ev.stage} --json (attempt ${ev.attempt}/${ev.maxAttempts})...`);
                } else if (ev.type === "compile_result") {
                  next.executionLogs.push(
                    `bazic ${ev.stage}: ${ev.ok ? "PASSED" : `FAILED (${ev.diagnosticCount} diagnostic)`} in ${ev.durationMs}ms`
                  );
                  if (ev.stage === "build" && ev.ok) next.buildMs = ev.durationMs;
                } else if (ev.type === "self_heal_attempt") {
                  next.healedCount += 1;
                  next.executionLogs.push(`Self-healing retry ${ev.attempt}/${ev.maxAttempts}: ${ev.summary}`);
                } else if (ev.type === "sandbox_ready") {
                  next.executionLogs.push(`Native binary live on port ${ev.port} (${ev.startupMs}ms)`);
                } else if (ev.type === "ast_map_updated") {
                  next.executionLogs.push(`Indexed ${ev.nodeCount} AST nodes for click-to-edit`);
                } else if (ev.type === "run_completed") {
                  next.status = "done";
                } else if (ev.type === "run_failed") {
                  next.status = "failed";
                  next.executionLogs.push(`Failed: ${ev.reason}`);
                }
              }
              return next;
            })
          );
        }
      }
    } finally {
      setIsRunning(false);
    }
  };

  const handleRestoreCheckpoint = async (cpId: string) => {
    setIsRunning(true);
    try {
      const resp = await fetch(`/api/projects/${PROJECT_ID}/checkpoints/${cpId}/restore`, {
        method: "POST",
      });
      if (resp.ok) {
        const data = (await resp.json()) as { project: ProjectState };
        setProject(data.project);
        setTheme(data.project.theme);
        setPreviewNonce((n) => n + 1);
      }
    } finally {
      setIsRunning(false);
    }
  };

  const mainCode = project?.files["main.bz"] || "";
  const previewUrl = project?.sandbox.running
    ? `${project.sandbox.previewUrl}?_r=${previewNonce}`
    : null;
  const frameWidth = viewport === "desktop" ? "100%" : viewport === "tablet" ? "768px" : "390px";

  return (
    <div className="studio-shell">
      {/* LEFT PANEL: Prompt + Dual-Track Narration + History */}
      <aside className="left-panel">
        <header className="studio-header">
          <div className="brand-row">
            <div className="brand-mark">B</div>
            <div>
              <div className="brand-title">Bazic Studio</div>
              <div className="brand-sub">
                Native Compiler · {project?.llmMode === "live" ? "Live LLM" : "Local Architect"}
              </div>
            </div>
          </div>
          <div className="status-pill">
            <span className="status-dot" />
            {isRunning ? "Compiling..." : "Compiler Ready"}
          </div>
        </header>

        <nav className="tabs-bar">
          <button
            className={`tab-btn ${leftTab === "architect" ? "active" : ""}`}
            onClick={() => setLeftTab("architect")}
          >
            Architect Feed
          </button>
          <button
            className={`tab-btn ${leftTab === "history" ? "active" : ""}`}
            onClick={() => setLeftTab("history")}
          >
            Checkpoints ({project?.checkpoints.length ?? 0})
          </button>
          <button
            className={`tab-btn ${leftTab === "code" ? "active" : ""}`}
            onClick={() => setLeftTab("code")}
          >
            Bazic Source
          </button>
        </nav>

        <div className="feed-scroll">
          {leftTab === "architect" && (
            <>
              {runs.length === 0 && (
                <div className="welcome-card">
                  <h2>Describe what you want to build</h2>
                  <p>
                    Every app is compiled through the real local Bazic-Lang LLVM compiler,
                    auto-healed if anything fails typechecking, and launched live on the right.
                  </p>
                  <div className="starter-grid">
                    {STARTER_PROMPTS.map((sp) => (
                      <button
                        key={sp}
                        className="starter-btn"
                        onClick={() => runPrompt(sp)}
                      >
                        {sp}
                      </button>
                    ))}
                  </div>
                </div>
              )}

              {runs.map((r) => (
                <div key={r.runId} className="run-card">
                  <div className="run-prompt">
                    {r.selectedElement && (
                      <span style={{ color: "#818cf8", marginRight: 6 }}>
                        [{r.selectedElement.componentName} · L{r.selectedElement.line}]
                      </span>
                    )}
                    {r.prompt}
                  </div>

                  {/* Track A: Collapsible Execution & Compiler Status */}
                  <div
                    className="track-a-pill"
                    onClick={() =>
                      setExpandedRun((e) => ({ ...e, [r.runId]: !e[r.runId] }))
                    }
                  >
                    <span>
                      {r.status === "running"
                        ? "⏳ Compiling & starting native preview..."
                        : r.status === "done"
                          ? `✓ Compiled cleanly${r.buildMs ? ` (${r.buildMs}ms)` : ""}${r.healedCount > 0 ? ` · Auto-healed (${r.healedCount})` : ""}`
                          : "✕ Build needs adjustment"}
                    </span>
                    <span>{expandedRun[r.runId] ? "Hide log" : "Build log"}</span>
                  </div>

                  {expandedRun[r.runId] && (
                    <div className="track-a-steps">
                      {r.executionLogs.map((log, i) => (
                        <div key={i}>• {log}</div>
                      ))}
                    </div>
                  )}

                  {/* Track B: Plain-English Narration */}
                  {r.planHeadline && !r.rationale && (
                    <div className="narration-block">
                      <h4>{r.planHeadline}</h4>
                      <p>{r.planSummary}</p>
                    </div>
                  )}

                  {r.healNotes.map((note, idx) => (
                    <div key={idx} className="heal-note">
                      {note}
                    </div>
                  ))}

                  {r.rationale && (
                    <div className="narration-block">
                      <h4>{r.rationale.headline}</h4>
                      <p>{r.rationale.whatWasBuilt}</p>
                      <p style={{ color: "#94a3b8" }}>{r.rationale.whyStructuredThisWay}</p>
                      <div className="suggestions-row">
                        {r.rationale.nextSuggestions.map((sug) => (
                          <button
                            key={sug}
                            className="suggestion-chip"
                            onClick={() => runPrompt(sug)}
                          >
                            {sug}
                          </button>
                        ))}
                      </div>
                    </div>
                  )}
                </div>
              ))}
            </>
          )}

          {leftTab === "history" && (
            <>
              {(project?.checkpoints.length ?? 0) === 0 ? (
                <div className="welcome-card">
                  <h2>No checkpoints yet</h2>
                  <p>Every verified build automatically saves a 1-click rollback checkpoint.</p>
                </div>
              ) : (
                project?.checkpoints.map((cp) => (
                  <div
                    key={cp.id}
                    className={`checkpoint-card ${project.activeCheckpointId === cp.id ? "active" : ""}`}
                  >
                    <div>
                      <div style={{ fontWeight: 600, fontSize: 13 }}>{cp.label}</div>
                      <div style={{ fontSize: 11.5, color: "#94a3b8", marginTop: 3 }}>
                        Theme: {cp.theme} · {new Date(cp.createdAt).toLocaleTimeString()}
                      </div>
                    </div>
                    <button
                      className="restore-btn"
                      disabled={isRunning || project.activeCheckpointId === cp.id}
                      onClick={() => handleRestoreCheckpoint(cp.id)}
                    >
                      {project.activeCheckpointId === cp.id ? "Active" : "Restore"}
                    </button>
                  </div>
                ))
              )}
            </>
          )}

          {leftTab === "code" && (
            <div className="code-view">
              {mainCode ? (
                mainCode.split("\n").map((line, i) => (
                  <div
                    key={i}
                    className={`code-line ${selectedElement?.line === i + 1 ? "highlight" : ""}`}
                  >
                    <span className="code-ln">{i + 1}</span>
                    <span style={{ whiteSpace: "pre" }}>{line}</span>
                  </div>
                ))
              ) : (
                <div style={{ padding: 16, color: "#94a3b8" }}>
                  Generate an app to inspect its compiled Bazic-Lang source.
                </div>
              )}
            </div>
          )}
        </div>

        <footer className="composer">
          {selectedElement && (
            <div className="selected-chip">
              <span>
                🎯 Editing <strong>{selectedElement.componentName}</strong> ({selectedElement.file}:
                {selectedElement.line})
              </span>
              <button onClick={() => setSelectedElement(null)} title="Clear selection">
                ✕
              </button>
            </div>
          )}

          <div className="theme-row">
            {STUDIO_THEMES.map((t) => (
              <button
                key={t.id}
                className={`theme-pill ${theme === t.id ? "active" : ""}`}
                onClick={() => setTheme(t.id)}
                title={t.tagline}
              >
                <span className="theme-swatch" style={{ background: t.swatchAccent }} />
                {t.label}
              </button>
            ))}
          </div>

          <div className="composer-input-row">
            <textarea
              ref={textareaRef}
              value={prompt}
              onChange={(e) => setPrompt(e.target.value)}
              onKeyDown={(e) => {
                if ((e.ctrlKey || e.metaKey) && e.key === "Enter") {
                  e.preventDefault();
                  runPrompt();
                }
              }}
              placeholder={
                selectedElement
                  ? `Describe how to change ${selectedElement.componentName} (e.g. Change headline to "Welcome Home")...`
                  : "Describe the app you want to build or tweak... (Ctrl+Enter to send)"
              }
            />
            <button
              className="send-btn"
              disabled={isRunning || !prompt.trim()}
              onClick={() => runPrompt()}
            >
              {isRunning ? "..." : "Build"}
            </button>
          </div>
        </footer>
      </aside>

      {/* RIGHT PANEL: Live Preview + Click-to-Edit Inspector */}
      <main className="right-panel">
        <div className="preview-toolbar">
          <div className="toolbar-group">
            <button
              className={`tool-btn ${inspectMode ? "active" : ""}`}
              disabled={!previewUrl}
              onClick={() => setInspectMode((v) => !v)}
            >
              {inspectMode ? "🎯 Click Element in Preview..." : "Click-to-Edit"}
            </button>
            <button
              className="tool-btn"
              disabled={!previewUrl}
              onClick={() => setPreviewNonce((n) => n + 1)}
            >
              Reload
            </button>
          </div>

          <div className="url-bar">
            {previewUrl ? `localhost · ${project?.sandbox.previewUrl}` : "Preview idle"}
          </div>

          <div className="toolbar-group">
            {(["desktop", "tablet", "mobile"] as const).map((vp) => (
              <button
                key={vp}
                className={`tool-btn ${viewport === vp ? "active" : ""}`}
                onClick={() => setViewport(vp)}
              >
                {vp[0].toUpperCase() + vp.slice(1)}
              </button>
            ))}
          </div>
        </div>

        <div className="preview-stage">
          {previewUrl ? (
            <iframe
              ref={iframeRef}
              title="Bazic Live Preview"
              src={previewUrl}
              className="preview-frame"
              style={{ width: frameWidth }}
              onLoad={() => syncInspectToIframe(inspectMode)}
            />
          ) : (
            <div className="empty-preview">
              <h3>Your live native Bazic app appears here</h3>
              <p>
                Pick a starter prompt on the left or describe your own app. Bazic Studio compiles it
                to a real native executable and launches it right here with click-to-edit inspection.
              </p>
            </div>
          )}
        </div>
      </main>
    </div>
  );
}
