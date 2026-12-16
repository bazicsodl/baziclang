const vscode = require("vscode");
const { execFile } = require("child_process");

function getBazicBin() {
  return vscode.workspace.getConfiguration("bazic").get("executablePath", "bazic");
}

function getBackend() {
  return vscode.workspace.getConfiguration("bazic").get("backend", "llvm");
}

function activate(context) {
  const diagnostics = vscode.languages.createDiagnosticCollection("bazic");
  context.subscriptions.push(diagnostics);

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
      } catch {
        // ignore non-json output
      }
    });
  };

  context.subscriptions.push(
    vscode.workspace.onDidSaveTextDocument(checkDoc),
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

function deactivate() {}

module.exports = { activate, deactivate };
