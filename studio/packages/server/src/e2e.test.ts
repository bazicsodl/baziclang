import assert from "node:assert/strict";
import fs from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import { describe, it, before, after } from "node:test";
import { fileURLToPath } from "node:url";
import type { DualTrackEvent, ProjectState } from "@bazic-studio/contracts";
import { createStudioServer, type StudioServerInstance } from "./server.js";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, "..", "..", "..", "..");

async function consumeGenerateSSE(
  baseUrl: string,
  projectId: string,
  body: Record<string, unknown>
): Promise<{ events: DualTrackEvent[]; done: { ok: boolean; project: ProjectState } }> {
  const resp = await fetch(`${baseUrl}/api/projects/${projectId}/generate`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  assert.equal(resp.status, 200);
  const raw = await resp.text();
  const events: DualTrackEvent[] = [];
  let donePayload: { ok: boolean; project: ProjectState } | null = null;

  for (const block of raw.split("\n\n")) {
    const trimmed = block.trim();
    if (!trimmed) continue;
    let evName = "message";
    let data = "";
    for (const line of trimmed.split("\n")) {
      if (line.startsWith("event:")) evName = line.slice(6).trim();
      if (line.startsWith("data:")) data += line.slice(5).trim();
    }
    if (!data) continue;
    if (evName === "done") {
      donePayload = JSON.parse(data) as { ok: boolean; project: ProjectState };
    } else {
      events.push(JSON.parse(data) as DualTrackEvent);
    }
  }
  assert.ok(donePayload, "Expected final SSE done event");
  return { events, done: donePayload };
}

describe("Bazic Studio End-to-End Integration (Real Bazic LLVM Compiler)", () => {
  let studio: StudioServerInstance;
  let baseUrl: string;
  let tempProjectsDir: string;

  before(async () => {
    tempProjectsDir = await fs.mkdtemp(path.join(os.tmpdir(), "bazic-studio-e2e-"));
    studio = createStudioServer({
      repoRoot,
      projectsRoot: tempProjectsDir,
      port: 0,
    });
    const info = await studio.listen();
    baseUrl = info.url;
  });

  after(async () => {
    await studio.close();
    await fs.rm(tempProjectsDir, { recursive: true, force: true }).catch(() => {});
  });

  it("generates, compiles natively, self-heals broken code, click-to-edits an AST node, and rolls back checkpoints", async () => {
    // 1. Initial full-stack app generation via Dual-Track SSE
    const gen1 = await consumeGenerateSSE(baseUrl, "e2e", {
      prompt: 'Build me a booking website for "Atelier Sol" with a warm editorial theme.',
      theme: "warm-editorial",
    });

    assert.equal(
      gen1.done.ok,
      true,
      `Initial build should succeed. Events: ${JSON.stringify(
        gen1.events.filter((e) => e.track === "execution" && (e.type === "compile_result" || e.type === "run_failed")),
        null,
        2
      )}`
    );
    assert.ok(
      gen1.events.some((e) => e.track === "narration" && e.type === "plan_announced"),
      "Should emit Track B plan_announced"
    );
    assert.ok(
      gen1.events.some((e) => e.track === "narration" && e.type === "design_rationale"),
      "Should emit Track B design_rationale"
    );
    assert.ok(
      gen1.events.some((e) => e.track === "execution" && e.type === "sandbox_ready"),
      "Should emit Track A sandbox_ready"
    );

    const cp1Id = gen1.done.project.activeCheckpointId;
    assert.ok(cp1Id, "Expected first checkpoint ID");

    // Verify live native preview HTML + data-bz-ast + live JSON API
    const html1 = await (await fetch(`${baseUrl}/preview/e2e/`)).text();
    assert.ok(html1.includes("Atelier Sol"), `Preview HTML should render brand name. Got:\n${html1.slice(0, 500)}`);
    assert.ok(html1.includes('data-bz-ast="main.bz:'), "Preview HTML must carry exact AST attributes");
    assert.ok(html1.includes("data-bazic-studio-inspector"), "Preview proxy must inject inspector script");

    const apiResp = await (await fetch(`${baseUrl}/preview/e2e/api/bookings`)).json() as {
      brand: string;
      count: number;
    };
    assert.equal(apiResp.brand, "Atelier Sol");
    assert.equal(apiResp.count, 3);

    // 2. Compiler-in-the-Loop Self-Healing: inject a real type error into main.bz
    const originalSrc = gen1.done.project.files["main.bz"];
    const brokenSrc = originalSrc.replace(
      'let g_flash_notice: string = "";',
      'let g_flash_notice: int = "";'
    );
    assert.notEqual(brokenSrc, originalSrc);

    const healRun = await consumeGenerateSSE(baseUrl, "e2e", {
      prompt: "Verify self-healing on type mismatch",
      theme: "warm-editorial",
      seedSource: brokenSrc,
    });
    assert.equal(healRun.done.ok, true, "Self-healing run must recover and succeed");
    assert.ok(
      healRun.events.some(
        (e) => e.track === "execution" && e.type === "compile_result" && e.stage === "check" && !e.ok
      ),
      "Attempt 1 must genuinely fail real bazic check --json"
    );
    assert.ok(
      healRun.events.some((e) => e.track === "execution" && e.type === "self_heal_attempt"),
      "Must trigger self_heal_attempt"
    );
    assert.ok(
      healRun.events.some((e) => e.track === "narration" && e.type === "healing_explained"),
      "Must stream plain-English Track B healing explanation"
    );

    // 3. Visual Click-to-Edit: target exact bz_hero AST node
    const heroNode = healRun.done.project.astNodes.find(
      (n) => n.kind === "ui_component" && n.name === "bz_hero"
    );
    assert.ok(heroNode, "AST map must include bz_hero component");

    const editRun = await consumeGenerateSSE(baseUrl, "e2e", {
      prompt: 'Change headline to "Private Atelier Appointments"',
      theme: "warm-editorial",
      selectedElement: {
        astId: heroNode.id,
        componentName: heroNode.name,
        file: "main.bz",
        line: heroNode.line,
        col: heroNode.col,
        snippet: heroNode.snippet,
      },
    });
    assert.equal(editRun.done.ok, true, "Click-to-edit build should succeed");
    const htmlEdited = await (await fetch(`${baseUrl}/preview/e2e/`)).text();
    assert.ok(
      htmlEdited.includes("Private Atelier Appointments"),
      "Live preview should reflect the targeted AST element edit"
    );

    // 4. Checkpoint Rollback: restore checkpoint 1
    const restoreResp = await fetch(
      `${baseUrl}/api/projects/e2e/checkpoints/${encodeURIComponent(cp1Id)}/restore`,
      { method: "POST" }
    );
    assert.equal(restoreResp.status, 200);
    const htmlRestored = await (await fetch(`${baseUrl}/preview/e2e/`)).text();
    assert.ok(
      htmlRestored.includes("Reserve your next session with Atelier Sol"),
      "Restored checkpoint must serve original headline live"
    );
  });
});
