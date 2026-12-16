import { spawn, type ChildProcess } from "node:child_process";
import fs from "node:fs/promises";
import http from "node:http";
import net from "node:net";
import path from "node:path";
import type { SandboxStatus } from "@bazic-studio/contracts";

interface RunningSandbox {
  projectId: string;
  port: number;
  exePath: string;
  child: ChildProcess;
  startedAt: number;
  lastBuildMs: number;
}

function getFreePort(): Promise<number> {
  return new Promise((resolve, reject) => {
    const srv = net.createServer();
    srv.unref();
    srv.on("error", reject);
    srv.listen(0, "127.0.0.1", () => {
      const addr = srv.address();
      if (!addr || typeof addr === "string") {
        srv.close();
        reject(new Error("Failed to allocate free loopback port"));
        return;
      }
      const { port } = addr;
      srv.close(() => resolve(port));
    });
  });
}

async function waitForHttpReady(port: number, timeoutMs = 8000): Promise<number> {
  const start = Date.now();
  while (Date.now() - start < timeoutMs) {
    try {
      const ok = await new Promise<boolean>((resolve) => {
        const req = http.get(`http://127.0.0.1:${port}/`, { timeout: 600 }, (res) => {
          res.resume();
          resolve((res.statusCode ?? 500) < 500);
        });
        req.on("error", () => resolve(false));
        req.on("timeout", () => {
          req.destroy();
          resolve(false);
        });
      });
      if (ok) {
        return Date.now() - start;
      }
    } catch {
      // retry
    }
    await new Promise((r) => setTimeout(r, 60));
  }
  throw new Error(`Sandbox server on 127.0.0.1:${port} did not respond within ${timeoutMs}ms`);
}

function buildInspectorScript(previewPrefix: string): string {
  return `<script data-bazic-studio-inspector>
(function(){
  var INSPECT = false;
  var PREFIX = ${JSON.stringify(previewPrefix)};
  var overlay = document.createElement('div');
  overlay.id = '__bz_studio_overlay';
  overlay.style.cssText = 'position:fixed;pointer-events:none;z-index:2147483646;border:2px solid #f97316;background:rgba(249,115,22,0.14);border-radius:6px;display:none;transition:all 60ms ease;';
  var tag = document.createElement('div');
  tag.style.cssText = 'position:absolute;top:-24px;left:-2px;background:#ea580c;color:#fff;font:600 11px/1.2 ui-monospace,SFMono-Regular,Menlo,monospace;padding:3px 7px;border-radius:4px;white-space:nowrap;box-shadow:0 2px 8px rgba(0,0,0,0.35);';
  overlay.appendChild(tag);
  document.documentElement.appendChild(overlay);

  function parseAst(id){
    var parts = (id || '').split(':');
    return {
      astId: id,
      file: parts[0] || 'main.bz',
      line: parseInt(parts[1] || '0', 10) || 0,
      col: parseInt(parts[2] || '0', 10) || 0,
      componentName: parts.slice(3).join(':') || 'component'
    };
  }

  function findAstEl(target){
    var el = target;
    while (el && el !== document.documentElement) {
      if (el.getAttribute && el.getAttribute('data-bz-ast')) return el;
      el = el.parentElement;
    }
    return null;
  }

  window.addEventListener('message', function(ev){
    if (!ev.data || typeof ev.data !== 'object') return;
    if (ev.data.type === 'bazic-studio:set-inspect') {
      INSPECT = !!ev.data.enabled;
      document.documentElement.style.cursor = INSPECT ? 'crosshair' : '';
      if (!INSPECT) overlay.style.display = 'none';
    }
  });

  document.addEventListener('mousemove', function(ev){
    if (!INSPECT) return;
    var el = findAstEl(ev.target);
    if (!el) { overlay.style.display = 'none'; return; }
    var r = el.getBoundingClientRect();
    overlay.style.display = 'block';
    overlay.style.top = r.top + 'px';
    overlay.style.left = r.left + 'px';
    overlay.style.width = r.width + 'px';
    overlay.style.height = r.height + 'px';
    var info = parseAst(el.getAttribute('data-bz-ast'));
    tag.textContent = info.componentName + ' · L' + info.line;
  }, true);

  document.addEventListener('click', function(ev){
    if (!INSPECT) return;
    var el = findAstEl(ev.target);
    if (!el) return;
    ev.preventDefault();
    ev.stopPropagation();
    var info = parseAst(el.getAttribute('data-bz-ast'));
    window.parent.postMessage({
      type: 'bazic-studio:element-selected',
      payload: {
        astId: info.astId,
        componentName: info.componentName,
        file: info.file,
        line: info.line,
        col: info.col,
        tagName: el.tagName.toLowerCase(),
        textPreview: (el.innerText || '').trim().slice(0, 80)
      }
    }, '*');
  }, true);

  // Rewrite root-relative anchor/form navigations inside the preview iframe
  document.addEventListener('DOMContentLoaded', function(){
    document.querySelectorAll('a[href^="/"], form[action^="/"]').forEach(function(node){
      var attr = node.tagName === 'FORM' ? 'action' : 'href';
      var val = node.getAttribute(attr);
      if (val && !val.startsWith(PREFIX) && !val.startsWith('//')) {
        node.setAttribute(attr, PREFIX + val);
      }
    });
  });
})();
</script>`;
}

function rewritePreviewHtml(html: string, previewPrefix: string): string {
  // Rewrite root-relative href="/..." and action="/..." so navigation stays inside /preview/:id
  const escapedPrefix = previewPrefix.replace(/\/$/, "");
  let out = html.replace(
    /\b(href|action)=["'](\/(?!\/)[^"']*)["']/gi,
    (_m, attr: string, target: string) => {
      if (target.startsWith(escapedPrefix + "/") || target === escapedPrefix) {
        return `${attr}="${target}"`;
      }
      return `${attr}="${escapedPrefix}${target}"`;
    }
  );
  const script = buildInspectorScript(escapedPrefix);
  if (out.includes("</body>")) {
    out = out.replace("</body>", `${script}</body>`);
  } else {
    out += script;
  }
  return out;
}

export class SandboxManager {
  private readonly sandboxes = new Map<string, RunningSandbox>();

  getStatus(projectId: string): SandboxStatus {
    const sb = this.sandboxes.get(projectId);
    if (!sb) {
      return { running: false, previewUrl: null, port: null, lastBuildMs: null };
    }
    return {
      running: true,
      previewUrl: `/preview/${encodeURIComponent(projectId)}/`,
      port: sb.port,
      lastBuildMs: sb.lastBuildMs,
    };
  }

  async stop(projectId: string): Promise<void> {
    const existing = this.sandboxes.get(projectId);
    if (!existing) return;
    this.sandboxes.delete(projectId);
    await new Promise<void>((resolve) => {
      let settled = false;
      const done = () => {
        if (settled) return;
        settled = true;
        resolve();
      };
      existing.child.once("exit", done);
      try {
        existing.child.kill();
      } catch {
        done();
      }
      setTimeout(done, 1500);
    });
    // Best-effort cleanup of old executable
    try {
      await fs.unlink(existing.exePath);
    } catch {
      // ignore if already removed or briefly locked
    }
  }

  async stopAll(): Promise<void> {
    await Promise.all(Array.from(this.sandboxes.keys()).map((id) => this.stop(id)));
  }

  async start(
    projectId: string,
    exePath: string,
    cwd: string,
    lastBuildMs: number
  ): Promise<{ port: number; previewUrl: string; startupMs: number }> {
    await this.stop(projectId);
    const port = await getFreePort();
    const child = spawn(exePath, [], {
      cwd,
      env: {
        ...process.env,
        BAZIC_PORT: String(port),
        PORT: String(port),
      },
      windowsHide: true,
      stdio: ["ignore", "pipe", "pipe"],
    });

    let stderrLog = "";
    child.stderr.on("data", (d) => {
      stderrLog += d.toString("utf8").slice(-2000);
    });
    child.on("exit", () => {
      const cur = this.sandboxes.get(projectId);
      if (cur && cur.child === child) {
        this.sandboxes.delete(projectId);
      }
    });

    try {
      const startupMs = await waitForHttpReady(port, 8000);
      this.sandboxes.set(projectId, {
        projectId,
        port,
        exePath,
        child,
        startedAt: Date.now(),
        lastBuildMs,
      });
      // Clean up stale binaries in .studio-build/
      const buildDir = path.dirname(exePath);
      try {
        const files = await fs.readdir(buildDir);
        for (const f of files) {
          const full = path.join(buildDir, f);
          if (full !== exePath && f.startsWith("app-")) {
            fs.unlink(full).catch(() => {});
          }
        }
      } catch {
        // ignore
      }
      return {
        port,
        previewUrl: `/preview/${encodeURIComponent(projectId)}/`,
        startupMs,
      };
    } catch (err) {
      try {
        child.kill();
      } catch {
        // ignore
      }
      throw new Error(
        `${err instanceof Error ? err.message : String(err)}${stderrLog ? ` | stderr: ${stderrLog}` : ""}`
      );
    }
  }

  /**
   * Reverse-proxies `/preview/:id/*` to the running native Bazic binary,
   * injecting the non-invasive AST click-to-edit inspector overlay into HTML responses.
   */
  async proxyRequest(
    projectId: string,
    req: http.IncomingMessage,
    res: http.ServerResponse,
    subPath: string
  ): Promise<void> {
    const sb = this.sandboxes.get(projectId);
    if (!sb) {
      res.writeHead(503, { "Content-Type": "text/html; charset=utf-8" });
      res.end(
        `<!doctype html><html><body style="font-family:system-ui;background:#09090b;color:#d4d4d8;display:grid;place-items:center;height:100vh;margin:0"><div style="text-align:center"><h2 style="color:#f97316">Preview is idle</h2><p>Send a prompt on the left to compile and launch your Bazic app.</p></div></body></html>`
      );
      return;
    }

    const bodyChunks: Buffer[] = [];
    for await (const chunk of req) {
      bodyChunks.push(Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk));
    }
    const body = Buffer.concat(bodyChunks);

    const headers: Record<string, string | string[] | undefined> = { ...req.headers };
    delete headers["host"];
    delete headers["accept-encoding"]; // ensure uncompressed HTML so we can inject inspector cleanly
    headers["connection"] = "close";
    if (body.length > 0) {
      headers["content-length"] = String(body.length);
    }

    const targetPath = subPath.startsWith("/") ? subPath : `/${subPath}`;
    await new Promise<void>((resolve) => {
      const upstream = http.request(
        {
          hostname: "127.0.0.1",
          port: sb.port,
          path: targetPath,
          method: req.method || "GET",
          headers,
          timeout: 10_000,
        },
        (upRes) => {
          const chunks: Buffer[] = [];
          upRes.on("data", (c) => chunks.push(Buffer.isBuffer(c) ? c : Buffer.from(c)));
          upRes.on("end", () => {
            const rawBuf = Buffer.concat(chunks);
            const outHeaders: http.OutgoingHttpHeaders = { ...upRes.headers };
            delete outHeaders["content-length"];
            delete outHeaders["transfer-encoding"];
            const previewPrefix = `/preview/${encodeURIComponent(projectId)}`;
            // Rewrite 302/303 Location redirects to stay inside /preview/:id
            if (typeof outHeaders.location === "string" && outHeaders.location.startsWith("/")) {
              outHeaders.location = `${previewPrefix}${outHeaders.location}`;
            }
            const ct = String(upRes.headers["content-type"] || "");
            if (ct.includes("text/html")) {
              const html = rewritePreviewHtml(rawBuf.toString("utf8"), previewPrefix);
              outHeaders["content-type"] = "text/html; charset=utf-8";
              outHeaders["cache-control"] = "no-store";
              res.writeHead(upRes.statusCode ?? 200, outHeaders);
              res.end(html);
            } else {
              res.writeHead(upRes.statusCode ?? 200, outHeaders);
              res.end(rawBuf);
            }
            resolve();
          });
        }
      );
      upstream.on("error", (err) => {
        if (!res.headersSent) {
          res.writeHead(502, { "Content-Type": "text/plain; charset=utf-8" });
          res.end(`Preview upstream error: ${err.message}`);
        }
        resolve();
      });
      if (body.length > 0) {
        upstream.write(body);
      }
      upstream.end();
    });
  }
}
