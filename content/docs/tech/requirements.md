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

The Apertus family spans two very different hardware profiles. The currently released models — Apertus 1.5 (8B and 70B) and Apertus Mini 1.1 (0.5B, 1.5B and 4B) — are dense transformer decoders with grouped-query attention (GQA), and they run on everything from a browser tab to a multi-GPU server. 

This page gives deployment guidance based on published [References](#references), such as the model cards, to help with initial estimates for capacity planning — a starting point for choosing hardware, not a substitute for benchmarking your own workload.

[Apertus 2](#apertus-2), currently in training, is a sparse Mixture-of-Experts (MoE) model with hybrid linear attention, which changes the sizing calculus considerably. It is due to arrive by the summer of 2027, and some early guidance for planning your migration is available further down.

## The family at a glance

| Model | Total parameters | Native context | Input |
| --- | --- | --- | --- |
| Apertus 1.1 0.5B | 0.4B (tied embeddings) | 4,096 | Text |
| Apertus 1.1 1.5B | 2.0B | 4,096 | Text |
| Apertus 1.1 4B | 4.6B | 4,096 | Text |
| Apertus 1.5 8B | ~9B | 262,144 | Text, image, audio |
| Apertus 1.5 70B | ~72B | 262,144 | Text, image, audio |

---

All five share the xIELU activation and the AdEMAMix-family training recipe. The 1.1 minis are pre-training distillations of the Apertus 8B teacher, with quantized checkpoints (INT3–INT6, FP8, NVFP4A16) for constrained hardware; the GQA ratios are 16 Q / 4 KV for the 0.5B, and 32/8 and 24/8 for the 1.5B and 4B respectively. The 1.5 models continue the 1.0 base with a multimodal encoder stack — image, audio and text in, text out — and add a thinking mode; the 262,144-token context is a four-fold increase over Apertus 1.0's 65,536.

## Memory and GPU sizing

- **0.5B** — about 1 GB all-in at BF16.
- **1.5B** — about 5 GB at BF16, or roughly 1 GB at INT4. Any consumer GPU.
- **4B** — about 11 GB at BF16 (a 12–16 GB consumer GPU); the INT4/FP8 variants, at 3–6 GB, fit 8 GB cards.
- **8B** (~9B parameters) — about 22 GB at BF16, which fits a 24 GB workstation GPU for short-context work; FP8 (~11 GB) fits a single 16–24 GB GPU; INT4 (~5 GB) fits 8 GB laptop GPUs. The reference cloud deployment is a single A100 80 GB, with headroom left for a 262K-token KV cache.
- **70B** (~72B parameters) — about 173 GB at BF16; the reference deployment is 4 × A100 80 GB (tensor-parallel, one node). FP8 (~86 GB) exceeds a single 80 GB card, so plan on 2 × H100, a single H200 (141 GB) or MI300X (192 GB); INT4 (~43 GB) fits a single 48–80 GB GPU with substantial KV headroom. Community quantized builds pack the 70B into a ~48 GiB checkpoint at near-FP8 quality.

**Sweet spot.** For interactive use, the 8B at FP8 or INT4 on a single 24 GB GPU. For team and production serving, the 70B at FP8 on a single 141–192 GB card, or a 2 × 80 GB NVLink pair.

See the [deployment guides](/docs/deploy/) for optimization commands depending on your tech stack.

### How is this calculated?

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

Dense models execute all parameters on every token. The 70B therefore does roughly 8× the per-token compute and weight-read bandwidth of the 8B, with correspondingly higher time-per-output-token (TPOT). There is no sparsity discount — the key contrast with Apertus 2 below, where only ~8% of the network fires per token.

## Fine-tuning estimates

| Model | QLoRA (4-bit base + BF16 adapters) | Full-parameter (BF16 + AdamW) |
| --- | --- | --- |
| 0.5B | < 1 GB | ~7 GB |
| 1.5B | ~1.5 GB | ~32 GB |
| 4B | ~3–4 GB | ~74 GB |
| 8B | ~6–8 GB | ~145 GB |
| 70B | ~40–48 GB | ~1.2 TB |

---


QLoRA on the 8B fits a 12–16 GB GPU; the 70B fits a single 48 GB card or a pair of 24 GB cards (heavier 3-bit quantization can bring it under 32 GB, as noted in the [fine-tuning guide](/docs/tech/fine-tuning/)). Full-parameter training assumes ~16 bytes per parameter of optimizer and weight state, plus activations: the 8B wants 4 × 80 GB on one node, and the 70B wants 16–32 × 80 GB across 2–4 nodes, with ZeRO-3 sharding and activation checkpointing. 

See the [fine-tuning guide](/docs/tech/fine-tuning/) for recipes and tested configurations.

## Apertus 2

The upcoming Apertus 2 version is a sparse Mixture-of-Experts (MoE) model with hybrid linear attention, is currently in training. For the planned 600B-total / 47B-active configuration, you will need roughly 396 GB to 1,440 GB of total VRAM depending on weight precision, which maps to 4–8× H200 or 8× H100 GPUs in practice. 

| Weight precision | Raw weights | Est. total VRAM (+20% overhead) | 80 GB GPUs (H100) | 141 GB GPUs (H200) | 180–192 GB GPUs (B200) |
| --- | --- | --- | --- | --- | --- |
| INT4 / FP4 (~0.5 B/param) | ~330 GB | ~396 GB | 8× H100 (1 node, 640 GB) | 4–8× H200 (564–1,128 GB) | 4× B200 (720–768 GB) |
| FP8 / INT8 (1 B/param) | ~600 GB | ~720 GB | 16× H100 (2 nodes, 1,280 GB) | 8× H200 (1 node, 1,128 GB) | 4–8× B200 (720–1,536 GB) |
| BF16 / FP16 (2 B/param) | ~1,200 GB | ~1,440 GB | 24–32× H100 (3–4 nodes) | 16× H200 (2 nodes, 2,256 GB) | 8× B200 (1 node, 1,440–1,536 GB) |

---

These numbers are initial guidelines based on the model's architectural ratios and native INT4/FP8 quantization specs. Total VRAM is dictated by all 600B resident parameters, plus ~20% overhead for activation buffers, CUDA graphs, all-to-all routing workspace, and initial KV cache. Standard GPU nodes deploy in powers of two (4× or 8×) for clean tensor/expert-parallelism sharding.

- **Recommended sweet spot.** 8× H200 (1,128 GB VRAM) running FP8 — or INT4 for ultra-high concurrency. Keeping all 600B parameters on a single 8-GPU NVLink node avoids slow cross-node InfiniBand all-to-all expert routing.
- **Compute per token (47B active).** Only ~7.8% of the network executes per token. Forward-pass FLOPs and HBM weight-read bandwidth per token match a ~47B dense model, yielding much faster TPOT than a 600B dense model.
- **KV cache footprint (KDA / MLA).** Standard 600B models suffer massive KV caches at 128K–256K+ context. Because the architecture uses Kimi Delta Attention (KDA) and Multi-head Latent Attention (MLA), KV cache memory is reduced by ~75% or more compared to standard GQA — leaving hundreds of GB of HBM free on an 8× H200 node for high batch concurrency.
- **Parallelism and engine setup.** Deploy with vLLM or SGLang using TP=8 (or TP=4 with EP=2–8, depending on batch size) on a single NVLink node to keep expert-dispatch latency minimal.

If you are fine-tuning rather than running inference, memory scales with all 600B parameters:

- **QLoRA** (4-bit base + BF16 LoRA adapters): ~450–550 GB VRAM — fits on 8× H100 80 GB or 8× H200 141 GB.
- **Full-parameter fine-tuning** (BF16 + AdamW): ~16 bytes per parameter (~9.6 TB of total state), requiring 64–128× H100/H200 GPUs across 8–16 nodes.

## Refining these estimates

To turn these guidelines into an exact hardware and cost breakdown, start from four inputs:

- **Workload type** — real-time inference, batch inference, or fine-tuning.
- **Target context length** — and, for the 1.5 models, the mix of text, image and audio inputs.
- **Concurrent users** — the KV cache, not the weights, is usually the binding constraint at long context.
- **Preferred precision** — INT4/FP4 versus FP8, for both weights and KV cache.

## References

- [Apertus 1.5 8B model card](https://huggingface.co/swiss-ai/Apertus-v1.5-8B) and [70B model card](https://huggingface.co/swiss-ai/Apertus-v1.5-70B)
- [Apertus Mini collection](https://huggingface.co/collections/swiss-ai/apertus-mini) — base, instruct and quantized checkpoints
- [Deployment guides](/docs/deploy/) — step-by-step vLLM recipes for cloud VMs
- [Fine-tuning guide](/docs/tech/fine-tuning/) — recipes and the learning path
- [Apertus 1.5 technical report](https://arxiv.org/abs/2610.15542) and the [Apertus Mini distillation report](https://arxiv.org/abs/2605.29128)
