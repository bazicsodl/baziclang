---
title: Bazic Coder Cloud API
emoji: 🔥
colorFrom: yellow
colorTo: red
sdk: docker
app_port: 7860
---

# Bazic-Coder — $0 Permanent Cloud API (Hugging Face Spaces)

Hosts your fine-tuned `bazic-coder` `.gguf` model on Hugging Face Spaces' **free tier** with a permanent, OpenAI-compatible `/v1/chat/completions` endpoint (with `--jinja` tool-calling enabled for Bazic Antigravity Studio!).

## Setup (3 Minutes, $0)
1. Upload your trained `bazic-coder-3b-Q4_K_M.gguf` to a free Hugging Face Model repo (e.g. `YOUR_USER/bazic-coder-3b-gguf`).
2. Create a new **Docker** Space on https://huggingface.co/new-space (Free CPU Basic tier).
3. Upload this `Dockerfile` and `README.md` to the Space.
4. In Space **Settings → Variables**, set:
   - `MODEL_URL`: `https://huggingface.co/YOUR_USER/bazic-coder-3b-gguf/resolve/main/bazic-coder-3b-Q4_K_M.gguf`
5. Once running, connect Bazic Studio:
   - **Base URL**: `https://YOUR_USER-YOUR_SPACE.hf.space/v1`
   - **Model**: `bazic-coder`
   - **API Key**: *(blank, or your HF token if private)*
