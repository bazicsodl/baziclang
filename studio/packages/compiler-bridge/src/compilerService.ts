import { spawn } from "node:child_process";
import fs from "node:fs/promises";
import { existsSync } from "node:fs";
import path from "node:path";
import type {
  AstMapResult,
  CompilerBuildResult,
  CompilerCheckResult,
} from "@bazic-studio/contracts";

export interface BazicCompilerOptions {
  /** Absolute path to the Bazic-Lang repository root (contains cmd/bazic and std/) */
  repoRoot: string;
  /** Optional explicit path to a prebuilt bazic binary */
  bazicBin?: string;
  /** Optional explicit path to clang binary for LLVM backend */
  clangPath?: string;
  /** Default backend ("llvm" recommended for standalone native binaries) */
  defaultBackend?: "llvm" | "go";
}

interface ExecResult {
  code: number;
  stdout: string;
  stderr: string;
}

function runProcess(
  cmd: string,
  args: string[],
  opts: { cwd: string; env: NodeJS.ProcessEnv; timeoutMs?: number }
): Promise<ExecResult> {
  return new Promise((resolve, reject) => {
    const child = spawn(cmd, args, {
      cwd: opts.cwd,
      env: opts.env,
      windowsHide: true,
    });
    let stdout = "";
    let stderr = "";
    const timer =
      opts.timeoutMs && opts.timeoutMs > 0
        ? setTimeout(() => {
            child.kill();
            reject(new Error(`Command timed out after ${opts.timeoutMs}ms: ${cmd} ${args.join(" ")}`));
          }, opts.timeoutMs)
        : null;

    child.stdout.on("data", (chunk) => {
      stdout += chunk.toString("utf8");
    });
    child.stderr.on("data", (chunk) => {
      stderr += chunk.toString("utf8");
    });
    child.on("error", (err) => {
      if (timer) clearTimeout(timer);
      reject(err);
    });
    child.on("close", (code) => {
      if (timer) clearTimeout(timer);
      resolve({ code: code ?? 1, stdout, stderr });
    });
  });
}

function parseTrailingJSON<T>(raw: string): T | null {
  const trimmed = raw.trim();
  if (!trimmed) return null;
  try {
    return JSON.parse(trimmed) as T;
  } catch {
    // If any tool printed lines before the JSON object, extract the last JSON line/object.
    const idx = trimmed.lastIndexOf("\n{");
    if (idx !== -1) {
      try {
        return JSON.parse(trimmed.slice(idx + 1)) as T;
      } catch {
        return null;
      }
    }
    const firstBrace = trimmed.indexOf("{");
    if (firstBrace !== -1) {
      try {
        return JSON.parse(trimmed.slice(firstBrace)) as T;
      } catch {
        return null;
      }
    }
    return null;
  }
}

export class BazicCompilerService {
  readonly repoRoot: string;
  readonly stdDir: string;
  readonly defaultBackend: "llvm" | "go";
  private bazicBinPath: string | null = null;
  private ensureBinPromise: Promise<string> | null = null;
  private readonly explicitBin?: string;
  private readonly clangPath: string;

  constructor(opts: BazicCompilerOptions) {
    this.repoRoot = path.resolve(opts.repoRoot);
    this.stdDir = path.join(this.repoRoot, "std");
    this.explicitBin = opts.bazicBin ?? process.env.BAZIC_BIN;
    this.defaultBackend = opts.defaultBackend ?? "llvm";
    this.clangPath = this.resolveClangPath(opts.clangPath);
  }

  private resolveClangPath(explicit?: string): string {
    if (explicit && existsSync(explicit)) return explicit;
    if (process.env.BAZIC_CLANG && existsSync(process.env.BAZIC_CLANG)) {
      return process.env.BAZIC_CLANG;
    }
    if (process.platform === "win32") {
      const candidates = [
        "C:\\msys64\\ucrt64\\bin\\clang.exe",
        "C:\\msys64\\mingw64\\bin\\clang.exe",
        "C:\\Program Files\\LLVM\\bin\\clang.exe",
      ];
      for (const c of candidates) {
        if (existsSync(c)) return c;
      }
    }
    return "clang";
  }

  private buildEnv(extra?: Record<string, string>): NodeJS.ProcessEnv {
    return {
      ...process.env,
      BAZIC_HOME: this.repoRoot,
      BAZIC_CLANG: this.clangPath,
      ...extra,
    };
  }

  /**
   * Ensures a real local `bazic` CLI binary built from this repository exists.
   * Never mocks the compiler.
   */
  async ensureCompilerBinary(): Promise<string> {
    if (this.bazicBinPath && existsSync(this.bazicBinPath)) {
      return this.bazicBinPath;
    }
    if (this.explicitBin && existsSync(this.explicitBin)) {
      this.bazicBinPath = this.explicitBin;
      return this.bazicBinPath;
    }
    if (this.ensureBinPromise) return this.ensureBinPromise;

    this.ensureBinPromise = (async () => {
      const binDir = path.join(this.repoRoot, "studio", ".bin");
      await fs.mkdir(binDir, { recursive: true });
      const exeName = process.platform === "win32" ? "bazic.exe" : "bazic";
      const outBin = path.join(binDir, exeName);
      const res = await runProcess("go", ["build", "-o", outBin, "./cmd/bazic"], {
        cwd: this.repoRoot,
        env: this.buildEnv(),
        timeoutMs: 60_000,
      });
      if (res.code !== 0 || !existsSync(outBin)) {
        throw new Error(
          `Failed to build local bazic compiler from ${this.repoRoot}: ${res.stderr || res.stdout}`
        );
      }
      this.bazicBinPath = outBin;
      return outBin;
    })();

    try {
      return await this.ensureBinPromise;
    } finally {
      this.ensureBinPromise = null;
    }
  }

  /**
   * Ensures a project directory has bazic.mod.json + std dependency synced so `import "std"` resolves.
   */
  async ensureProjectWorkspace(projectDir: string, projectName = "studio_app"): Promise<void> {
    await fs.mkdir(projectDir, { recursive: true });
    const modPath = path.join(projectDir, "bazic.mod.json");
    const stdPkgDir = path.join(projectDir, ".bazic", "pkg", "std");
    if (existsSync(modPath) && existsSync(stdPkgDir)) {
      return;
    }
    const bin = await this.ensureCompilerBinary();
    const env = this.buildEnv();
    if (!existsSync(modPath)) {
      const initRes = await runProcess(bin, ["pkg", "init", projectName], {
        cwd: projectDir,
        env,
        timeoutMs: 15_000,
      });
      if (initRes.code !== 0) {
        throw new Error(`bazic pkg init failed: ${initRes.stderr || initRes.stdout}`);
      }
      const addRes = await runProcess(bin, ["pkg", "add", "std", this.stdDir], {
        cwd: projectDir,
        env,
        timeoutMs: 15_000,
      });
      if (addRes.code !== 0) {
        throw new Error(`bazic pkg add std failed: ${addRes.stderr || addRes.stdout}`);
      }
    }
    const syncRes = await runProcess(bin, ["pkg", "sync"], {
      cwd: projectDir,
      env,
      timeoutMs: 20_000,
    });
    if (syncRes.code !== 0) {
      throw new Error(`bazic pkg sync failed: ${syncRes.stderr || syncRes.stdout}`);
    }
  }

  /**
   * Runs `bazic check --json <entryFile>` against the real compiler.
   */
  async check(projectDir: string, entryFile = "main.bz"): Promise<CompilerCheckResult> {
    await this.ensureProjectWorkspace(projectDir);
    const bin = await this.ensureCompilerBinary();
    const target = path.isAbsolute(entryFile) ? entryFile : path.join(projectDir, entryFile);
    const start = Date.now();
    const res = await runProcess(bin, ["check", "--json", target], {
      cwd: projectDir,
      env: this.buildEnv(),
      timeoutMs: 30_000,
    });
    const parsed = parseTrailingJSON<CompilerCheckResult>(res.stdout);
    if (parsed) {
      return parsed;
    }
    return {
      ok: false,
      duration_ms: Date.now() - start,
      diagnostics: [
        {
          code: "E_COMPILER_EXEC",
          severity: "error",
          kind: "compiler error",
          message: (res.stderr || res.stdout || `bazic check exited with code ${res.code}`).trim(),
          file: target,
          line: 0,
          col: 0,
          end_line: 0,
          end_col: 0,
        },
      ],
    };
  }

  /**
   * Runs `bazic build --backend <backend> --json -o <outExe> <entryFile>` with
   * `BAZIC_STUDIO_INSPECT=1` so rendered VNodes carry exact `data-bz-ast` attributes.
   */
  async build(
    projectDir: string,
    entryFile = "main.bz",
    outExe?: string,
    opts?: { backend?: "llvm" | "go"; inspect?: boolean }
  ): Promise<CompilerBuildResult> {
    await this.ensureProjectWorkspace(projectDir);
    const bin = await this.ensureCompilerBinary();
    const backend = opts?.backend ?? this.defaultBackend;
    const inspect = opts?.inspect ?? true;
    const target = path.isAbsolute(entryFile) ? entryFile : path.join(projectDir, entryFile);
    const exeName = process.platform === "win32" ? `app-${Date.now()}.exe` : `app-${Date.now()}`;
    const resolvedOut = outExe ?? path.join(projectDir, ".studio-build", exeName);
    await fs.mkdir(path.dirname(resolvedOut), { recursive: true });

    const start = Date.now();
    const res = await runProcess(
      bin,
      ["build", "--backend", backend, "--json", "-o", resolvedOut, target],
      {
        cwd: projectDir,
        env: this.buildEnv(inspect ? { BAZIC_STUDIO_INSPECT: "1" } : {}),
        timeoutMs: 60_000,
      }
    );
    const parsed = parseTrailingJSON<CompilerCheckResult>(res.stdout);
    if (parsed) {
      return { ...parsed, out: parsed.out || resolvedOut, backend };
    }
    return {
      ok: false,
      duration_ms: Date.now() - start,
      out: resolvedOut,
      backend,
      diagnostics: [
        {
          code: "E_BUILD_EXEC",
          severity: "error",
          kind: "build error",
          message: (res.stderr || res.stdout || `bazic build exited with code ${res.code}`).trim(),
          file: target,
          line: 0,
          col: 0,
          end_line: 0,
          end_col: 0,
        },
      ],
    };
  }

  /**
   * Runs `bazic ast-map --json <entryFile>` to extract exact source spans for UI components & routes.
   */
  async astMap(projectDir: string, entryFile = "main.bz"): Promise<AstMapResult> {
    const bin = await this.ensureCompilerBinary();
    const target = path.isAbsolute(entryFile) ? entryFile : path.join(projectDir, entryFile);
    const res = await runProcess(bin, ["ast-map", "--json", target], {
      cwd: projectDir,
      env: this.buildEnv(),
      timeoutMs: 15_000,
    });
    const parsed = parseTrailingJSON<AstMapResult>(res.stdout);
    if (parsed) {
      return parsed;
    }
    return {
      ok: false,
      file: target,
      nodes: [],
      error: (res.stderr || res.stdout || `bazic ast-map exited with code ${res.code}`).trim(),
    };
  }
}
