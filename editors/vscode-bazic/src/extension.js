const vscode = require("vscode");
const { execFile, spawn } = require("child_process");

function getBazicBin() {
  return vscode.workspace.getConfiguration("bazic").get("executablePath", "bazic");
}

function getLspBin() {
  return vscode.workspace.getConfiguration("bazic").get("lspPath", "bazlsp");
}

function getBackend() {
  return vscode.workspace.getConfiguration("bazic").get("backend", "llvm");
}

// Lightweight zero-dependency JSON-RPC client for `bazlsp`
class BazicLspClient {
  constructor() {
    this.proc = null;
    this.nextId = 1;
    this.pending = new Map();
    this.buf = Buffer.alloc(0);
  }

  start(rootUri) {
    try {
      this.proc = spawn(getLspBin(), [], { stdio: ["pipe", "pipe", "ignore"] });
      this.proc.on("error", () => { this.proc = null; });
      this.proc.stdout.on("data", (chunk) => this._onData(chunk));
      this.request("initialize", {
        processId: process.pid,
        rootUri: rootUri || null,
        capabilities: {},
      }).then(() => this.notify("initialized", {})).catch(() => {});
    } catch {
      this.proc = null;
    }
  }

  _send(msg) {
    if (!this.proc || !this.proc.stdin.writable) return;
    const json = JSON.stringify(msg);
    const header = `Content-Length: ${Buffer.byteLength(json, "utf8")}\r\n\r\n`;
    this.proc.stdin.write(header + json, "utf8");
  }

  notify(method, params) {
    this._send({ jsonrpc: "2.0", method, params });
  }

  request(method, params) {
    if (!this.proc) return Promise.resolve(null);
    const id = this.nextId++;
    return new Promise((resolve) => {
      this.pending.set(id, resolve);
      this._send({ jsonrpc: "2.0", id, method, params });
      setTimeout(() => {
        if (this.pending.has(id)) {
          this.pending.delete(id);
          resolve(null);
        }
      }, 2500);
    });
  }

  _onData(chunk) {
    this.buf = Buffer.concat([this.buf, chunk]);
    while (true) {
      const idx = this.buf.indexOf("\r\n\r\n");
      if (idx === -1) break;
      const head = this.buf.slice(0, idx).toString("ascii");
      const m = head.match(/Content-Length:\s*(\d+)/i);
      if (!m) { this.buf = Buffer.alloc(0); break; }
      const len = parseInt(m[1], 10);
      if (this.buf.length < idx + 4 + len) break;
      const body = this.buf.slice(idx + 4, idx + 4 + len).toString("utf8");
      this.buf = this.buf.slice(idx + 4 + len);
      try {
        const msg = JSON.parse(body);
        if (msg.id && this.pending.has(msg.id)) {
          const resolve = this.pending.get(msg.id);
          this.pending.delete(msg.id);
          resolve(msg.result ?? null);
        }
      } catch {}
    }
  }

  stop() {
    if (this.proc) {
      try { this.proc.kill(); } catch {}
      this.proc = null;
    }
  }
}

let lspClient = null;

function activate(context) {
  const diagnostics = vscode.languages.createDiagnosticCollection("bazic");
  context.subscriptions.push(diagnostics);

  const rootUri = vscode.workspace.workspaceFolders?.[0]?.uri?.toString() || null;
  lspClient = new BazicLspClient();
  lspClient.start(rootUri);

  const checkDoc = (doc) => {
    if (!doc || doc.languageId !== "bazic") return;
    execFile(getBazicBin(), ["check", "--json", doc.fileName], (err, stdout) => {
      diagnostics.delete(doc.uri);
      try {
        const res = JSON.parse(stdout || "{}");
        if (res.ok || !Array.isArray(res.diagnostics)) return;
        const items = res.diagnostics.map((d) => {
          const line = Math.max(0, (d.line || 1) - 1);
          const col = Math.max(0, (d.col || 1) - 1);
          const range = new vscode.Range(line, col, line, col + 12);
          return new vscode.Diagnostic(range, `[${d.code || "BAZIC"}] ${d.message}`, vscode.DiagnosticSeverity.Error);
        });
        diagnostics.set(doc.uri, items);
      } catch {}
    });
  };

  context.subscriptions.push(
    vscode.workspace.onDidOpenTextDocument((doc) => {
      if (doc.languageId === "bazic" && lspClient) {
        lspClient.notify("textDocument/didOpen", {
          textDocument: { uri: doc.uri.toString(), languageId: "bazic", version: doc.version, text: doc.getText() },
        });
      }
    }),
    vscode.workspace.onDidChangeTextDocument((ev) => {
      if (ev.document.languageId === "bazic" && lspClient) {
        lspClient.notify("textDocument/didChange", {
          textDocument: { uri: ev.document.uri.toString(), version: ev.document.version },
          contentChanges: [{ text: ev.document.getText() }],
        });
      }
    }),
    vscode.workspace.onDidSaveTextDocument(checkDoc),
    vscode.languages.registerHoverProvider("bazic", {
      async provideHover(doc, pos) {
        const res = await lspClient?.request("textDocument/hover", {
          textDocument: { uri: doc.uri.toString() },
          position: { line: pos.line, character: pos.character },
        });
        const val = res?.contents?.value || (typeof res?.contents === "string" ? res.contents : null);
        return val ? new vscode.Hover(new vscode.MarkdownString(val)) : null;
      },
    }),
    vscode.languages.registerCompletionItemProvider("bazic", {
      async provideCompletionItems(doc, pos) {
        const res = await lspClient?.request("textDocument/completion", {
          textDocument: { uri: doc.uri.toString() },
          position: { line: pos.line, character: pos.character },
        });
        const list = Array.isArray(res) ? res : res?.items || [];
        return list.map((it) => {
          const ci = new vscode.CompletionItem(it.label, vscode.CompletionItemKind.Function);
          if (it.detail) ci.detail = it.detail;
          return ci;
        });
      },
    }, ".", "_"),
    vscode.commands.registerCommand("bazic.checkFile", () => {
      if (vscode.window.activeTextEditor) checkDoc(vscode.window.activeTextEditor.document);
    }),
    vscode.commands.registerCommand("bazic.formatFile", () => {
      const ed = vscode.window.activeTextEditor;
      if (!ed) return;
      execFile(getBazicBin(), ["fmt", ed.document.fileName], (err) => {
        if (err) vscode.window.showErrorMessage(`bazic fmt failed: ${err.message}`);
      });
    }),
    vscode.commands.registerCommand("bazic.runFile", () => {
      const ed = vscode.window.activeTextEditor;
      if (!ed) return;
      const term = vscode.window.createTerminal("Bazic Run");
      term.show();
      term.sendText(`${getBazicBin()} run --backend ${getBackend()} "${ed.document.fileName}"`);
    })
  );
}

function deactivate() {
  lspClient?.stop();
}

module.exports = { activate, deactivate };
