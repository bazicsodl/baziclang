FROM ghcr.io/ggml-org/llama.cpp:server

ENV MODEL_URL="https://huggingface.co/Qwen/Qwen2.5-Coder-3B-Instruct-GGUF/resolve/main/qwen2.5-coder-3b-instruct-q4_k_m.gguf"
ENV MODEL_PATH="/models/bazic-coder.gguf"
ENV PORT="7860"

RUN apt-get update && apt-get install -y --no-install-recommends curl ca-certificates && rm -rf /var/lib/apt/lists/* \
    && mkdir -p /models

EXPOSE 7860

ENTRYPOINT ["/bin/sh", "-c", "if [ ! -f \"$MODEL_PATH\" ]; then echo Downloading $MODEL_URL ... && curl -L \"$MODEL_URL\" -o \"$MODEL_PATH\"; fi && exec /app/llama-server -m \"$MODEL_PATH\" --alias bazic-coder --host 0.0.0.0 --port ${PORT} --ctx-size 8192 --jinja --threads 2"]
