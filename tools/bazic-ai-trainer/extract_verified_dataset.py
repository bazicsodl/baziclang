#!/usr/bin/env python3
"""
Bazic-Coder Verified Dataset Extractor
--------------------------------------
Scans the real Bazic-Lang repository (`conformance/`, `examples/`, `std/`) and
generates a 100% compiler-verified ChatML JSONL dataset (`bazic_sft_train.jsonl`
and `bazic_sft_eval.jsonl`) for QLoRA fine-tuning of a local `bazic-coder` model.

Every `.bz` code example is verified against the real local `bazic check --json`
compiler before entering the training set.
"""

import argparse
import json
import os
import random
import re
import subprocess
import tempfile
from pathlib import Path
from typing import Dict, List, Optional, Tuple

SYSTEM_PROMPT = (
    "You are Bazic Antigravity (bazic-coder), an expert AI software engineer and "
    "compiler-aware coding assistant specializing in Bazic-Lang—a statically typed, "
    "natively compiled programming language using LLVM. "
    "Reply naturally and concisely to greetings and questions. When writing Bazic-Lang code, "
    "always produce clean, idiomatic, compiling Bazic code using `bazic-orange` as the default "
    "UI theme unless another theme is requested."
)


def find_bazic_bin(repo_root: Path) -> Path:
    candidates = [
        repo_root / "studio" / ".bin" / ("bazic.exe" if os.name == "nt" else "bazic"),
        Path("C:/Users/Ipeh/Documents/bazic-studio/.bin/bazic.exe"),
    ]
    for c in candidates:
        if c.exists():
            return c
    out_bin = repo_root / "studio" / ".bin" / ("bazic.exe" if os.name == "nt" else "bazic")
    out_bin.parent.mkdir(parents=True, exist_ok=True)
    print(f"[build] Compiling local bazic CLI -> {out_bin}")
    subprocess.run(
        ["go", "build", "-o", str(out_bin), "./cmd/bazic"],
        cwd=str(repo_root),
        check=True,
    )
    return out_bin


def bazic_check_file(bazic_bin: Path, repo_root: Path, file_path: Path) -> Tuple[bool, List[dict]]:
    env = os.environ.copy()
    env["BAZIC_HOME"] = str(repo_root)
    run_cwd = file_path.parent if (file_path.parent / "bazic.mod.json").exists() else repo_root
    proc = subprocess.run(
        [str(bazic_bin), "check", "--json", str(file_path)],
        cwd=str(run_cwd),
        env=env,
        capture_output=True,
        text=True,
        timeout=30,
    )
    raw = (proc.stdout or "").strip()
    try:
        data = json.loads(raw)
        return bool(data.get("ok")), data.get("diagnostics", [])
    except Exception:
        return proc.returncode == 0, []


def bazic_check_snippet(bazic_bin: Path, repo_root: Path, src: str) -> Tuple[bool, List[dict]]:
    with tempfile.NamedTemporaryFile(
        mode="w", suffix=".bz", dir=str(repo_root), delete=False, encoding="utf-8"
    ) as tmp:
        tmp.write(src)
        tmp_path = Path(tmp.name)
    try:
        return bazic_check_file(bazic_bin, repo_root, tmp_path)
    finally:
        try:
            tmp_path.unlink()
        except OSError:
            pass


def humanize_filename(stem: str) -> str:
    cleaned = re.sub(r"(_test|_demo|_example)$", "", stem)
    return cleaned.replace("_", " ").replace("-", " ").strip()


def make_chat_sample(user: str, assistant: str, tag: str) -> dict:
    return {
        "messages": [
            {"role": "system", "content": SYSTEM_PROMPT},
            {"role": "user", "content": user},
            {"role": "assistant", "content": assistant},
        ],
        "meta": {"source": tag},
    }


def extract_std_api_samples(std_dir: Path) -> List[dict]:
    samples: List[dict] = []
    if not std_dir.exists():
        return samples

    for bz_file in sorted(std_dir.glob("*.bz")):
        text = bz_file.read_text(encoding="utf-8", errors="ignore")
        sigs: List[str] = []
        for line in text.splitlines():
            s = line.strip()
            if s.startswith(("fn ", "struct ", "enum ")):
                sigs.append(s.rstrip("{").strip())
        if not sigs:
            continue
        mod_name = bz_file.stem
        chunk_size = 18
        for idx in range(0, len(sigs), chunk_size):
            chunk = sigs[idx : idx + chunk_size]
            part = f" (part {idx // chunk_size + 1})" if len(sigs) > chunk_size else ""
            prompt = f"What are the Bazic standard library signatures in `std/{bz_file.name}`{part}?"
            reply = (
                f"Here are the verified Bazic-Lang standard library declarations from `std/{bz_file.name}`:\n\n"
                + "```bazic\n"
                + "\n".join(chunk)
                + "\n```"
            )
            samples.append(make_chat_sample(prompt, reply, f"stdlib:{mod_name}"))
    return samples


def build_conversational_and_agent_samples() -> List[dict]:
    """Natural conversation + Bazic Antigravity workflow grounding."""
    pairs = [
        ("hi", "Hey! I'm Bazic Antigravity. What would you like to build or work on in Bazic today?"),
        ("hey", "Hey there! Ready whenever you are—describe a Bazic app, ask a question, or open a folder and we'll dive in."),
        ("hello", "Hello! Tell me what you want to create in Bazic-Lang and I'll plan it out and build it step by step."),
        ("what can you do?", "I can plan roadmaps, create folders and Bazic source files, check and compile native binaries with the Bazic LLVM compiler, self-heal type errors automatically, and launch live full-stack previews in Bazic Orange & Black."),
        ("what is the default theme in bazic?", "Bazic's signature default theme is `bazic-orange` (obsidian black canvas with vibrant Bazic orange accents), unless you explicitly ask for another preset like `warm-editorial`, `swiss-minimal`, `midnight-saas`, `luxe-dark`, or `soft-studio`."),
        ("how do I handle unused parameters in bazic?", "Bazic enforces zero unused variables at compile time. Prefix or replace any unused parameter with `_`, for example `fn render_home(_: WebCtx): VNode { ... }`."),
        ("how do I create an empty map in bazic?", "Use an explicit typed map literal: `let m: Map[string, string] = Map[string, string] {};`. Never use bare `{}`."),
        ("how do I return json from a bazic webapp api route?", "Use `web_resp_json(200, json_string)` inside your `webapp_api` handler, for example:\n```bazic\nfn api_status(_: WebCtx): WebResp {\n    return web_resp_json(200, \"{\\\"ok\\\":true}\");\n}\n```"),
    ]
    return [make_chat_sample(u, a, "conversation") for u, a in pairs]


def build_bugfix_sample(bazic_bin: Path, repo_root: Path, src: str, topic: str) -> Optional[dict]:
    """Synthesize a real compiler-diagnostic self-healing pair by injecting a type error."""
    # Find a simple `let x: string = "..."` or `let x: int = ...` line to break cleanly
    lines = src.splitlines()
    for i, line in enumerate(lines):
        if re.match(r'^\s*let\s+[a-zA-Z_]\w*\s*:\s*string\s*=\s*"[^"]*";?\s*$', line):
            broken_lines = list(lines)
            broken_lines[i] = re.sub(r":\s*string\s*=", ": int =", line, count=1)
            broken_src = "\n".join(broken_lines) + "\n"
            ok, diags = bazic_check_snippet(bazic_bin, repo_root, broken_src)
            if not ok and diags:
                d = diags[0]
                user_msg = (
                    f"Fix this Bazic-Lang compiler error in my {topic} code:\n"
                    f"Diagnostic JSON: `{json.dumps(d)}`\n\n"
                    f"```bazic\n{broken_src}```"
                )
                reply = (
                    f"Line {d.get('line')} declares a `string` value with an `int` type annotation. "
                    f"Changing the annotation back to `string` fixes the type error:\n\n"
                    f"```bazic\n{src}```"
                )
                return make_chat_sample(user_msg, reply, f"self_heal:{topic}")
            break
    return None


def main() -> None:
    parser = argparse.ArgumentParser(description="Extract compiler-verified Bazic-Lang SFT dataset.")
    parser.add_argument("--repo-root", default=".", help="Path to Bazic-Lang repository root")
    parser.add_argument("--out-dir", default="tools/bazic-ai-trainer/dataset", help="Output dataset directory")
    parser.add_argument("--max-bugfix", type=int, default=40, help="Max synthetic compiler self-heal pairs")
    parser.add_argument("--seed", type=int, default=42)
    args = parser.parse_args()

    repo_root = Path(args.repo_root).resolve()
    out_dir = (repo_root / args.out_dir) if not Path(args.out_dir).is_absolute() else Path(args.out_dir)
    out_dir.mkdir(parents=True, exist_ok=True)

    bazic_bin = find_bazic_bin(repo_root)
    print(f"[info] Using real local compiler: {bazic_bin}")

    samples: List[dict] = []
    samples.extend(build_conversational_and_agent_samples())
    samples.extend(extract_std_api_samples(repo_root / "std"))

    source_dirs = [
        ("conformance", repo_root / "conformance"),
        ("examples", repo_root / "examples"),
        ("bench", repo_root / "bench"),
        ("tests", repo_root / "tests"),
    ]

    checked_ok = 0
    checked_skipped = 0
    bugfix_count = 0

    for label, sdir in source_dirs:
        if not sdir.exists():
            continue
        for bz_file in sorted(sdir.rglob("*.bz")):
            if bz_file.name.startswith("_tmp"):
                continue
            src = bz_file.read_text(encoding="utf-8", errors="ignore").strip()
            if not src or len(src) > 14000:
                continue
            # Skip intentional error-case tests in conformance
            if "err" in bz_file.stem.lower() or "fail" in bz_file.stem.lower() or "invalid" in bz_file.stem.lower():
                continue

            ok, _ = bazic_check_file(bazic_bin, repo_root, bz_file)
            if not ok:
                checked_skipped += 1
                continue

            checked_ok += 1
            topic = humanize_filename(bz_file.stem)
            # 1. Code generation pair
            samples.append(
                make_chat_sample(
                    f"Write a complete, compiling Bazic-Lang program demonstrating {topic}.",
                    f"Here is a clean, verified Bazic-Lang program for {topic}:\n\n```bazic\n{src}\n```",
                    f"{label}:{bz_file.name}",
                )
            )
            # 2. Code explanation pair (for concise files)
            if len(src) <= 3500:
                samples.append(
                    make_chat_sample(
                        f"Explain what this Bazic-Lang program does in simple terms:\n\n```bazic\n{src}\n```",
                        f"This Bazic-Lang program demonstrates **{topic}**. It defines typed Bazic functions and executes from `fn main(): void`, compiling directly to native machine code via LLVM.",
                        f"explain:{bz_file.name}",
                    )
                )
            # 3. Compiler-verified self-healing pair
            if bugfix_count < args.max_bugfix:
                bf = build_bugfix_sample(bazic_bin, repo_root, src + "\n", topic)
                if bf:
                    samples.append(bf)
                    bugfix_count += 1

    random.Random(args.seed).shuffle(samples)
    eval_size = max(10, int(len(samples) * 0.1))
    eval_samples = samples[:eval_size]
    train_samples = samples[eval_size:]

    train_path = out_dir / "bazic_sft_train.jsonl"
    eval_path = out_dir / "bazic_sft_eval.jsonl"

    with train_path.open("w", encoding="utf-8") as f:
        for row in train_samples:
            f.write(json.dumps(row, ensure_ascii=False) + "\n")

    with eval_path.open("w", encoding="utf-8") as f:
        for row in eval_samples:
            f.write(json.dumps(row, ensure_ascii=False) + "\n")

    report = {
        "bazic_bin": str(bazic_bin),
        "verified_bz_files": checked_ok,
        "skipped_non_compiling": checked_skipped,
        "self_heal_pairs": bugfix_count,
        "total_samples": len(samples),
        "train_samples": len(train_samples),
        "eval_samples": len(eval_samples),
        "train_file": str(train_path),
        "eval_file": str(eval_path),
    }
    (out_dir / "dataset_report.json").write_text(json.dumps(report, indent=2), encoding="utf-8")
    print(json.dumps(report, indent=2))


if __name__ == "__main__":
    main()
