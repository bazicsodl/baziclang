#!/usr/bin/env python3
"""
Bazic-Coder Pass@1 Compiler Benchmark
-------------------------------------
Evaluates any local Ollama or OpenAI-compatible model on real Bazic-Lang tasks
and measures exact Pass@1 compilation rate using your real `bazic check --json`.
"""

import argparse
import json
import re
import urllib.request
from pathlib import Path
from extract_verified_dataset import SYSTEM_PROMPT, bazic_check_snippet, find_bazic_bin

BENCHMARK_PROMPTS = [
    "Write a Bazic program that prints the first 10 Fibonacci numbers.",
    "Write a Bazic program defining a `struct User { name: string, age: int }` and printing a greeting.",
    "Write a Bazic program that builds an array of 5 strings using `push`, loops with `while`, and prints each item.",
    "Write a Bazic web app with `webapp_new`, `bazic-orange` theme, a `/` page with `bz_hero`, and `webapp_listen` on `BAZIC_PORT`.",
    "Write a Bazic web app with a `/api/status` GET endpoint returning `web_resp_json(200, \"{\\\"ok\\\":true}\")`.",
]


def query_model(base_url: str, model: str, prompt: str, api_key: str = "") -> str:
    headers = {"Content-Type": "application/json"}
    if api_key:
        headers["Authorization"] = f"Bearer {api_key}"
    payload = {
        "model": model,
        "temperature": 0.1,
        "messages": [
            {"role": "system", "content": SYSTEM_PROMPT + "\nReturn ONLY a ```bazic``` code block."},
            {"role": "user", "content": prompt},
        ],
    }
    req = urllib.request.Request(
        f"{base_url.rstrip('/')}/chat/completions",
        data=json.dumps(payload).encode("utf-8"),
        headers=headers,
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=90) as resp:
        data = json.loads(resp.read().decode("utf-8"))
        return data["choices"][0]["message"]["content"]


def main() -> None:
    parser = argparse.ArgumentParser(description="Benchmark a model's Bazic Pass@1 compile rate.")
    parser.add_argument("--repo-root", default=".")
    parser.add_argument("--base-url", default="http://127.0.0.1:11434/v1")
    parser.add_argument("--model", default="bazic-coder")
    parser.add_argument("--api-key", default="")
    args = parser.parse_args()

    repo_root = Path(args.repo_root).resolve()
    bazic_bin = find_bazic_bin(repo_root)

    passed = 0
    for i, p in enumerate(BENCHMARK_PROMPTS, 1):
        raw = query_model(args.base_url, args.model, p, args.api_key)
        m = re.search(r"```(?:bazic|bz)?\s*\n(.*?)```", raw, re.S)
        code = m.group(1).strip() if m else raw.strip()
        ok, diags = bazic_check_snippet(bazic_bin, repo_root, code + "\n")
        status = "PASS" if ok else f"FAIL ({diags[0].get('message') if diags else 'error'})"
        if ok:
            passed += 1
        print(f"[{i}/{len(BENCHMARK_PROMPTS)}] {status} :: {p}")

    rate = (passed / len(BENCHMARK_PROMPTS)) * 100.0
    print(f"\nModel: {args.model} | Pass@1: {passed}/{len(BENCHMARK_PROMPTS)} ({rate:.1f}%)")


if __name__ == "__main__":
    main()
