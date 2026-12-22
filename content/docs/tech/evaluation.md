---
title: "Evaluation"
description: "How Apertus models are evaluated, how to read the numbers, and how to compare them fairly"
date: "2026-02-11T11:11:00+01:00"
lastmod: "2026-12-22T12:00:00+01:00"
toc: true
tags: ["Technical"]
categories: [""]
author: "Apertus Project"
---

This page is a practical guide to evaluating Apertus models. It explains what a benchmark score actually measures, how our official evaluations are run and published, how independent and third-party evaluations fit in, and — at the advanced end — what must be identical before two numbers can legitimately be compared. We also respond to common questions regarding evaluation comparability.

Further references:

| Resource | What it contains |
|---|---|
| [Apertus 1.5 Technical Report](https://arxiv.org/abs/2610.15542) | Architecture, training stages, data mixtures, ablations, and the full evaluation chapter |
| [Apertus 1.0 Technical Report](https://arxiv.org/abs/2509.14233) | Original model, training pipeline, and Section 5 evaluations |
| [Apertus 1.5 release article](/articles/2026-07-apertus-1-5/) | Performance charts, Eval Card, and links to all Apertus 1.5 artifacts |
| [Every Eval Ever](https://github.com/evaleval/every_eval_ever) / [EvalEval Coalition](https://evalevalai.com) | Machine-readable schema and coalition behind our Evaluation Cards |
| [Eval Card for Apertus 1.5 8B](https://evaleval-general-eval-card.hf.space/embed/model/reported-metrics/swiss-ai/Apertus-v1.5-8B) | Interactive record of reported metrics, settings, and benchmark metadata |
| [swiss-ai/evals-post-train](https://github.com/swiss-ai/evals-post-train) | Our post-training evaluation repository and orchestration |
| [Apertus 1.5 collection](https://huggingface.co/collections/swiss-ai/apertus-v15) | Base, SFT, RLVR, DPO, and final checkpoints |
| [Benchmarks](/benchmarks) | Overview of evaluation dimensions and third-party references |
| [Technical Reports](/pages/research/) | All reports and research publications |

## Benchmark basics

A benchmark is not a property of a model. It is a protocol: a dataset of prompts, a way of turning those prompts into model input, a way of generating output, and a scoring rule. The number you see at the end depends on all four. The same weights can score differently on the same benchmark if the prompt format, generation parameters, chat template, or scorer changes.

For that reason, a score is best read as:

> the measured accuracy (or other metric) of **this model checkpoint**, accessed **this way**, with **these settings**, on **this version of the benchmark**.

Every evaluation in this guide should be read with those qualifiers in mind. When they are missing — as they often are on leaderboards — comparisons become fragile.

### Common benchmark shapes

| Shape | How it is scored | Examples |
|---|---|---|
| Multiple choice / knowledge | Exact match on the chosen answer option | MMLU, MMLU-Pro, Global MMLU |
| Math and reasoning | Exact match after answer extraction; repeated sampling sometimes reports pass@k | GSM8K, MATH, AIME |
| Code generation | Hidden unit tests pass/fail | HumanEval, SWE-bench Verified |
| Agentic / tool use | Task completion in a sandbox with tools and terminal | SWE-bench, Terminal-Bench, tau2-bench |
| Instruction following | Constraint checks, regex or programmatic verifiers | IFEval and similar suites |
| LLM-as-judge | A separate judge model scores outputs against a rubric | Open-ended writing, safety, helpfulness |
| Human preference | Blind pairwise votes aggregated into rankings | Chatbot Arena-style platforms |

Each shape has its own failure modes: multiple-choice benchmarks saturate and are sensitive to answer parsing; math benchmarks are sensitive to answer extraction; agentic benchmarks depend on the sandbox and tool harness; LLM-judge benchmarks depend on the judge model and its prompt; human preference measures what users prefer in a specific interface, not inherent capability.

### Reading a score

A few habits make benchmark numbers much more useful:

- **Check the benchmark version and split.** "SWE-bench" can mean the original set, SWE-bench Verified, or SWE-bench Pro. "MMLU" and "MMLU-Pro" are different tests. Private or held-out variants are less exposed to contamination than public ones.
- **Check the size class.** Compare 8B models with 8B models and 70B with 70B unless you are explicitly discussing scaling. Training data, tokenizer, context length, and modality support also differ across model families.
- **Look for variance and sample counts.** Many small benchmarks have confidence intervals of several points. A difference of one or two points is often noise, especially with sampled decoding. Prefer evaluations that run multiple times or report uncertainty.
- **Distrust unexplained averages.** An "overall average" depends on which benchmarks are included and how they are weighted, and can hide where a model is weak. Read the per-benchmark numbers.
- **Check for contamination and saturation.** If a benchmark's questions are in the public web, models may have seen them during pretraining. When most strong models score near the ceiling, remaining differences are mostly noise.
- **Use structured records when available.** Our Evaluation Cards (below) exist precisely to preserve the settings that make a score interpretable.

## Official Apertus evaluations

Continuous evaluations are run from our post-training [evaluation repository](https://github.com/swiss-ai/evals-post-train), which orchestrates several benchmarking suites. Four evaluation frameworks run side by side, each with its own folder, entry point, and environment:

| Framework | Used for |
|---|---|
| Our fork of [lm-evaluation-harness](https://github.com/swiss-ai/lm-evaluation-harness) | Standard benchmarks (MMLU, GSM8K, ...), task suites, LLM judges |
| [Inspect AI](https://inspect.aisi.org.uk/) | Benchmarks with their own scorer, judge, or simulated user (tau2-bench, HLE, ...) |
| [Harbor](https://github.com/harbor-framework/harbor) | Agentic coding and terminal benchmarks (SWE-bench, Terminal-Bench, ...) |
| [EvalScope](https://github.com/modelscope/evalscope) | SWE-bench Verified and Pro |

Models are either loaded inside the evaluation job — [vLLM](https://docs.vllm.ai/en/latest/) by default, with SGLang, Hugging Face, and Megatron-LM as alternative backends — or evaluated against an already-running OpenAI-compatible endpoint, such as the [CSCS serving API](https://api.swissai.svc.cscs.ch/v1). A dedicated [evaluation service](https://github.com/swiss-ai/evals-svc) orchestrates each run end to end, from requests to the model through scoring with the correct tokenizer and chat template.

Results can be visualized in our dashboard, pushed to [Weights & Biases](https://wandb.ai) for review, or exported to the [Every Eval Ever](https://github.com/evaleval/every_eval_ever) datastore and Hugging Face.

**Multimodal and expanded suites.** The multimodal evaluations (image and audio in Apertus 1.5) were run through the [MLLM-eval-suite](https://github.com/swiss-ai/MLLM-eval-suite) pipeline, which merges two major multimodal evaluation frameworks, [lmms-eval](https://github.com/swiss-ai/lmms-eval) and [VLMEvalKit](https://github.com/swiss-ai/VLMEvalKit). Apertus 1.5 also added thinking-mode evaluations and extended benchmarking for translation, multilingual capabilities, safety, and tool use. These are documented in the [Technical Report](/articles/2026-07-apertus-1-5/).

**Compute.** Evaluations and training run on the [Alps supercomputer](https://en.wikipedia.org/wiki/Alps_(supercomputer)), operational at CSCS since [September 2024](https://www.netzwoche.ch/news/2024-09-17/neue-forschungsinfrastruktur-supercomputer-alps-eingeweiht). About 50% of the capacity was used for the Apertus 1.0 release. Total capacity:

- 10,752 NVIDIA GH200 Grace-Hopper chips
- 270–435 PFLOPS
- [Ranked 6th on the TOP500 list](https://top500.org/lists/top500/2024/06/) (June 2024)

### What we publish

Our primary references are:

- **Text and multimodal results:** the [Apertus 1.5 Technical Report](https://arxiv.org/abs/2610.15542) and the [release article](/articles/2026-07-apertus-1-5/). For Apertus 1.0, see the [Evaluation section](https://huggingface.co/swiss-ai/Apertus-8B-2509#evaluation) of the model card and Section 5 of the [original Technical Report](https://arxiv.org/abs/2509.14233).
- **Machine-readable records:** Evaluation Cards built on the Every Eval Ever schema, described next.
- **Weights and recipes:** checkpoints and training data for reproducing and extending all of the above.

### Evaluation Cards and Every Eval Ever

Apertus collaborates with the [EvalEval Coalition](https://evalevalai.com) to make benchmarking transparent and reproducible. We publish Apertus 1.5 results in the [Every Eval Ever (EEE)](https://github.com/evaleval/every_eval_ever) schema, a shared format that records not only scores, but also *who ran the evaluation*, *how the model was accessed*, the *generation settings*, and *how each metric should be interpreted*. These are exactly the details that are routinely missing from leaderboards and that often explain why similar-looking scores differ.

The results are shown in **Eval Cards** — interactive records that combine the run data with benchmark and model metadata into one interpretable view. They are available through [Hugging Face Community Evals](https://huggingface.co/blog/eee-community-evals), and an embedded card appears in the [Apertus 1.5 release article](/articles/2026-07-apertus-1-5/). This is the same infrastructure the [UK AI Security Institute](https://huggingface.co/blog/evaleval-aisi) uses to publish its evaluations openly.

Because our text evaluations run on our public fork of `lm-evaluation-harness`, for which EEE provides a dedicated converter, anyone can rerun them and compare their numbers against ours under the documented settings.

Machine-readable evaluation records make it easier for regulators, deployers, and researchers to find, interpret, and compare the evidence behind a model. EvalEval has [mapped Evaluation Cards](https://evalevalai.com/infrastructure/2026/09/28/mapping-evaluation-cards-to-ai-governance-requirements/) to AI governance requirements, including Article 55 of the EU AI Act and the GPAI Code of Practice, and found that the EEE schema can represent 56 of the 60 evaluation-reporting elements these frameworks call for. This fits how Apertus is released: alongside the models we publish a [Public Summary](https://github.com/swiss-ai/apertus-legal/raw/main/apertus_1.5/Apertus_1_5_EU_Public_Summary.pdf) of Training Content and, voluntarily, a [Code of Practice](https://raw.githubusercontent.com/swiss-ai/apertus-legal/main/apertus_1.5/Apertus_1_5_EU_Code_of_Practice.pdf) document. 

Official evaluations tell you how a model performs under its developer's protocol. Independent evaluations matter because different organizations bring different domains, deployment environments, and adversarial perspectives. They can also expose weaknesses that internal suites miss. We encourage other model developers to report their results in the same way, so that scores can be compared across models and organizations. 

### Community and domain evaluations

Apertus 1.5 underwent a pre-release community evaluation in which 15 organizations (roughly 50 engineers and experts) tested the 8B and 70B weights across quantization, alignment, multimodal input, tokenizer behavior, and general deployment compatibility. This exercise surfaced practical issues before release and produced community quantizations and builds for several inference frameworks; see the [inference ecosystem announcement](/articles/2026-09-apertus-1-5-ga/).

Independent benchmark results we highlight on our [model cards](https://huggingface.co/swiss-ai/Apertus-v1.5-70B) (Evaluation results) have included:

- **[GPQA](https://huggingface.co/datasets/Idavidrein/gpqa)** ([paper](https://arxiv.org/abs/2311.12022), [results](https://huggingface.co/swiss-ai/Apertus-v1.5-8B/blob/main/.eval_results/evaleval-gpqa.yaml)) — graduate-level science questions in biology, physics, and chemistry written by PhD-level experts and designed to be "Google-proof".
- **[GSM8K](https://huggingface.co/datasets/openai/gsm8k)** ([paper](https://arxiv.org/abs/2110.14168), [results](https://huggingface.co/swiss-ai/Apertus-v1.5-8B/blob/main/.eval_results/evaleval-gsm8k.yaml)) — 8.5K grade-school math word problems requiring multi-step reasoning, scored by exact match on the final answer.
- **[IFBench](https://huggingface.co/datasets/allenai/IFBench_test)** ([paper](https://arxiv.org/abs/2507.02833), [results](https://huggingface.co/swiss-ai/Apertus-v1.5-8B/blob/main/.eval_results/evaleval-ifbench.yaml)) — precise instruction following on 300 prompts with 58 new, out-of-domain verifiable output constraints (keyword counts, formats, word positions, etc.), measured as prompt-level loose accuracy.
- **[MMLU-Pro](https://huggingface.co/datasets/TIGER-Lab/MMLU-Pro)** ([paper](https://arxiv.org/abs/2406.01574), [results](https://huggingface.co/swiss-ai/Apertus-v1.5-8B/blob/main/.eval_results/evaleval-mmlu-pro.yaml)) — a more robust, reasoning-focused successor to MMLU with ~12K questions across 14 domains and up to ten answer options.
- **[Swiss Legal Evals](https://github.com/JoelNiklaus/SwissLegalEvals)** ([results](https://github.com/JoelNiklaus/SwissLegalEvals/blob/main/blog/swiss-legal-evals-2026.md)) — Swiss legal tasks, where Apertus 1.5 is on par with leading open-weight models.
- **[LAST Translation benchmark](https://last-translation-benchmark.vilda.net/leaderboard-results)** ([paper](https://huggingface.co/papers/2609.04173)) — machine translation, where Apertus 1.5 8B matches GPT-OSS-20B and outperforms models including Claude Haiku 4.5 and Google Translate.

If you are the author of an independent benchmark, please [contact us](/contact/) so we can include it.

## Reproducibility

All recipes, ablations, and data mixtures are documented in the [Technical Reports](/pages/research/). We aim to popularize open model development by making the Apertus 1.5 training process public and accessible.

- **Checkpoints:** the [Apertus 1.5 collection](https://huggingface.co/collections/swiss-ai/apertus-v15) includes base weights, SFT, RLVR, and DPO stages, plus the final models.
- **Data:** curated training mixes and custom datasets are in the [Apertus 1.5 datasets collection](https://huggingface.co/collections/swiss-ai/apertus-v15-datasets).
- **Code:** evaluation code lives in [evals-post-train](https://github.com/swiss-ai/evals-post-train), the [lm-evaluation-harness fork](https://github.com/swiss-ai/lm-evaluation-harness), and [MLLM-eval-suite](https://github.com/swiss-ai/MLLM-eval-suite); training and data pipelines are linked from the [release article](/articles/2026-07-apertus-1-5/).

Sharing intermediate checkpoints lets researchers investigate how each training stage changes model behavior and reproduce our evaluations.

### Rerunning an official evaluation

1. Pick the benchmark and result from an Eval Card or the Technical Report.
2. Note the **model checkpoint** (for example, `swiss-ai/Apertus-v1.5-8B`) and the exact evaluation record.
3. Use the **same harness and version** where documented — for text benchmarks, our public `lm-evaluation-harness` fork; for multimodal benchmarks, `MLLM-eval-suite`.
4. Match the **tokenizer and chat template**, including any thinking-mode formatting.
5. Match the **generation settings** from the record (temperature, top-p, max tokens, stop sequences, thinking budget) and the scorer or judge configuration.
6. Run multiple times if decoding is sampled, and compare against the reported score with its variance in mind, not just its point value.
7. Report your setup alongside the number. If you publish in the EEE schema, others can rerun you in turn.

### Why similar scores may differ

Two numbers are comparable only when the conditions that produced them are comparable. In practice, a great many comparisons that look apples-to-apples are not. Below are the dimensions that matter most.

- **Prompting:** few-shot examples vs zero-shot, system prompt, answer-format instructions, and how thinking traces are stripped before scoring.
- **Chat template:** different harnesses or model releases format the same conversation differently; a mismatched template can materially shift results.
- **Decoding:** greedy vs sampled, temperature, top-p, max-token limits, stop sequences, seeds, and whether multiple samples are aggregated via majority vote or pass@k.
- **Thinking mode:** enabling reasoning changes both capability and token usage; a thinking-mode score and a non-thinking score measure different operating modes.
- **Backend:** vLLM vs SGLang vs Transformers, engine version, tensor parallelism, KV-cache settings, and hardware can change sampled outputs.
- **Precision:** BF16, FP8, and lower-bit quantizations trade quality for efficiency; a provider's quantized build is not the same evaluated object as the BF16 reference.
- **Benchmark version:** original vs Verified vs Pro splits, private subsets, and changes to graders or test cases.
- **Scoring:** exact match vs normalized match, parser behavior, judge model and judge prompt version, and how refusal or empty outputs are counted.
- **Contamination:** public benchmark items may have appeared in training corpora; private or newly constructed sets are more trustworthy.
- **Averaging:** unweighted mean over heterogeneous benchmarks, missing entries, and cherry-picked subsets.

### Reporting comparisons honestly

- Prefer **per-benchmark comparisons over a single headline score**.
- State the **differences you could not control** instead of presenting a ranking.
- Use **confidence intervals or repeated runs** when differences are small.
- Publish or link **raw settings and outputs** when possible; EEE records are designed for this.
- Treat comparisons across **different size classes or modalities** as context, not as head-to-head results.
- For your own fine-tunes or quantizations, always compare against the released checkpoint evaluated with the same harness and settings; our checkpoints and recipes are available for exactly this.

## Why API-only frontier models are not directly comparable

Frontier models are generally accessible only through a provider's API or consumer product; their weights are not released. That changes what an evaluation can mean.

When you call an API, you are evaluating a service* not a checkpoint. Even with an OpenAI-compatible endpoint — the same interface we support for evaluated endpoints like the CSCS serving API — much of the pipeline is controlled by the provider and cannot be inspected or pinned:

- **The exact weights and revision** behind a model name or alias, and when that alias silently changes.
- **System prompts, hidden tooling, retrieval, safety filters, and refusal behavior** that alter or block outputs before scoring.
- **Chat template, tokenizer, special tokens, and context limits** as applied server-side.
- **Decoding defaults and limits**: fixed or capped temperature/top-p, hidden maximum output or reasoning-token budgets, and unavailable logprobs.
- **Serving stack details**: quantization, batching, caching, hardware, and version-dependent nondeterminism.
- **Reasoning traces**: thinking content may be hidden, summarized, or billed separately, and may not be available to the scorer.
- **Access constraints**: rate limits, quotas, unavailable prompts, and cost that limits sample counts and repeated runs.

These factors are precisely the variables that the comparability checklist above requires us to match. When they are unknown or fixed by the provider, a benchmark score describes "the provider's model as served on that date under those defaults", not the intrinsic capability of a model checkpoint.

### If you must include an API-only model

API-served models are still worth measuring — they are what users actually experience. The key is to label the comparison correctly and not present it as a model-to-model ranking:

- **Pin the snapshot and date** where the provider supports it, and record the exact model identifier in every result.
- **Disclose provider defaults** you could not change (system prompt, temperature, thinking mode, max tokens) and note that they are unknown where applicable.
- **Use the same prompts and scorer** for all models, and report per-model failures, refusals, and rate-limit exclusions.
- **Run repeated trials** to estimate variance, and keep sample sizes and costs visible.
- **Prefer benchmarks designed for black-box comparison** — for example, blind human-preference arenas where all models are accessed through the same interface — or ask vendors for EvalEval-style structured records.
- **Describe results as "API-as-served on [date]"**, not as the model's capability, and do not mix them into an open-weight leaderboard without a clear footnote.

Apertus is released under Apache 2.0 with public weights, checkpoints, data documentation, and evaluation code precisely so that evaluations can be pinned, inspected, rerun, and compared on equal terms. Where a frontier model is available only behind an API, the honest conclusion is usually that its score and ours are not directly comparable — not that one is ahead.

## Sources and further reading

- [Apertus 1.5 release article](/articles/2026-07-apertus-1-5/)
- [Apertus 1.5 Technical Report](https://arxiv.org/abs/2610.15542)
- [Apertus 1.0 Technical Report](https://arxiv.org/abs/2509.14233)
- [EvalEval Coalition](https://evalevalai.com)
- [Every Eval Ever](https://github.com/evaleval/every_eval_ever)
- [Hugging Face Community Evals](https://huggingface.co/blog/eee-community-evals)
- [UK AI Security Institute evaluations](https://huggingface.co/blog/evaleval-aisi)
- [GPAI Training Transparency](/articles/2026-02-gpai/)
- [Inference Ecosystem announcement](/articles/2026-09-apertus-1-5-ga/)
- [Swiss Legal Evals](https://github.com/JoelNiklaus/SwissLegalEvals)
- [LAST Translation Benchmark](https://last-translation-benchmark.vilda.net/leaderboard-results)
- [Flower Lizzy benchmark](https://flower.ai/blog/2026-04-15-releasing-lizzy7b-model/)
- [Llama-GENBA-10B paper](https://arxiv.org/abs/2509.05668)
- [Apertus Tech Session](https://drive.google.com/file/d/1NYiK648rdX0ypRSfcIcSdnL36suGh9ce/preview) (swiss-ai-weeks.ch)
- [Can the Swiss LLM Compete?](https://www.effektiv.ch/en/blog/swiss-llm) (effektiv.ch)
- [AlgorithmWatch statement](https://algorithmwatch.ch/de/apartus-eth-epfl/) & [position paper](https://algorithmwatch.ch/en/ai-regulation/)
- [Alps Supercomputer ranking](https://top500.org/lists/top500/2024/06/) (TOP500.org)

### Glossary

| Term | Meaning |
|---|---|
| **Checkpoint** | A specific set of model weights at a specific training stage (base, SFT, RLVR, DPO, final) |
| **Harness** | Software that feeds benchmark prompts to a model and scores the outputs (e.g. lm-evaluation-harness) |
| **Chat template / tokenizer** | The exact rules that convert a conversation into token IDs and decode outputs back |
| **Few-shot** | Including example question–answer pairs in the prompt; changes scores substantially on many benchmarks |
| **Decoding settings** | Sampling temperature, top-p, maximum tokens, stop sequences, seed, and thinking budget |
| **Thinking mode** | An optional mode in which the model emits reasoning traces before its final answer |
| **Scorer / judge** | The rule or model that decides whether an output is correct |
| **Contamination** | Benchmark data present in a model's training data, inflating scores |
| **Quantization** | Lower-precision weights (e.g. FP8, 4-bit) that change speed, memory, and sometimes quality |
| **Eval Card / EEE** | A structured, machine-readable record of an evaluation run in the Every Eval Ever schema |
