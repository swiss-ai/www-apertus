---
aliases: ["/docs/user/lmstudio/"]
title: "MLX"
description: "Deployment on Apple Metal"
icon: "rocket_launch"
date: "2026-02-11T11:11:00+01:00"
lastmod: "2026-12-17T15:11:45+01:00"
toc: true
tags: ["Users"]
categories: ["guides"]
author: "Apertus Project"
---

MLX is Apple's open-source array framework for machine learning, built by Apple's ML research team and designed specifically for Apple silicon (M-series chips). There are several command-line, desktop and server tools for working with this format. We currently cover just one option here.

For use on a Mac with Apple Silicon (MLX), pick a community remix, such as:

- [Mirko Casu](https://huggingface.co/collections/m1rkocasu/apertus-v15-8b-mlx) (v1.5 8B multimodal and [text only](https://huggingface.co/collections/m1rkocasu/apertus-v15-8b-text-mlx))
- [Andreas Martin](https://huggingface.co/andreasmartin/apertus-v1.5-8b-text-mlx-fp16) (1.5 8B)
- [mlx-community](https://huggingface.co/mlx-community) (1.0 and 1.5 70B)

For a comprehensive list of compatible apps and tools, visit [awesome-mlx](https://github.com/raullenchai/awesome-mlx#awesome-mlx-) (GitHub)

# LM Studio

Get LM Studio for free by navigating to the official website: <https://lmstudio.ai/> **(not open source)**, or use the tools available in the GitHub repositories: <https://github.com/lmstudio-ai> (MIT license) to run local AI models privately on your computer. Configuration defaults for Apertus can be found in the LM Studio hub: <https://lmstudio.ai/swiss-ai>

This guide focuses on use with Mac, however everything shown here is also possible with the Windows and Linux editions. You can even run LM Studio on small devices with an ARM processor, like the Raspberry Pi.

After the initial setup wizard, you should be presented with Mission Control, where you can search for models of your choice from the huge catalog at Hugging Face. Type 'Apertus 1.5' to see a list of the many community-built versions (see recommendations above).

![](/images/guides/lmstudio2.png)
_Click the gear on the bottom right to bring up Mission Control_

Click Download on the build and size of the model that you prefer. There is an indicator on the right side that shows if the weights are likely to fit in your available memory.

## Loading the model

If all goes well, after you select the model, LM Studio will begin to load it into the memory of your machine. This warm-up process may take one or two minutes. When the *Load model* button in the screenshot below is clicked, you may however see a "*Failed to load the model*" dialog that cautions about insufficient system resources. 

![](/images/guides/lmstudio3.png)

You can disable this guardrail (set to OFF), or try to download a smaller version of the model. The risk is that your computer may freeze if the memory is completely full.
Watching memory consumption using the Activity Monitor or a similar tool is recommended.

![](/images/guides/lmstudio4.jpeg)

Now you can start chatting, uploading files to set up a RAG - all in the privacy of your local GPU. It may not work as quickly or comprehensively as you are used to, but at all times you remain in control of your algorithm.

As mentioned above, we recommend using the system prompt and temperature settings specified in the [LM Studio hub](https://lmstudio.ai/swiss-ai).

## Troubleshooting

When one runs out of context window (uploading too many files into the RAG, having a very long prompt / system prompt, or using tools), the message appears *"The AI has nothing to say"*. Keep an eye on the status bar, where it is clear what is going on - that's the 143.5% full message in the screenshot:

![](/images/guides/lmstudio5.png)

LM Studio carefully manages memory, in particular when multiple models come into play. There are some relevant options at the bottom of the Settings panel:

![](/images/guides/lmstudio6.jpeg)

## Benchmarking

The *Local LLM Service* makes it possible to chat with Apertus from the LM Studio CLI, which gives us a handy way (`--stats` option) to test performance. 

Here you can see that it takes about half a second to first token on a Macbook M4, providing a modest but reasonable 6.46 tokens per second (for comparison, humans on average read at 5 tokens per second):

![](/images/guides/lmstudio7.png)

You can also use other command line tools, like the [llm utility](https://llm.datasette.io/) or [anything-llm](https://github.com/Mintplex-Labs/anything-llm) that communicate with LM Studio using the API.
