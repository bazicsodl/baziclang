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

interface SpeechRecognitionLike {
  continuous: boolean;
  interimResults: boolean;
  lang: string;
  onresult: ((ev: { results: ArrayLike<{ 0: { transcript: string } }> }) => void) | null;
  onerror: (() => void) | null;
  onend: (() => void) | null;
  start: () => void;
  stop: () => void;
}

const QUICK_IDEAS = [
  "Build a booking site for a design studio",
  "Build a SaaS dashboard with team invites",
  "Build a sneaker drop waitlist page",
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

  const [tab, setTab] = useState<"chat" | "code" | "history">("chat");
  const [showPreview, setShowPreview] = useState(false);
  const [inspectMode, setInspectMode] = useState(false);
  const [viewport, setViewport] = useState<"desktop" | "tablet" | "mobile">("desktop");
  const [selectedElement, setSelectedElement] = useState<ElementSelection | null>(null);
  const [previewNonce, setPreviewNonce] = useState(0);

  // Code Editor
  const [openFilePath, setOpenFilePath] = useState<string | null>(null);
  const [editorContent, setEditorContent] = useState("");
  const [editorDirty, setEditorDirty] = useState(false);
  const [editorStatus, setEditorStatus] = useState("");

  // Hold-to-Talk Voice
  const [isListening, setIsListening] = useState(false);
  const [voiceSupported, setVoiceSupported] = useState(false);
  const recognitionRef = useRef<SpeechRecognitionLike | null>(null);
  const voiceTranscriptRef = useRef("");

  // Modals
  const [folderModalOpen, setFolderModalOpen] = useState(false);
  const [browseData, setBrowseData] = useState<FolderBrowseResult | null>(null);
  const [newFolderName, setNewFolderName] = useState("");

  const [settingsOpen, setSettingsOpen] = useState(false);
  const [settings, setSettings] = useState<PublicStudioSettings | null>(null);
  const [cfgProvider, setCfgProvider] = useState<LLMProvider>("local-architect");
  const [cfgApiKey, setCfgApiKey] = useState("");
  const [cfgBaseUrl, setCfgBaseUrl] = useState("");
  const [cfgModel, setCfgModel] = useState("");

  const iframeRef = useRef<HTMLIFrameElement | null>(null);
  const inputRef = useRef<HTMLTextAreaElement | null>(null);
  const endRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    const w = window as unknown as Record<string, unknown>;
    setVoiceSupported(Boolean(w.SpeechRecognition || w.webkitSpeechRecognition));
  }, []);

  useEffect(() => {
    endRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [runs.length]);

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
    setShowPreview(Boolean(data.sandbox.running));
    await refreshFileTree(data.workspaceDir);
    if (data.files["main.bz"]) {
      setOpenFilePath(`${data.workspaceDir.replace(/[\\/]+$/, "")}\\main.bz`);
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
      await loadConversation(list[0]?.id || "default");
    })();
  }, []);

  useEffect(() => {
    iframeRef.current?.contentWindow?.postMessage(
      { type: "bazic-studio:set-inspect", enabled: inspectMode },
      "*"
    );
  }, [inspectMode, previewNonce]);

  useEffect(() => {
    const onMsg = (ev: MessageEvent) => {
      if (!ev.data || ev.data.type !== "bazic-studio:element-selected") return;
      const p = ev.data.payload as ElementSelection;
      const matched = project?.astNodes.find((n) => n.id === p.astId);
      setSelectedElement({ ...p, snippet: matched?.snippet, endLine: matched?.end_line });
      setInspectMode(false);
      setTab("chat");
      inputRef.current?.focus();
    };
    window.addEventListener("message", onMsg);
    return () => window.removeEventListener("message", onMsg);
  }, [project]);

  // Hold-to-Talk Voice handlers
  const startVoiceHold = () => {
    if (!voiceSupported || isListening || isRunning) return;
    const w = window as unknown as Record<string, new () => SpeechRecognitionLike>;
    const Ctor = w.SpeechRecognition || w.webkitSpeechRecognition;
    if (!Ctor) return;
    const rec = new Ctor();
    rec.continuous = true;
    rec.interimResults = true;
    rec.lang = "en-US";
    voiceTranscriptRef.current = "";
    rec.onresult = (ev) => {
      let text = "";
      for (let i = 0; i < ev.results.length; i++) {
        text += ev.results[i][0].transcript;
      }
      voiceTranscriptRef.current = text.trim();
      setPrompt(voiceTranscriptRef.current);
    };
    rec.onerror = () => setIsListening(false);
    rec.onend = () => {
      setIsListening(false);
      const finalText = voiceTranscriptRef.current.trim();
      voiceTranscriptRef.current = "";
      if (finalText) {
        runPrompt(finalText);
      }
    };
    recognitionRef.current = rec;
    setIsListening(true);
    rec.start();
  };

  const stopVoiceHold = () => {
    if (!isListening || !recognitionRef.current) return;
    try {
      recognitionRef.current.stop();
    } catch {
      setIsListening(false);
    }
  };

  const handleNewChat = async () => {
    const r = await fetch("/api/conversations", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name: "New Chat", theme: "bazic-orange" }),
    });
    if (!r.ok) return;
    const created = (await r.json()) as ProjectState;
    await refreshConversations();
    await loadConversation(created.id);
    setTab("chat");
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
    if (r.ok) setBrowseData((await r.json()) as FolderBrowseResult);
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

  const handleSelectFolder = async (dir: string) => {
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
    setEditorStatus("");
    setTab("code");
  };

  const handleSaveEditor = async (alsoBuild: boolean) => {
    const targetPath =
      openFilePath || (project?.workspaceDir ? `${project.workspaceDir}\\main.bz` : "");
    if (!targetPath) return;
    if (!openFilePath) setOpenFilePath(targetPath);
    const wr = await fetch("/api/fs/write", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ path: targetPath, content: editorContent }),
    });
    if (!wr.ok) {
      setEditorStatus("Save failed");
      return;
    }
    setEditorDirty(false);
    setEditorStatus("Saved");
    if (project) await refreshFileTree(project.workspaceDir);
    if (alsoBuild) await handleRunBuild();
  };

  const handleRunBuild = async () => {
    setIsRunning(true);
    setEditorStatus("Building...");
    try {
      const r = await fetch(`/api/conversations/${encodeURIComponent(activeId)}/build`, {
        method: "POST",
      });
      const data = await r.json();
      if (!r.ok) {
        setEditorStatus(data.diagnostics?.[0]?.message || data.error || "Build failed");
      } else {
        setProject(data.project);
        setShowPreview(true);
        setPreviewNonce((n) => n + 1);
        setEditorStatus(`Built in ${data.buildMs}ms`);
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
    if (cfgApiKey.trim()) body.apiKey = cfgApiKey.trim();
    const r = await fetch("/api/settings", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    if (r.ok) {
      setSettings((await r.json()) as PublicStudioSettings);
      setCfgApiKey("");
      setSettingsOpen(false);
    }
  };

  const runPrompt = async (textOverride?: string) => {
    const text = (textOverride ?? prompt).trim();
    if (!text || isRunning) return;
    setPrompt("");
    setIsRunning(true);
    setTab("chat");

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
        executionLogs: [],
        healedCount: 0,
      },
    ]);

    try {
      const resp = await fetch(`/api/conversations/${encodeURIComponent(activeId)}/generate`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ prompt: text, theme, selectedElement: currentSelected }),
      });
      if (!resp.body) return;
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
          let eventName = "message";
          let dataLine = "";
          for (const line of chunk.split("\n")) {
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
            if (donePayload.project.sandbox.running) {
              setShowPreview(true);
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
                } else if (ev.type === "architect_note") {
                  next.chatReply = ev.body;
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
                if (ev.type === "plan_updated") {
                  next.steps = ev.steps;
                } else if (ev.type === "tool_call") {
                  const list = [...(next.toolCalls || [])];
                  const idx = list.findIndex((t) => t.id === ev.toolCall.id);
                  if (idx >= 0) list[idx] = ev.toolCall;
                  else list.push(ev.toolCall);
                  next.toolCalls = list;
                } else if (ev.type === "file_written") {
                  next.executionLogs.push(`Wrote ${ev.file}`);
                } else if (ev.type === "compile_result") {
                  next.executionLogs.push(
                    `bazic ${ev.stage}: ${ev.ok ? "OK" : "retrying"} (${ev.durationMs}ms)`
                  );
                  if (ev.stage === "build" && ev.ok) next.buildMs = ev.durationMs;
                } else if (ev.type === "self_heal_attempt") {
                  next.healedCount += 1;
                } else if (ev.type === "sandbox_ready") {
                  next.executionLogs.push(`Live on :${ev.port}`);
                } else if (ev.type === "run_completed") {
                  next.status = "done";
                } else if (ev.type === "run_failed") {
                  next.status = "failed";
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
        setShowPreview(true);
        setPreviewNonce((n) => n + 1);
        await refreshFileTree(data.project.workspaceDir);
      }
    } finally {
      setIsRunning(false);
    }
  };

  const renderTree = (entries: FileTreeEntry[], depth = 0): React.ReactNode =>
    entries.map((entry) => (
      <React.Fragment key={entry.path}>
        <div
          className={`file-row ${openFilePath === entry.path ? "active" : ""}`}
          style={{ paddingLeft: 8 + depth * 12 }}
          onClick={() => entry.type === "file" && handleOpenFile(entry.path)}
          title={entry.path}
        >
          <span>{entry.type === "dir" ? "▸" : "•"}</span>
          <span>{entry.name}</span>
        </div>
        {entry.type === "dir" && entry.children && renderTree(entry.children, depth + 1)}
      </React.Fragment>
    ));

  const previewUrl = project?.sandbox.running
    ? `${project.sandbox.previewUrl}?_r=${previewNonce}`
    : null;
  const frameWidth = viewport === "desktop" ? "100%" : viewport === "tablet" ? "768px" : "390px";

  return (
    <div className={`shell ${showPreview ? "" : "no-preview"}`}>
      {/* LEFT SIDEBAR */}
      <aside className="rail">
        <div className="rail-head">
          <div className="brand">
            <div className="brand-dot">B</div>
            <div className="brand-name">Bazic Studio</div>
          </div>
          <button className="new-btn" onClick={handleNewChat}>
            <span style={{ color: "var(--accent)" }}>+</span> New Chat
          </button>
        </div>

        <div className="rail-block">
          <div className="rail-label">
            <span>Chats</span>
          </div>
          <div className="rail-scroll">
            {conversations.map((c) => (
              <div
                key={c.id}
                className={`chat-row ${c.id === activeId ? "active" : ""}`}
                onClick={() => loadConversation(c.id)}
              >
                <span className="chat-title">{c.title}</span>
                {conversations.length > 1 && (
                  <button className="del-x" onClick={(ev) => handleDeleteChat(c.id, ev)}>
                    ✕
                  </button>
                )}
              </div>
            ))}
          </div>
        </div>

        <div className="files-footer">
          <div className="rail-label">
            <span>Files</span>
            <button
              className="ghost-link"
              onClick={() => openFolderPicker(project?.workspaceDir)}
            >
              Open Folder
            </button>
          </div>
          <div className="folder-tag" title={project?.workspaceDir || ""}>
            {project?.workspaceDir.split(/[\\/]/).pop() || ""}
          </div>
          <div className="rail-scroll">{renderTree(fileTree)}</div>
        </div>
      </aside>

      {/* CENTER */}
      <main className="center">
        <header className="topbar">
          <div className="nav-tabs">
            <button
              className={`nav-tab ${tab === "chat" ? "active" : ""}`}
              onClick={() => setTab("chat")}
            >
              Chat
            </button>
            <button
              className={`nav-tab ${tab === "code" ? "active" : ""}`}
              onClick={() => setTab("code")}
            >
              Code{editorDirty ? " •" : ""}
            </button>
            <button
              className={`nav-tab ${tab === "history" ? "active" : ""}`}
              onClick={() => setTab("history")}
            >
              History
            </button>
          </div>

          <div className="top-actions">
            {previewUrl && (
              <button className="btn" onClick={() => setShowPreview((v) => !v)}>
                {showPreview ? "Hide Preview" : "Preview"}
              </button>
            )}
            <button className="btn" onClick={() => setSettingsOpen(true)} title="AI Settings">
              ⚙ {settings?.llmMode === "live" ? settings.model.split("/").pop() : "Local"}
            </button>
          </div>
        </header>

        {tab === "chat" && (
          <>
            <div className="chat-area">
              <div className="chat-inner">
                {runs.length === 0 && (
                  <div className="empty-hero">
                    <h1>What do you want to build?</h1>
                    <p>Chat naturally, hold the mic to talk, or describe an app in Bazic.</p>
                    <div className="quick-chips">
                      {QUICK_IDEAS.map((idea) => (
                        <button
                          key={idea}
                          className="quick-chip"
                          onClick={() => runPrompt(idea)}
                        >
                          {idea}
                        </button>
                      ))}
                    </div>
                  </div>
                )}

                {runs.map((r) => {
                  const hasSteps = Boolean(r.steps && r.steps.length > 0);
                  const hasTools = Boolean(r.toolCalls && r.toolCalls.length > 0);
                  const didBuild = !hasTools && (r.executionLogs.length > 0 || Boolean(r.rationale));
                  return (
                    <div key={r.runId} className="msg-group">
                      <div className="user-bubble">
                        {r.selectedElement && (
                          <span style={{ color: "#fb923c", marginRight: 6, fontSize: 12 }}>
                            @{r.selectedElement.componentName}
                          </span>
                        )}
                        {r.prompt}
                      </div>

                      <div className="ai-reply">
                        {/* Live Antigravity Step Checklist */}
                        {hasSteps && (
                          <div className="plan-card">
                            {r.steps!.map((st, idx) => (
                              <div key={idx} className={`plan-step ${st.status}`}>
                                <span className="plan-icon">
                                  {st.status === "done"
                                    ? "✓"
                                    : st.status === "in_progress"
                                      ? "◐"
                                      : st.status === "failed"
                                        ? "✕"
                                        : "○"}
                                </span>
                                <span>{st.title}</span>
                              </div>
                            ))}
                          </div>
                        )}

                        {/* Live Autonomous Tool Call Pills */}
                        {hasTools && (
                          <div className="tools-list">
                            {r.toolCalls!.map((tc) => (
                              <div key={tc.id} className={`tool-pill ${tc.status}`}>
                                <span>
                                  {tc.status === "running"
                                    ? "⏳"
                                    : tc.status === "error"
                                      ? "⚠"
                                      : "✓"}
                                </span>
                                <span>{tc.label}</span>
                              </div>
                            ))}
                          </div>
                        )}

                        {didBuild && (
                          <>
                            <button
                              className="step-toggle"
                              onClick={() =>
                                setExpandedRun((e) => ({ ...e, [r.runId]: !e[r.runId] }))
                              }
                            >
                              {r.status === "running"
                                ? "⏳ Building..."
                                : r.status === "done"
                                  ? `✓ Built${r.buildMs ? ` · ${r.buildMs}ms` : ""}${r.healedCount ? ` · healed ×${r.healedCount}` : ""}`
                                  : "Needs tweak"}
                              <span>{expandedRun[r.runId] ? "▾" : "▸"}</span>
                            </button>
                            {expandedRun[r.runId] && (
                              <div className="step-logs">
                                {r.executionLogs.map((l, i) => (
                                  <div key={i}>{l}</div>
                                ))}
                              </div>
                            )}
                          </>
                        )}

                        {r.chatReply && (
                          <p style={{ whiteSpace: "pre-wrap" }}>{r.chatReply}</p>
                        )}

                        {!r.chatReply && !r.rationale && r.status === "running" && !hasTools && !hasSteps && (
                          <p style={{ color: "var(--muted)" }}>
                            {r.planSummary || "Thinking..."}
                          </p>
                        )}

                        {r.rationale && (
                          <>
                            <p>
                              <strong>{r.rationale.headline}</strong> — {r.rationale.whatWasBuilt}
                            </p>
                            <div className="next-chips">
                              {r.rationale.nextSuggestions.slice(0, 3).map((s) => (
                                <button
                                  key={s}
                                  className="next-chip"
                                  onClick={() => runPrompt(s)}
                                >
                                  {s}
                                </button>
                              ))}
                            </div>
                          </>
                        )}
                      </div>
                    </div>
                  );
                })}
                <div ref={endRef} />
              </div>
            </div>

            <div className="composer-wrap">
              <div className={`composer-box ${isListening ? "listening" : ""}`}>
                {selectedElement && (
                  <div className="sel-pill">
                    <span>
                      Editing <strong>{selectedElement.componentName}</strong> (L
                      {selectedElement.line})
                    </span>
                    <button onClick={() => setSelectedElement(null)}>✕</button>
                  </div>
                )}

                <textarea
                  ref={inputRef}
                  className="composer-input"
                  rows={2}
                  value={prompt}
                  onChange={(e) => setPrompt(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" && !e.shiftKey) {
                      e.preventDefault();
                      runPrompt();
                    }
                  }}
                  placeholder={
                    isListening
                      ? "Listening... release mic to send"
                      : "Message Bazic Studio... (Enter to send)"
                  }
                />

                <div className="composer-bar">
                  <select
                    className="theme-select"
                    value={theme}
                    onChange={(e) => setTheme(e.target.value as ThemePreset)}
                    title="App Theme"
                  >
                    {STUDIO_THEMES.map((t) => (
                      <option key={t.id} value={t.id}>
                        {t.label}
                      </option>
                    ))}
                  </select>

                  <div className="composer-btns">
                    {voiceSupported && (
                      <button
                        type="button"
                        className={`mic-btn ${isListening ? "active" : ""}`}
                        onMouseDown={startVoiceHold}
                        onMouseUp={stopVoiceHold}
                        onMouseLeave={stopVoiceHold}
                        onTouchStart={(e) => {
                          e.preventDefault();
                          startVoiceHold();
                        }}
                        onTouchEnd={stopVoiceHold}
                        title="Hold to speak, release to send"
                      >
                        🎙 {isListening ? "Release" : "Hold"}
                      </button>
                    )}
                    <button
                      className="send-circle"
                      disabled={isRunning || !prompt.trim()}
                      onClick={() => runPrompt()}
                      title="Send"
                    >
                      ↑
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </>
        )}

        {tab === "code" && (
          <div className="editor-wrap">
            <div className="editor-head">
              <span>
                {openFilePath
                  ? openFilePath.split(/[\\/]/).pop()
                  : project?.workspaceDir
                    ? "main.bz (new)"
                    : "No file open"}
              </span>
              <div style={{ display: "flex", gap: 6, alignItems: "center" }}>
                {editorStatus && <span style={{ color: "var(--accent)" }}>{editorStatus}</span>}
                <button
                  className="btn"
                  disabled={(!openFilePath && !project?.workspaceDir) || !editorDirty}
                  onClick={() => handleSaveEditor(false)}
                >
                  Save
                </button>
                <button
                  className="btn accent"
                  disabled={(!openFilePath && !project?.workspaceDir) || isRunning}
                  onClick={() => handleSaveEditor(true)}
                >
                  Save & Run
                </button>
              </div>
            </div>
            <textarea
              className="editor-code"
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
              placeholder="Paste or write Bazic code here (saves to main.bz) and click Save & Run..."
            />
          </div>
        )}

        {tab === "history" && (
          <div className="chat-area">
            <div className="chat-inner">
              {(project?.checkpoints.length ?? 0) === 0 ? (
                <p style={{ color: "var(--muted)", textAlign: "center", marginTop: 40 }}>
                  No saved checkpoints yet.
                </p>
              ) : (
                project?.checkpoints.map((cp) => (
                  <div
                    key={cp.id}
                    style={{
                      display: "flex",
                      justifyContent: "space-between",
                      alignItems: "center",
                      padding: "12px 14px",
                      borderRadius: 10,
                      background: "var(--surface)",
                      border: `1px solid ${project.activeCheckpointId === cp.id ? "var(--accent)" : "var(--border)"}`,
                    }}
                  >
                    <div>
                      <div style={{ fontSize: 13, fontWeight: 600 }}>{cp.label}</div>
                      <div style={{ fontSize: 11.5, color: "var(--muted)" }}>
                        {new Date(cp.createdAt).toLocaleTimeString()} · {cp.theme}
                      </div>
                    </div>
                    <button
                      className="btn"
                      disabled={isRunning || project.activeCheckpointId === cp.id}
                      onClick={() => handleRestoreCheckpoint(cp.id)}
                    >
                      {project.activeCheckpointId === cp.id ? "Active" : "Restore"}
                    </button>
                  </div>
                ))
              )}
            </div>
          </div>
        )}
      </main>

      {/* RIGHT LIVE PREVIEW */}
      {showPreview && (
        <section className="preview-pane">
          <div className="preview-bar">
            <div style={{ display: "flex", gap: 6 }}>
              <button
                className={`btn ${inspectMode ? "accent" : ""}`}
                onClick={() => setInspectMode((v) => !v)}
              >
                {inspectMode ? "Click Element..." : "Click-to-Edit"}
              </button>
              <button className="btn" onClick={() => setPreviewNonce((n) => n + 1)}>
                ↻
              </button>
            </div>
            <div style={{ display: "flex", gap: 4 }}>
              {(["desktop", "tablet", "mobile"] as const).map((vp) => (
                <button
                  key={vp}
                  className={`btn ${viewport === vp ? "accent" : ""}`}
                  onClick={() => setViewport(vp)}
                >
                  {vp === "desktop" ? "Desk" : vp === "tablet" ? "Tab" : "Mob"}
                </button>
              ))}
            </div>
          </div>
          <div className="preview-body">
            {previewUrl && (
              <iframe
                ref={iframeRef}
                title="Live Preview"
                src={previewUrl}
                className="preview-iframe"
                style={{ width: frameWidth }}
                onLoad={() =>
                  iframeRef.current?.contentWindow?.postMessage(
                    { type: "bazic-studio:set-inspect", enabled: inspectMode },
                    "*"
                  )
                }
              />
            )}
          </div>
        </section>
      )}

      {/* FOLDER PICKER MODAL */}
      {folderModalOpen && browseData && (
        <div className="modal-bg" onClick={() => setFolderModalOpen(false)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <h3>Open Folder</h3>
            <div className="folder-tag" style={{ margin: 0 }}>
              {browseData.currentDir}
            </div>
            <div className="folder-box">
              {browseData.parentDir && (
                <div
                  className="folder-item"
                  onClick={() => openFolderPicker(browseData.parentDir!)}
                >
                  ⬆ ..
                </div>
              )}
              {browseData.directories.map((d) => (
                <div key={d.path} className="folder-item" onClick={() => openFolderPicker(d.path)}>
                  📁 {d.name}
                </div>
              ))}
            </div>
            <div style={{ display: "flex", gap: 6 }}>
              <input
                className="input"
                style={{ flex: 1 }}
                value={newFolderName}
                onChange={(e) => setNewFolderName(e.target.value)}
                placeholder="New folder name..."
              />
              <button className="btn" onClick={handleCreateSubfolder}>
                + Create
              </button>
            </div>
            <div className="modal-foot">
              <button className="btn" onClick={() => setFolderModalOpen(false)}>
                Cancel
              </button>
              <button
                className="btn accent"
                onClick={() => handleSelectFolder(browseData.currentDir)}
              >
                Open Folder
              </button>
            </div>
          </div>
        </div>
      )}

      {/* AI SETTINGS MODAL */}
      {settingsOpen && (
        <div className="modal-bg" onClick={() => setSettingsOpen(false)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <h3>AI Settings</h3>
            <div className="field">
              <label>Provider</label>
              <select
                className="input"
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
                    setCfgBaseUrl("https://api.groq.com/openai/v1");
                    setCfgModel("openai/gpt-oss-120b");
                  }
                }}
              >
                <option value="local-architect">Local Architect (Built-in)</option>
                <option value="gemini">Google Gemini</option>
                <option value="openai">OpenAI</option>
                <option value="custom">Groq / Ollama / Custom</option>
              </select>
            </div>
            {cfgProvider !== "local-architect" && (
              <>
                <div className="field">
                  <label>
                    API Key {settings?.hasApiKey ? `(${settings.apiKeyPreview})` : ""}
                  </label>
                  <input
                    className="input"
                    type="password"
                    value={cfgApiKey}
                    onChange={(e) => setCfgApiKey(e.target.value)}
                    placeholder="Leave blank to keep saved key"
                  />
                </div>
                <div className="field">
                  <label>Model</label>
                  <input
                    className="input"
                    value={cfgModel}
                    onChange={(e) => setCfgModel(e.target.value)}
                  />
                </div>
                <div className="field">
                  <label>Base URL</label>
                  <input
                    className="input"
                    value={cfgBaseUrl}
                    onChange={(e) => setCfgBaseUrl(e.target.value)}
                  />
                </div>
              </>
            )}
            <div className="modal-foot">
              <button className="btn" onClick={() => setSettingsOpen(false)}>
                Cancel
              </button>
              <button className="btn accent" onClick={handleSaveSettings}>
                Save
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
