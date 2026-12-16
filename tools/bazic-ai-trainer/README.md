# Bazic-Coder Local AI Training & Deployment Pipeline

Train your own **100% local, offline Bazic-Lang AI** (`bazic-coder`) that speaks natural English and writes verified pure Bazic-Lang—sized for a **16 GB Intel i7 laptop** (~2 GB `Q4_K_M` GGUF running in Ollama).

## Files in This Toolkit
- `extract_verified_dataset.py` — Scans `conformance/`, `examples/`, and `std/` in this repo, verifies every `.bz` file with the real `bazic check --json` compiler, synthesizes real compiler-diagnostic self-healing pairs, and writes `dataset/bazic_sft_train.jsonl` + `dataset/bazic_sft_eval.jsonl`.
- `generate_synthetic_verified.py` — *(Optional)* Uses a teacher API (e.g. Groq) to synthesize additional full-stack Bazic apps and filters 100% through `bazic check --json` before appending to the dataset.
- `Bazic_Coder_Colab_Train.ipynb` — **\$0 Google Colab Free T4 GPU notebook**: upload the 2 JSONL files, click **Run All**, and download `bazic-coder-3b-Q4_K_M.gguf` (~20 min).
- `train_qlora.py` — Standalone Unsloth QLoRA fine-tuning + GGUF export script (for RunPod / local NVIDIA GPUs).
- `Modelfile.bazic-coder` & `install_local_ollama.ps1` — Installs Ollama on Windows, imports your GGUF as `bazic-coder`, and automatically wires **Bazic Studio** (`http://127.0.0.1:4170`) to your 100% local model.
- `eval_bazic_model.py` — Measures exact **Pass@1** Bazic compile rate against your local model using `bazic check --json`.

---

## Quick Start (Zero Cost, 100% Local Inference)

### Step 1 — Extract Verified Dataset (Already Done!)
```powershell
python tools/bazic-ai-trainer/extract_verified_dataset.py
```

### Step 2 — Fine-Tune on Google Colab (Free T4 GPU)
1. Open `https://colab.research.google.com` → **File → Upload notebook** → select `tools/bazic-ai-trainer/Bazic_Coder_Colab_Train.ipynb`.
2. Set **Runtime → Change runtime type → T4 GPU**.
3. Run all cells; when prompted, upload `dataset/bazic_sft_train.jsonl` and `dataset/bazic_sft_eval.jsonl`.
4. Download the exported `.gguf` file into `tools/bazic-ai-trainer/`.

### Step 3 — Install Locally into Ollama & Wire Bazic Studio
```powershell
cd tools\bazic-ai-trainer
.\install_local_ollama.ps1
```
*(Even before fine-tuning, running `.\install_local_ollama.ps1` without a `.gguf` file pulls `qwen2.5-coder:3b` and wires Bazic Studio for immediate 100% offline use!)*

### Step 4 — Benchmark Your Local Model
```powershell
python tools/bazic-ai-trainer/eval_bazic_model.py --model bazic-coder
```
