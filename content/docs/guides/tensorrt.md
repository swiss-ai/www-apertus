---
title: "TensorRT-LLM"
description: "Instructions for users of Apertus"
icon: "rocket_launch"
date: "2026-12-06T15:11:00+01:00"
lastmod: "2026-12-06T15:11:45+01:00"
toc: true
tags: ["Users"]
categories: ["guides"]
author: "Apertus Project"
---

Documentation on deploying Apertus 1.5 on TensorRT-LLM, NVIDIA's open-source library for high-performance LLM inference.

> 🚧 **Apertus 1.5 Support** - TensorRT-LLM v1.0+ includes official support for Apertus and Apertus 1.5 text generation via the PyTorch backend, as added in [PR #19735](https://github.com/NVIDIA/TensorRT-LLM/pull/19735) merged on November 6, 2026. This guide covers deployment using the official TensorRT-LLM framework.

Initially developed by NVIDIA, TensorRT-LLM delivers high-performance, real-time inference optimization for large language models on NVIDIA GPUs. It includes a modular Python runtime, PyTorch-native model authoring, and a stable production API specifically customized for NVIDIA platforms.

For more information visit the [TensorRT-LLM website](https://developer.nvidia.com/tensorrt-llm), where you will find the official documentation.

# Quickstart

We provide you with a quick example script to set up Apertus 1.5 in your environment with TensorRT-LLM.

You may also need NVIDIA drivers and CUDA toolkit - make adjustments for Intel, Mac, or other accelerators using the appropriate [pre-built containers](https://developer.nvidia.com/tensorrt-llm#get-tensorrt-llm-containers).

The source code used to build TensorRT-LLM with Apertus support is available in the [TensorRT-LLM GitHub repository](https://github.com/NVIDIA/TensorRT-LLM). You can pull the Docker image or build from source.

You can use the following commands to run the models with TensorRT-LLM:

- 8B model:

```bash
tllm serve swiss-ai/Apertus-v1.5-8B \
--chat-template-content-format string \
--gpu-memory-utilization 0.6 \
--max-model-len 262144 \
--enable-auto-tool-choice \
--tool-call-parser apertus
```

- 70B model:

```bash
tllm serve swiss-ai/Apertus-v1.5-70B \
--tensor-parallel-size 4 \
--gpu-memory-utilization 0.8 \
--max-model-len 262144 \
--enable-auto-tool-choice \
--tool-call-parser apertus
```

Depending on your hardware, you may need to adjust `--tensor-parallel-size`, `--gpu-memory-utilization`, and `--max-model-len` (e.g. lower `--max-model-len` if you run out of memory). On some hardware configurations, CUDA Graph capture may fail with `--tensor-parallel-size > 1` due to the fused all-reduce RMS optimization. If this occurs, launch TensorRT-LLM with `--compilation-config.pass_config.fuse_allreduce_rms false`.

### How to use

This server can be queried in the same format as OpenAI API. For example, to list the models:

```bash
curl http://localhost:8000/v1/models
```

You can pass in the argument `--api-key` or environment variable `VLLM_API_KEY` to enable the server to check for API key in the header. See the TensorRT-LLM documentation for details.

## Thinking Mode

To enable thinking mode, set `--reasoning-parser` and `--default-chat-template-kwargs.enable_thinking` as shown below. The tool-call flags are intentionally omitted: tool calling is unsupported in thinking mode, so we don't recommend combining the two.

- 8B model:

```bash
tllm serve swiss-ai/Apertus-v1.5-8B \
--served-model-name swiss-ai/Apertus-v1.5-8B-thinking \
--chat-template-content-format string \
--gpu-memory-utilization 0.6 \
--max-model-len 262144 \
--reasoning-parser apertus \
--default-chat-template-kwargs.enable_thinking true
```

- 70B model:

```bash
tllm serve swiss-ai/Apertus-v1.5-70B \
  --served-model-name swiss-ai/Apertus-v1.5-70B-thinking \
  --chat-template-content-format string \
  --tensor-parallel-size 4 \
  --gpu-memory-utilization 0.8 \
  --max-model-len 262144 \
  --reasoning-parser apertus \
  --default-chat-template-kwargs.enable_thinking true
```

## Apertus 1.5 Integration

The Apertus 1.5 release has been integrated into TensorRT-LLM via [PR #19735](https://github.com/NVIDIA/TensorRT-LLM/pull/19735), which was merged on November 6, 2026. Key aspects of the integration include:

- **ApertusForCausalLM** and **Apertus1p5ForConditionalGeneration** model classes added to the PyTorch backend
- **xIELU activation** support with per-layer learned coefficients (arXiv 2411.13010)
- **Per-head QK-norm** with llama3 RoPE scaling
- **Text-only support** for Apertus 1.5 (image and audio tokenization not yet included)
- Config flattening to handle the Apertus 1.5 vocabulary layout (input_vocab_size=266752, output_vocab_size=131072)

### Compatibility by version

| TensorRT-LLM version | Apertus Support | Recommendation |
| --- | --- | --- |
| **v1.0+** (post-#19735) | Full text support via PyTorch backend | ✅ Use official TensorRT-LLM |
| **v0.x** (pre-#19735) | No Apertus support | ❌ Use modified vLLM instead |

### Important Notes

- Apertus 1.5 text input only: the input embedding has 266,752 rows (covering discrete image/audio codes), but `lm_head` has only 131,072 rows (output vocabulary). The executor bounds request token IDs by `lm_head` rows.
- `config.vocab_size` is set to the output vocabulary size, as the executor bounds token IDs by `lm_head` rows.
- Chat template with `--chat-template-content-format string` is required for proper token formatting.
- Thinking mode is supported but not recommended in combination with tool calling.
- Tool calling is supported via `--tool-call-parser apertus`.

Start TensorRT-LLM from the command line with the `apertus` parsers enabled like this:

```bash
# Built-in on v1.0+
tllm serve ... --tool-call-parser apertus --reasoning-parser apertus
```

You can enable thinking mode with this parameter:

`--default-chat-template-kwargs.enable_thinking true`

Please visit the [TensorRT-LLM GitHub repository](https://github.com/NVIDIA/TensorRT-LLM) for more details on the Apertus integration, and [contact us](/contact) if you have questions.

## Troubleshooting

- **CUDA Version**: Check if your version is compatible with TensorRT-LLM (CUDA 12+ recommended).
- **VRAM Issues**: If you encounter memory errors, reduce `MAX_MODEL_LEN` or upgrade your GPU.
- **Token ID Errors**: If you encounter "Token ID out of range" errors, verify your prompt doesn't include image/audio tokens beyond the output vocabulary (131072).
- **Something else**: Search through [TensorRT-LLM GitHub issues](https://github.com/NVIDIA/TensorRT-LLM/issues) and start a new one if you find a new bug.
- **Get Help**: For production use, evaluate your specific needs and adjust configurations according to enterprise guidelines, and potentially seek professional support of the TensorRT-LLM team.

### Docker Errors

Verify your Docker setup and ensure permissions are correct.

### Model Loading Issues

If models fail to load, ensure you're using a TensorRT-LLM version v1.0+ that includes the Apertus integration from PR #19735.
