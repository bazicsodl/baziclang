#!/usr/bin/env python3
"""
Bazic-Coder QLoRA Fine-Tuning & GGUF Export Script
--------------------------------------------------
Fine-tunes `Qwen/Qwen2.5-Coder-3B-Instruct` (recommended for 16GB CPU laptops)
or `Qwen/Qwen2.5-Coder-7B-Instruct` on the compiler-verified Bazic-Lang dataset
using Unsloth 4-bit QLoRA, then exports a quantized `Q4_K_M` GGUF ready for Ollama.

Requirements (on a CUDA GPU machine / Google Colab T4 / RunPod):
    pip install unsloth trl datasets accelerate bitsandbytes
"""

import argparse
from pathlib import Path


def main() -> None:
    parser = argparse.ArgumentParser(description="Fine-tune bazic-coder with Unsloth QLoRA and export GGUF.")
    parser.add_argument("--base-model", default="unsloth/Qwen2.5-Coder-3B-Instruct-bnb-4bit")
    parser.add_argument("--train-file", default="dataset/bazic_sft_train.jsonl")
    parser.add_argument("--eval-file", default="dataset/bazic_sft_eval.jsonl")
    parser.add_argument("--out-dir", default="checkpoints/bazic-coder-3b")
    parser.add_argument("--epochs", type=int, default=4)
    parser.add_argument("--batch-size", type=int, default=2)
    parser.add_argument("--grad-accum", type=int, default=4)
    parser.add_argument("--lr", type=float, default=2e-4)
    parser.add_argument("--max-seq-len", type=int, default=4096)
    parser.add_argument("--quant", default="q4_k_m", help="GGUF quantization method (q4_k_m, q5_k_m, q8_0)")
    args = parser.parse_args()

    from datasets import load_dataset
    from trl import SFTConfig, SFTTrainer
    from unsloth import FastLanguageModel

    print(f"[load] Loading base model: {args.base_model}")
    model, tokenizer = FastLanguageModel.from_pretrained(
        model_name=args.base_model,
        max_seq_length=args.max_seq_len,
        dtype=None,
        load_in_4bit=True,
    )

    model = FastLanguageModel.get_peft_model(
        model,
        r=32,
        target_modules=["q_proj", "k_proj", "v_proj", "o_proj", "gate_proj", "up_proj", "down_proj"],
        lora_alpha=32,
        lora_dropout=0.0,
        bias="none",
        use_gradient_checkpointing="unsloth",
        random_state=42,
    )

    ds = load_dataset(
        "json",
        data_files={"train": args.train_file, "eval": args.eval_file},
    )

    def format_chat(example: dict) -> dict:
        text = tokenizer.apply_chat_template(
            example["messages"],
            tokenize=False,
            add_generation_prompt=False,
        )
        return {"text": text}

    train_ds = ds["train"].map(format_chat, remove_columns=ds["train"].column_names)
    eval_ds = ds["eval"].map(format_chat, remove_columns=ds["eval"].column_names)

    out_dir = Path(args.out_dir)
    out_dir.mkdir(parents=True, exist_ok=True)

    trainer = SFTTrainer(
        model=model,
        tokenizer=tokenizer,
        train_dataset=train_ds,
        eval_dataset=eval_ds,
        args=SFTConfig(
            output_dir=str(out_dir),
            dataset_text_field="text",
            max_seq_length=args.max_seq_len,
            per_device_train_batch_size=args.batch_size,
            gradient_accumulation_steps=args.grad_accum,
            num_train_epochs=args.epochs,
            learning_rate=args.lr,
            lr_scheduler_type="cosine",
            warmup_ratio=0.06,
            logging_steps=10,
            eval_strategy="epoch",
            save_strategy="epoch",
            bf16=False,
            fp16=True,
            optim="adamw_8bit",
            seed=42,
        ),
    )

    print("[train] Starting QLoRA fine-tuning...")
    trainer.train()

    gguf_dir = out_dir / "gguf"
    print(f"[export] Exporting {args.quant.upper()} GGUF -> {gguf_dir}")
    model.save_pretrained_gguf(str(gguf_dir), tokenizer, quantization_method=args.quant)
    print(f"[done] GGUF ready in {gguf_dir}! Copy it to your PC and run install_local_ollama.ps1.")


if __name__ == "__main__":
    main()
