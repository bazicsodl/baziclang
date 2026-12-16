#!/usr/bin/env python3
"""
Compiler-Verified Synthetic Bazic Dataset Generator
---------------------------------------------------
Uses any OpenAI-compatible teacher model (e.g. Groq `openai/gpt-oss-120b`) to
generate diverse full-stack Bazic-Lang apps and utilities, verifies EVERY sample
through the real local `bazic check --json` compiler (with up to 2 self-heal
retries), and appends ONLY 100% compiling examples to `dataset/bazic_sft_train.jsonl`.
"""

import argparse
import json
import os
import re
import time
import urllib.request
from pathlib import Path
from extract_verified_dataset import SYSTEM_PROMPT, bazic_check_snippet, find_bazic_bin, make_chat_sample

SYNTHETIC_TASKS = [
    "Build a Bazic web app for a barbershop booking system in bazic-orange theme with /services and /book routes.",
    "Build a Bazic web app for a personal budget tracker with an interactive form to add expenses and a summary table.",
    "Build a Bazic web app for an event RSVP page with a guest list and a /api/rsvp JSON endpoint.",
    "Build a Bazic web app for a SaaS status page showing service uptime cards and recent incidents.",
    "Build a Bazic web app for a fitness gym class schedule with class signup form.",
    "Build a Bazic CLI program that implements a generic stack or queue and prints test results.",
    "Build a Bazic CLI program that parses CSV rows into structs and calculates totals.",
    "Build a Bazic web app for a freelance invoice tracker with client name, amount, and paid status.",
    "Build a Bazic web app for a coffee roastery storefront showcasing 3 roasts and a tasting booking form.",
    "Build a Bazic web app for a bug tracker with priority badges and an interactive issue submission form.",
]


def call_teacher(base_url: str, api_key: str, model: str, messages: list) -> str:
    req = urllib.request.Request(
        f"{base_url.rstrip('/')}/chat/completions",
        data=json.dumps({"model": model, "temperature": 0.3, "messages": messages}).encode("utf-8"),
        headers={"Content-Type": "application/json", "Authorization": f"Bearer {api_key}"},
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=60) as resp:
        data = json.loads(resp.read().decode("utf-8"))
        return data["choices"][0]["message"]["content"]


def extract_code_block(text: str) -> str:
    m = re.search(r"```(?:bazic|bz)?\s*\n(.*?)```", text, re.S)
    return m.group(1).strip() if m else text.strip()


def main() -> None:
    parser = argparse.ArgumentParser(description="Synthesize compiler-verified Bazic training pairs.")
    parser.add_argument("--repo-root", default=".")
    parser.add_argument("--out-file", default="tools/bazic-ai-trainer/dataset/bazic_sft_train.jsonl")
    parser.add_argument("--base-url", default="https://api.groq.com/openai/v1")
    parser.add_argument("--model", default="openai/gpt-oss-120b")
    parser.add_argument("--api-key", default=os.environ.get("GROQ_API_KEY", ""))
    args = parser.parse_args()

    if not args.api_key:
        raise SystemExit("Set --api-key or GROQ_API_KEY to run synthetic generation.")

    repo_root = Path(args.repo_root).resolve()
    out_file = (repo_root / args.out_file) if not Path(args.out_file).is_absolute() else Path(args.out_file)
    bazic_bin = find_bazic_bin(repo_root)

    added = 0
    for idx, task in enumerate(SYNTHETIC_TASKS, 1):
        print(f"[{idx}/{len(SYNTHETIC_TASKS)}] Generating: {task}")
        msgs = [
            {
                "role": "system",
                "content": (
                    SYSTEM_PROMPT
                    + "\nReturn ONLY a single ```bazic ... ``` code block that starts with `import \"std\";`, "
                    "uses `_: WebCtx` for unused params, `web_resp_json(200, ...)` for JSON, and `Map[string, string] {}` for empty maps."
                ),
            },
            {"role": "user", "content": task},
        ]
        for attempt in range(3):
            try:
                raw = call_teacher(args.base_url, args.api_key, args.model, msgs)
                code = extract_code_block(raw)
                ok, diags = bazic_check_snippet(bazic_bin, repo_root, code + "\n")
                if ok:
                    sample = make_chat_sample(
                        task,
                        f"Here is the complete, verified Bazic-Lang implementation:\n\n```bazic\n{code}\n```",
                        "synthetic_verified",
                    )
                    with out_file.open("a", encoding="utf-8") as f:
                        f.write(json.dumps(sample, ensure_ascii=False) + "\n")
                    added += 1
                    print(f"  -> PASSED bazic check on attempt {attempt + 1}!")
                    break
                print(f"  -> attempt {attempt + 1} failed: {diags[0].get('message') if diags else 'compile error'}")
                msgs.append({"role": "assistant", "content": raw})
                msgs.append(
                    {
                        "role": "user",
                        "content": f"bazic check failed with: {json.dumps(diags)}. Fix the code and return ONLY the corrected ```bazic``` block.",
                    }
                )
            except Exception as exc:
                print(f"  -> error: {exc}")
                time.sleep(3)
        time.sleep(2)

    print(f"[done] Appended {added} compiler-verified synthetic examples to {out_file}")


if __name__ == "__main__":
    main()
