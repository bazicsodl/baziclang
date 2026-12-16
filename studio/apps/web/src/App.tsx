import React, { useEffect, useRef, useState } from "react";
import {
  STUDIO_THEMES,
  type ChatTurnRecord,
  type ConversationSummary,
  type DualTrackEvent,
  type ElementSelection,
  type FileTreeEntry,
  type FolderBrowseResult,
  type LLMProvider,
  type ProjectState,
  type PublicStudioSettings,
  type ThemePreset,
} from "@bazic-studio/contracts";

const STARTER_PROMPTS = [
  'Build me a booking website for "Atelier Sol" and explain what you built in simple terms.',
  'Create a SaaS analytics dashboard for "Pulseline" with team invites and pricing.',
  'Build a warm editorial boutique booking app for "Maison Sol" using the Warm Editorial theme.',
];

export function App() {
  const [conversations, setConversations] = useState<ConversationSummary[]>([]);
  const [activeId, setActiveId] = useState<string>("default");
  const [project, setProject] = useState<ProjectState | null>(null);
  const [fileTree, setFileTree] = useState<FileTreeEntry[]>([]);
  const [theme, setTheme] = useState<ThemePreset>("bazic-orange");
  const [prompt, setPrompt] = useState("");
  const [runs, setRuns] = useState<ChatTurnRecord[]>([]);
  const [expandedRun, setExpandedRun] = useState<Record<string, boolean>>({});
  const [isRunning, setIsRunning] = useState(false);

  // Center tabs & preview toggle
  const [centerTab, setCenterTab] = useState<"agent" | "editor" | "checkpoints">("agent");
  const [showPreview, setShowPreview] = useState(true);
  const [inspectMode, setInspectMode] = useState(false);
  const [viewport, setViewport] = useState<"desktop" | "tablet" | "mobile">("desktop");
  const [selectedElement, setSelectedElement] = useState<ElementSelection | null>(null);
  const [previewNonce, setPreviewNonce] = useState(0);

  // Code Editor state
  const [openFilePath, setOpenFilePath] = useState<string | null>(null);
  const [editorContent, setEditorContent] = useState<string>("");
  const [editorDirty, setEditorDirty] = useState(false);
  const [editorStatus, setEditorStatus] = useState<string>("");

  // Folder Picker Modal
  const [folderModalOpen, setFolderModalOpen] = useState(false);
  const [browseData, setBrowseData] = useState<FolderBrowseResult | null>(null);
  const [newFolderName, setNewFolderName] = useState("");

  // AI Settings Modal
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [settings, setSettings] = useState<PublicStudioSettings | null>(null);
  const [cfgProvider, setCfgProvider] = useState<LLMProvider>("local-architect");
  const [cfgApiKey, setCfgApiKey] = useState("");
  const [cfgBaseUrl, setCfgBaseUrl] = useState("");
  const [cfgModel, setCfgModel] = useState("");

  const iframeRef = useRef<HTMLIFrameElement | null>(null);
  const textareaRef = useRef<HTMLTextAreaElement | null>(null);

  const refreshConversations = async (): Promise<ConversationSummary[]> => {
    const r = await fetch("/api/conversations");
    const data = (await r.json()) as { conversations: ConversationSummary[] };
    setConversations(data.conversations);
    return data.conversations;
  };

  const refreshFileTree = async (dir: string) => {
    try {
      const r = await fetch(`/api/fs/tree?dir=${encodeURIComponent(dir)}`);
      if (!r.ok) return;
      const data = (await r.json()) as { entries: FileTreeEntry[] };
      setFileTree(data.entries || []);
    } catch {
      // ignore
    }
  };

  const loadConversation = async (id: string) => {
    setActiveId(id);
    setSelectedElement(null);
    const r = await fetch(`/api/conversations/${encodeURIComponent(id)}`);
    if (!r.ok) return;
    const data = (await r.json()) as ProjectState;
    setProject(data);
    setTheme(data.theme || "bazic-orange");
    setRuns(data.messages || []);
    await refreshFileTree(data.workspaceDir);
    if (data.files["main.bz"]) {
      const mainAbs = `${data.workspaceDir.replace(/[\\/]+$/, "")}\\main.bz`;
      setOpenFilePath(mainAbs);
      setEditorContent(data.files["main.bz"]);
      setEditorDirty(false);
    } else {
      setOpenFilePath(null);
      setEditorContent("");
      setEditorDirty(false);
    }
    setPreviewNonce((n) => n + 1);
  };

  const loadSettings = async () => {
    const r = await fetch("/api/settings");
    if (!r.ok) return;
    const s = (await r.json()) as PublicStudioSettings;
    setSettings(s);
    setCfgProvider(s.provider);
    setCfgBaseUrl(s.baseUrl);
    setCfgModel(s.model);
    setCfgApiKey("");
  };

  useEffect(() => {
    (async () => {
      await loadSettings();
      const list = await refreshConversations();
      const first = list[0]?.id || "default";
      await loadConversation(first);
    })();
  }, []);

  const syncInspectToIframe = (enabled: boolean) => {
    iframeRef.current?.contentWindow?.postMessage(
      { type: "bazic-studio:set-inspect", enabled },
      "*"
    );
  };

  useEffect(() => {
    syncInspectToIframe(inspectMode);
  }, [inspectMode, previewNonce]);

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
      setCenterTab("agent");
      textareaRef.current?.focus();
    };
    window.addEventListener("message", onMsg);
    return () => window.removeEventListener("message", onMsg);
  }, [project]);

  const handleNewChat = async () => {
    const r = await fetch("/api/conversations", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name: "New Bazic App", theme: "bazic-orange" }),
    });
    if (!r.ok) return;
    const created = (await r.json()) as ProjectState;
    await refreshConversations();
    await loadConversation(created.id);
    setCenterTab("agent");
  };

  const handleDeleteChat = async (id: string, ev: React.MouseEvent) => {
    ev.stopPropagation();
    await fetch(`/api/conversations/${encodeURIComponent(id)}`, { method: "DELETE" });
    const remaining = await refreshConversations();
    if (id === activeId) {
      await loadConversation(remaining[0]?.id || "default");
    }
  };

  const openFolderPicker = async (startDir?: string) => {
    setFolderModalOpen(true);
    const q = startDir ? `?dir=${encodeURIComponent(startDir)}` : "";
    const r = await fetch(`/api/fs/browse${q}`);
    if (r.ok) {
      setBrowseData((await r.json()) as FolderBrowseResult);
    }
  };

  const handleCreateSubfolder = async () => {
    if (!browseData || !newFolderName.trim()) return;
    const target = `${browseData.currentDir.replace(/[\\/]+$/, "")}\\${newFolderName.trim()}`;
    await fetch("/api/fs/mkdir", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ path: target }),
    });
    setNewFolderName("");
    await openFolderPicker(target);
  };

  const handleSelectWorkspaceFolder = async (dir: string) => {
    const r = await fetch(`/api/conversations/${encodeURIComponent(activeId)}`, {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ workspaceDir: dir }),
    });
    if (r.ok) {
      const updated = (await r.json()) as ProjectState;
      setProject(updated);
      await refreshConversations();
      await refreshFileTree(updated.workspaceDir);
    }
    setFolderModalOpen(false);
  };

  const handleOpenFile = async (absPath: string) => {
    const r = await fetch(`/api/fs/read?path=${encodeURIComponent(absPath)}`);
    if (!r.ok) return;
    const data = (await r.json()) as { path: string; content: string };
    setOpenFilePath(data.path);
    setEditorContent(data.content);
    setEditorDirty(false);
    setEditorStatus(`Opened ${data.path}`);
    setCenterTab("editor");
  };

  const handleNewFile = async () => {
    if (!project) return;
    const fileName = window.prompt("New file name (relative to workspace):", "helpers.bz");
    if (!fileName || !fileName.trim()) return;
    const abs = `${project.workspaceDir.replace(/[\\/]+$/, "")}\\${fileName.trim()}`;
    await fetch("/api/fs/write", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ path: abs, content: "// Created in Bazic Studio\n" }),
    });
    await refreshFileTree(project.workspaceDir);
    await handleOpenFile(abs);
  };

  const handleSaveEditor = async (alsoBuild: boolean) => {
    if (!openFilePath) return;
    setEditorStatus("Saving...");
    const w = await fetch("/api/fs/write", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ path: openFilePath, content: editorContent }),
    });
    if (!w.ok) {
      setEditorStatus("Failed to save file.");
      return;
    }
    setEditorDirty(false);
    setEditorStatus(`Saved ${openFilePath}`);
    if (project) await refreshFileTree(project.workspaceDir);

    if (alsoBuild) {
      await handleRunBuild();
    }
  };

  const handleRunBuild = async () => {
    setIsRunning(true);
    setEditorStatus("Compiling with local bazic LLVM compiler...");
    try {
      const r = await fetch(`/api/conversations/${encodeURIComponent(activeId)}/build`, {
        method: "POST",
      });
      const data = await r.json();
      if (!r.ok) {
        const msg = data.diagnostics?.[0]?.message || data.error || "Build failed";
        setEditorStatus(`Build error: ${msg}`);
      } else {
        setProject(data.project);
        setPreviewNonce((n) => n + 1);
        setEditorStatus(`Compiled cleanly in ${data.buildMs}ms — live preview reloaded.`);
      }
    } finally {
      setIsRunning(false);
    }
  };

  const handleSaveSettings = async () => {
    const body: Record<string, string> = {
      provider: cfgProvider,
      baseUrl: cfgBaseUrl,
      model: cfgModel,
    };
    if (cfgApiKey.trim()) {
      body.apiKey = cfgApiKey.trim();
    }
    const r = await fetch("/api/settings", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    if (r.ok) {
      const s = (await r.json()) as PublicStudioSettings;
      setSettings(s);
      setCfgApiKey("");
      setSettingsOpen(false);
      await loadConversation(activeId);
    }
  };

  const runPrompt = async (textOverride?: string) => {
    const text = (textOverride ?? prompt).trim();
    if (!text || isRunning) return;
    setPrompt("");
    setIsRunning(true);
    setCenterTab("agent");

    const tempRunId = `pending_${Date.now()}`;
    const currentSelected = selectedElement ?? undefined;
    setSelectedElement(null);

    setRuns((prev) => [
      ...prev,
      {
        runId: tempRunId,
        prompt: text,
        theme,
        createdAt: new Date().toISOString(),
        selectedElement: currentSelected,
        status: "running",
        healNotes: [],
        executionLogs: ["Starting Dual-Track Agent..."],
        healedCount: 0,
      },
    ]);

    try {
      const resp = await fetch(`/api/conversations/${encodeURIComponent(activeId)}/generate`, {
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
            setRuns(donePayload.project.messages);
            await refreshConversations();
            await refreshFileTree(donePayload.project.workspaceDir);
            if (donePayload.ok) {
              setPreviewNonce((n) => n + 1);
            }
            continue;
          }

          const ev = JSON.parse(dataLine) as DualTrackEvent;
          setRuns((prev) =>
            prev.map((item) => {
              if (item.runId !== tempRunId && item.runId !== ev.runId) return item;
              const next: ChatTurnRecord = {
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
                  next.executionLogs.push(`bazic ${ev.stage} --json (attempt ${ev.attempt}/${ev.maxAttempts})...`);
                } else if (ev.type === "compile_result") {
                  next.executionLogs.push(
                    `bazic ${ev.stage}: ${ev.ok ? "PASSED" : `FAILED (${ev.diagnosticCount} diagnostic)`} in ${ev.durationMs}ms`
                  );
                  if (ev.stage === "build" && ev.ok) next.buildMs = ev.durationMs;
                } else if (ev.type === "self_heal_attempt") {
                  next.healedCount += 1;
                  next.executionLogs.push(`Self-heal retry ${ev.attempt}/${ev.maxAttempts}: ${ev.summary}`);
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
      const resp = await fetch(
        `/api/conversations/${encodeURIComponent(activeId)}/checkpoints/${encodeURIComponent(cpId)}/restore`,
        { method: "POST" }
      );
      if (resp.ok) {
        const data = (await resp.json()) as { project: ProjectState };
        setProject(data.project);
        setTheme(data.project.theme);
        setPreviewNonce((n) => n + 1);
        await refreshFileTree(data.project.workspaceDir);
      }
    } finally {
      setIsRunning(false);
    }
  };

  const renderTreeNodes = (entries: FileTreeEntry[], depth = 0): React.ReactNode => {
    return entries.map((entry) => (
      <React.Fragment key={entry.path}>
        <div
          className={`tree-row ${openFilePath === entry.path ? "active" : ""}`}
          style={{ paddingLeft: 8 + depth * 14 }}
          onClick={() => {
            if (entry.type === "file") handleOpenFile(entry.path);
          }}
          title={entry.path}
        >
          <span>{entry.type === "dir" ? "📁" : entry.name.endsWith(".bz") ? "🔥" : "📄"}</span>
          <span>{entry.name}</span>
        </div>
        {entry.type === "dir" && entry.children && renderTreeNodes(entry.children, depth + 1)}
      </React.Fragment>
    ));
  };

  const previewUrl = project?.sandbox.running
    ? `${project.sandbox.previewUrl}?_r=${previewNonce}`
    : null;
  const frameWidth = viewport === "desktop" ? "100%" : viewport === "tablet" ? "768px" : "390px";

  return (
    <div className={`ide-shell ${showPreview ? "" : "no-preview"}`}>
      {/* LEFT SIDEBAR: New Chat + Previous Chat History + Workspace Directory Explorer */}
      <aside className="left-rail">
        <div className="rail-top">
          <div className="brand-row">
            <div className="brand-mark">B</div>
            <div>
              <div className="brand-title">Bazic Antigravity</div>
              <div className="brand-sub">Native LLVM IDE & Agent</div>
            </div>
          </div>
          <button className="new-chat-btn" onClick={handleNewChat}>
            + New Chat
          </button>
        </div>

        {/* Previous Chats */}
        <section className="rail-section">
          <div className="rail-section-head">
            <span>Previous Chats</span>
            <span>{conversations.length}</span>
          </div>
          <div className="rail-list">
            {conversations.map((c) => (
              <div
                key={c.id}
                className={`chat-item ${c.id === activeId ? "active" : ""}`}
                onClick={() => loadConversation(c.id)}
              >
                <div style={{ minWidth: 0 }}>
                  <div className="chat-item-title">{c.title}</div>
                  <div className="chat-item-meta">
                    {c.messageCount} turns · {c.workspaceDir.split(/[\\/]/).pop()}
                  </div>
                </div>
                {conversations.length > 1 && (
                  <button
                    className="chat-del-btn"
                    title="Delete chat"
                    onClick={(ev) => handleDeleteChat(c.id, ev)}
                  >
                    ✕
                  </button>
                )}
              </div>
            ))}
          </div>
        </section>

        {/* Workspace Directory & File Tree */}
        <section className="rail-section" style={{ borderBottom: "none" }}>
          <div className="rail-section-head">
            <span>Workspace</span>
            <div style={{ display: "flex", gap: 4 }}>
              <button className="rail-mini-btn" onClick={handleNewFile} title="New file">
                + File
              </button>
              <button
                className="rail-mini-btn"
                onClick={() => openFolderPicker(project?.workspaceDir)}
              >
                Open Folder
              </button>
            </div>
          </div>
          <div className="workspace-path-bar" title={project?.workspaceDir || ""}>
            {project?.workspaceDir || "Loading..."}
          </div>
          <div className="rail-list">
            {fileTree.length === 0 ? (
              <div style={{ padding: "8px 10px", fontSize: 11.5, color: "#71717a" }}>
                Empty directory. Send a prompt or click + File.
              </div>
            ) : (
              renderTreeNodes(fileTree)
            )}
          </div>
        </section>
      </aside>

      {/* CENTER PANE: Agent Chat + Code Editor + Checkpoints */}
      <main className="center-pane">
        <header className="ide-topbar">
          <div className="topbar-left">
            <button
              className={`tab-btn ${centerTab === "agent" ? "active" : ""}`}
              onClick={() => setCenterTab("agent")}
            >
              Agent
            </button>
            <button
              className={`tab-btn ${centerTab === "editor" ? "active" : ""}`}
              onClick={() => setCenterTab("editor")}
            >
              Editor {editorDirty ? "•" : ""}
            </button>
            <button
              className={`tab-btn ${centerTab === "checkpoints" ? "active" : ""}`}
              onClick={() => setCenterTab("checkpoints")}
            >
              History ({project?.checkpoints.length ?? 0})
            </button>
          </div>

          <div className="topbar-right">
            <button className="pill-btn orange" disabled={isRunning} onClick={handleRunBuild}>
              ▶ Build & Run
            </button>
            <button className="pill-btn" onClick={() => setSettingsOpen(true)}>
              ⚙ {settings?.llmMode === "live" ? `AI: ${settings.provider}` : "AI: Local"}
            </button>
            <button className="pill-btn" onClick={() => setShowPreview((v) => !v)}>
              {showPreview ? "Hide Preview" : "Show Preview"}
            </button>
          </div>
        </header>

        {centerTab === "agent" && (
          <>
            <div className="feed-scroll">
              {runs.length === 0 && (
                <div className="welcome-card">
                  <h2>What should we build in Bazic?</h2>
                  <p>
                    Working directly in{" "}
                    <code style={{ color: "#fb923c" }}>{project?.workspaceDir}</code>. Every change
                    is verified by the real local <code>bazic</code> LLVM compiler, auto-healed on
                    type errors, and launched live on the right.
                  </p>
                  <div className="starter-grid">
                    {STARTER_PROMPTS.map((sp) => (
                      <button key={sp} className="starter-btn" onClick={() => runPrompt(sp)}>
                        {sp}
                      </button>
                    ))}
                  </div>
                </div>
              )}

              {runs.map((r) => (
                <div key={r.runId} className="turn-card">
                  <div className="turn-prompt">
                    {r.selectedElement && (
                      <span style={{ color: "#fb923c", marginRight: 6 }}>
                        [{r.selectedElement.componentName} · L{r.selectedElement.line}]
                      </span>
                    )}
                    {r.prompt}
                  </div>

                  <div
                    className="track-a-pill"
                    onClick={() => setExpandedRun((e) => ({ ...e, [r.runId]: !e[r.runId] }))}
                  >
                    <span>
                      {r.status === "running"
                        ? "⏳ Compiling with local Bazic LLVM compiler..."
                        : r.status === "done"
                          ? `✓ Compiled cleanly${r.buildMs ? ` (${r.buildMs}ms)` : ""}${r.healedCount > 0 ? ` · Auto-healed (${r.healedCount})` : ""}`
                          : "✕ Build needs adjustment"}
                    </span>
                    <span>{expandedRun[r.runId] ? "Hide steps" : "Steps"}</span>
                  </div>

                  {expandedRun[r.runId] && (
                    <div className="track-a-steps">
                      {r.executionLogs.map((log, i) => (
                        <div key={i}>• {log}</div>
                      ))}
                    </div>
                  )}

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
                      <p style={{ color: "#9b9ba8" }}>{r.rationale.whyStructuredThisWay}</p>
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
            </div>

            <footer className="composer">
              {selectedElement && (
                <div className="selected-chip">
                  <span>
                    🎯 Editing <strong>{selectedElement.componentName}</strong> (
                    {selectedElement.file}:{selectedElement.line})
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
                      ? `Describe how to change ${selectedElement.componentName}...`
                      : "Ask Bazic Antigravity to build, edit, or refactor your app... (Ctrl+Enter)"
                  }
                />
                <button
                  className="send-btn"
                  disabled={isRunning || !prompt.trim()}
                  onClick={() => runPrompt()}
                >
                  {isRunning ? "..." : "Send"}
                </button>
              </div>
            </footer>
          </>
        )}

        {centerTab === "editor" && (
          <div className="editor-pane">
            <div className="editor-bar">
              <span>{openFilePath || "Select a file from Workspace on the left"}</span>
              <div style={{ display: "flex", gap: 6 }}>
                <button
                  className="pill-btn"
                  disabled={!openFilePath || !editorDirty}
                  onClick={() => handleSaveEditor(false)}
                >
                  Save
                </button>
                <button
                  className="pill-btn orange"
                  disabled={!openFilePath || isRunning}
                  onClick={() => handleSaveEditor(true)}
                >
                  Save & Build
                </button>
              </div>
            </div>
            <textarea
              className="editor-textarea"
              value={editorContent}
              spellCheck={false}
              onChange={(e) => {
                setEditorContent(e.target.value);
                setEditorDirty(true);
              }}
              onKeyDown={(e) => {
                if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "s") {
                  e.preventDefault();
                  handleSaveEditor(false);
                }
              }}
              placeholder="Click any file in the Workspace Explorer on the left to inspect or edit it."
            />
            {editorStatus && <div className="editor-status">{editorStatus}</div>}
          </div>
        )}

        {centerTab === "checkpoints" && (
          <div className="feed-scroll">
            {(project?.checkpoints.length ?? 0) === 0 ? (
              <div className="welcome-card">
                <h2>No checkpoints yet</h2>
                <p>Every verified native build automatically creates a 1-click rollback point.</p>
              </div>
            ) : (
              project?.checkpoints.map((cp) => (
                <div
                  key={cp.id}
                  className={`checkpoint-card ${project.activeCheckpointId === cp.id ? "active" : ""}`}
                >
                  <div>
                    <div style={{ fontWeight: 600, fontSize: 13 }}>{cp.label}</div>
                    <div style={{ fontSize: 11.5, color: "#9b9ba8", marginTop: 3 }}>
                      Theme: {cp.theme} · {new Date(cp.createdAt).toLocaleTimeString()}
                    </div>
                  </div>
                  <button
                    className="pill-btn"
                    disabled={isRunning || project.activeCheckpointId === cp.id}
                    onClick={() => handleRestoreCheckpoint(cp.id)}
                  >
                    {project.activeCheckpointId === cp.id ? "Active" : "Restore"}
                  </button>
                </div>
              ))
            )}
          </div>
        )}
      </main>

      {/* RIGHT PANE: Live Native Preview + Click-to-Edit Inspector */}
      {showPreview && (
        <section className="right-panel">
          <div className="preview-toolbar">
            <div className="toolbar-group">
              <button
                className={`pill-btn ${inspectMode ? "orange" : ""}`}
                disabled={!previewUrl}
                onClick={() => setInspectMode((v) => !v)}
              >
                {inspectMode ? "🎯 Click Element..." : "Click-to-Edit"}
              </button>
              <button
                className="pill-btn"
                disabled={!previewUrl}
                onClick={() => setPreviewNonce((n) => n + 1)}
              >
                Reload
              </button>
            </div>

            <div className="url-bar">
              {previewUrl ? `native · ${project?.sandbox.previewUrl}` : "Preview idle"}
            </div>

            <div className="toolbar-group">
              {(["desktop", "tablet", "mobile"] as const).map((vp) => (
                <button
                  key={vp}
                  className={`pill-btn ${viewport === vp ? "orange" : ""}`}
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
                <h3>Live Native Preview</h3>
                <p>
                  Send a prompt or click <strong>▶ Build & Run</strong> to compile your workspace
                  with Bazic LLVM and preview it here.
                </p>
              </div>
            )}
          </div>
        </section>
      )}

      {/* FOLDER PICKER MODAL */}
      {folderModalOpen && browseData && (
        <div className="modal-backdrop" onClick={() => setFolderModalOpen(false)}>
          <div className="modal-card" onClick={(e) => e.stopPropagation()}>
            <div className="modal-head">
              <h3>Open Workspace Folder</h3>
              <button className="pill-btn" onClick={() => setFolderModalOpen(false)}>
                ✕
              </button>
            </div>
            <div className="workspace-path-bar" style={{ margin: 0 }}>
              {browseData.currentDir}
            </div>
            <div className="folder-list">
              {browseData.parentDir && (
                <div
                  className="folder-row"
                  onClick={() => openFolderPicker(browseData.parentDir!)}
                >
                  <span>⬆️</span>
                  <span>.. (Parent Directory)</span>
                </div>
              )}
              {browseData.directories.map((d) => (
                <div
                  key={d.path}
                  className="folder-row"
                  onClick={() => openFolderPicker(d.path)}
                >
                  <span>📁</span>
                  <span>{d.name}</span>
                </div>
              ))}
            </div>
            <div style={{ display: "flex", gap: 6 }}>
              <input
                className="field-input"
                style={{ flex: 1 }}
                value={newFolderName}
                onChange={(e) => setNewFolderName(e.target.value)}
                placeholder="Create new folder here..."
              />
              <button className="pill-btn" onClick={handleCreateSubfolder}>
                + Create
              </button>
            </div>
            <div className="modal-actions">
              <button className="pill-btn" onClick={() => setFolderModalOpen(false)}>
                Cancel
              </button>
              <button
                className="pill-btn orange"
                onClick={() => handleSelectWorkspaceFolder(browseData.currentDir)}
              >
                Open This Folder
              </button>
            </div>
          </div>
        </div>
      )}

      {/* AI & COMPILER SETTINGS MODAL */}
      {settingsOpen && (
        <div className="modal-backdrop" onClick={() => setSettingsOpen(false)}>
          <div className="modal-card" onClick={(e) => e.stopPropagation()}>
            <div className="modal-head">
              <h3>AI Provider & Compiler Settings</h3>
              <button className="pill-btn" onClick={() => setSettingsOpen(false)}>
                ✕
              </button>
            </div>
            <p style={{ margin: 0, fontSize: 12.5, color: "#9b9ba8" }}>
              Works immediately in <strong>Local Architect</strong> mode with zero API key, or
              connect Gemini / OpenAI / Ollama for unlimited custom generation.
            </p>
            <div className="field-group">
              <label>AI Provider</label>
              <select
                className="field-input"
                value={cfgProvider}
                onChange={(e) => {
                  const p = e.target.value as LLMProvider;
                  setCfgProvider(p);
                  if (p === "gemini") {
                    setCfgBaseUrl("https://generativelanguage.googleapis.com/v1beta");
                    setCfgModel("gemini-2.5-flash");
                  } else if (p === "openai") {
                    setCfgBaseUrl("https://api.openai.com/v1");
                    setCfgModel("gpt-4o-mini");
                  } else if (p === "custom") {
                    setCfgBaseUrl("http://127.0.0.1:11434/v1");
                    setCfgModel("qwen2.5-coder");
                  }
                }}
              >
                <option value="local-architect">Local Bazic Architect (Built-in, No API Key)</option>
                <option value="gemini">Google Gemini API</option>
                <option value="openai">OpenAI API</option>
                <option value="custom">Custom OpenAI-Compatible (Ollama / OpenRouter / Groq)</option>
              </select>
            </div>

            {cfgProvider !== "local-architect" && (
              <>
                <div className="field-group">
                  <label>
                    API Key {settings?.hasApiKey ? `(Saved: ${settings.apiKeyPreview})` : ""}
                  </label>
                  <input
                    className="field-input"
                    type="password"
                    value={cfgApiKey}
                    onChange={(e) => setCfgApiKey(e.target.value)}
                    placeholder="Paste API key (leave blank to keep existing or for local Ollama)"
                  />
                </div>
                <div className="field-group">
                  <label>Model</label>
                  <input
                    className="field-input"
                    value={cfgModel}
                    onChange={(e) => setCfgModel(e.target.value)}
                  />
                </div>
                <div className="field-group">
                  <label>API Base URL</label>
                  <input
                    className="field-input"
                    value={cfgBaseUrl}
                    onChange={(e) => setCfgBaseUrl(e.target.value)}
                  />
                </div>
              </>
            )}

            <div className="modal-actions">
              <button className="pill-btn" onClick={() => setSettingsOpen(false)}>
                Cancel
              </button>
              <button className="pill-btn orange" onClick={handleSaveSettings}>
                Save Settings
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
