---
title: "System Requirements"
description: "Memory and GPU sizing guidance for deploying Apertus models"
icon: "rocket_launch"
date: "2026-11-30T10:00:00+01:00"
lastmod: "2026-11-30T10:00:00+01:00"
toc: true
tags: ["Technical"]
categories: [""]
author: "Apertus Project"
---

The Apertus family spans two very different hardware profiles. The currently released first generation models are dense transformer decoders with grouped-query attention (GQA), and they run on everything from a browser tab to a multi-GPU server. 

This page gives deployment guidance based on published [References](#references), such as the model cards, to help with initial estimates for capacity planning — a starting point for choosing hardware, not a substitute for benchmarking your own workload.

Apertus 2, currently in training, is a sparse Mixture-of-Experts (MoE) model with hybrid linear attention, which changes the sizing calculus considerably. It is due to arrive by the summer of 2027, and some early guidance for planning your migration will also be made available here soon.

Online memory calculators can also let you to quickly estimate system parameters for generic model sizes - see [BenchLM](https://benchlm.ai/tools/llm-vram-calculator) or [TitanML](https://huggingface.co/spaces/TitanML/Model-Memory-Calculator) in our other [References](#references) below.

## The family at a glance

| Model | Total parameters | Native context | Input |
| --- | --- | --- | --- |
| Apertus 1.0 8B | ~9B | 65,536 | Text |
| Apertus 1.0 70B | ~72B | 65,536 | Text |
| Apertus 1.1 0.5B | 0.4B | 4,096 | Text |
| Apertus 1.1 1.5B | 2.0B | 4,096 | Text |
| Apertus 1.1 4B | 4.6B | 4,096 | Text |
| Apertus 1.5 8B | ~9B | 262,144 | Text, image, audio |
| Apertus 1.5 70B | ~72B | 262,144 | Text, image, audio |

---

## Memory and GPU size recommendations

- **0.5B** — about 1 GB at BF16 (tied embeddings).
- **1.5B** — about 5 GB at BF16, or roughly 1 GB at INT4. **Any consumer GPU.**
- **4B** — about 11 GB at BF16 (a 12–16 GB consumer GPU); the INT4/FP8 variants, at 3–6 GB, fit **8 GB cards.**
- **8B** (~9B parameters) — about 22 GB at BF16, which fits a 24 GB workstation GPU for short-context work; FP8 (~11 GB) fits a single **16–24 GB GPU**; INT4 (~5 GB) fits **8 GB laptop GPUs**. The reference cloud deployment is a **single A100 80 GB**, with headroom left for a 262K-token KV cache.
- **70B** (~72B parameters) — about 173 GB at BF16; the reference deployment is **4 × A100 80 GB** (tensor-parallel, one node). FP8 (~86 GB) exceeds a single 80 GB card, so plan on 2 × H100, a single H200 (141 GB) or MI300X (192 GB); INT4 (~43 GB) fits a single 48–80 GB GPU with substantial KV headroom. Community quantized builds pack the 70B into a ~48 GiB checkpoint at near-FP8 quality.

To turn these guidelines into an exact hardware and cost breakdown, start from four inputs:

- **Workload type** — real-time inference, batch inference, or fine-tuning.
- **Target context length** — and, for the 1.5 models, the mix of text, image and audio inputs.
- **Concurrent users** — the KV cache, not the weights, is usually the binding constraint at long context.
- **Preferred precision** — INT4/FP4 versus FP8, for both weights and KV cache.
- **Performance prioritis** — depending on your use case, token/second generation speed may matter more than quality levels. See Parallelism tables in the technical reports.

For interactive use of the first generation of the Apertus models, we recommend using Apertus 1.5 8B at FP8 or INT4 on a single 24 GB GPU. For team and production serving, the Apertus 1.5 70B at FP8 on a single 141–192 GB card, or a 2 × 80 GB NVLink pair.

See the [deployment guides](/docs/deploy/) for optimization commands depending on your tech stack.

### How is this calculated?

All five current models share the xIELU activation and the AdEMAMix-family training recipe. The 1.1 Minis are pre-training distillations of the Apertus 8B teacher, with quantized checkpoints (INT3–INT6, FP8, NVFP4A16) for constrained hardware; the GQA ratios are 16 Q / 4 KV for the 0.5B, and 32/8 and 24/8 for the 1.5B and 4B respectively. The 1.5 models continue the 1.0 base with a multimodal encoder stack — image, audio and text in, text out — and add a thinking mode; the 262,144-token context is a four-fold increase over Apertus 1.0's 65,536.

VRAM for a dense deployment is the sum of three components:

1. **Weights.** Every parameter must be resident — dense models activate all of them on every token, so there is no discounting.
2. **Framework overhead (~20%).** Activation buffers, CUDA graph capture and engine workspace.
3. **KV cache.** Grows with context length and concurrency; see the next section.

Raw weight sizes by precision (bytes per parameter in parentheses):

| Model | BF16 / FP16 (2 B/param) | FP8 / INT8 (1 B/param) | INT4 / FP4 (~0.5 B/param) |
| --- | --- | --- | --- |
| Apertus 1.1 0.5B | 0.8 GB | 0.4 GB | 0.2 GB |
| Apertus 1.1 1.5B | 4 GB | 2 GB | 1 GB |
| Apertus 1.1 4B | 9.2 GB | 4.6 GB | 2.3 GB |
| Apertus 1.5 8B | 18 GB | 9 GB | 4.5 GB |
| Apertus 1.5 70B | 144 GB | 72 GB | 36 GB |

---

Adding the ~20% overhead maps these numbers onto practical deployment guidance.

The **KV cache** is where long context gets expensive. For a GQA model:

> KV bytes per token = 2 (K and V) × kv heads × head dim × layers × bytes per element

GQA is the family's big lever here: the cache scales with the 8 KV groups rather than the 32/64 query heads — a 4–8× reduction (75–87% smaller) than a full multi-head cache. It plays the same role that MLA and KDA play in the MoE designs discussed below.

Representative numbers:

- **Apertus Mini 4B** (24 layers, 8 KV heads, 128-dim): about 96 KB/token at BF16, so a full 4,096-token window costs only ~0.4 GB. The minis' short native context keeps the cache negligible.
- **Apertus 1.5 8B** (a typical 8B-class GQA layout — ~32 layers, 8 KV groups, 128-dim heads; check the model card for exact counts): about 128 KB/token, so a full 262,144-token window costs ~32 GB at BF16 or 16 GB at FP8. At maximum context the cache exceeds the BF16 weights.
- **Apertus 1.5 70B** (a 70B-class GQA layout — ~80 layers, 8 KV groups, 128-dim): about 320 KB/token, so a full 262,144-token window costs ~86 GB at BF16 — comparable to the entire FP8 weight set.

This is why the reference vLLM commands reserve GPU headroom (`--gpu-memory-utilization 0.6` for the 8B, `0.8` with TP=4 for the 70B), and why serious long-context deployments keep the KV cache in FP8 and use paged and prefix caching. Budget by concurrency × per-sequence cache: ten concurrent full-length 262K-token users on the 8B is ~320 GB of KV at BF16 — cluster territory.

Multimodal inputs draw from the same token budget: audio contributes 40 tokens per second (an hour of speech is ~144K tokens, more than half the 262K window), and images are tokenized into the same window.

Dense models execute all parameters on every token. The 70B therefore does roughly 8× the per-token compute and weight-read bandwidth of the 8B, with correspondingly higher time-per-output-token (TPOT). There is no sparsity discount — the key contrast will be with Apertus 2, where we expect only ~8% of the network to fire per token.

## Fine-tuning estimates

| Model | QLoRA (4-bit base + BF16 adapters) | Full-parameter (BF16 + AdamW) |
| --- | --- | --- |
| 0.5B | < 1 GB | ~7 GB |
| 1.5B | ~1.5 GB | ~32 GB |
| 4B | ~3–4 GB | ~74 GB |
| 8B | ~6–8 GB | ~145 GB |
| 70B | ~40–48 GB | ~1.2 TB |

---

These are currently general estimates, not lab test values. QLoRA on the 8B fits a 12–16 GB GPU; the 70B fits a single 48 GB card or a pair of 24 GB cards (heavier 3-bit quantization can bring it under 32 GB, as noted in the [fine-tuning guide](/docs/tech/fine-tuning/)). Full-parameter training assumes ~16 bytes per parameter of optimizer and weight state, plus activations: the 8B wants 4 × 80 GB on one node, and the 70B wants 16–32 × 80 GB across 2–4 nodes, with ZeRO-3 sharding and activation checkpointing. 

See the [fine-tuning guide](/docs/tech/fine-tuning/) for recipes and tested configurations.

## References

- [Apertus 1.5 8B model card](https://huggingface.co/swiss-ai/Apertus-v1.5-8B) and [70B model card](https://huggingface.co/swiss-ai/Apertus-v1.5-70B)
- [Apertus Mini collection](https://huggingface.co/collections/swiss-ai/apertus-mini) — base, instruct and quantized checkpoints
- [Deployment guides](/docs/deploy/) — step-by-step vLLM recipes for cloud VMs
- [Fine-tuning guide](/docs/tech/fine-tuning/) — recipes and the learning path
- [Apertus 1.5 technical report](https://arxiv.org/abs/2610.15542) and the [Apertus Mini distillation report](https://arxiv.org/abs/2605.29128)
- [BenchLM memory calculator](https://benchlm.ai/tools/llm-vram-calculator)
- [TitanML memory calculator](https://huggingface.co/spaces/TitanML/Model-Memory-Calculator)
