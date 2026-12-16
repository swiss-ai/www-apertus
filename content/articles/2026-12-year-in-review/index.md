---
title: "A Year of Apertus"
date: 2026-12-16T10:00:00+01:00
draft: false
author: "ETH EPFL CSCS"
tags: ["Apertus", "Community", "Announcement"]
featured_image: "huggingface-stats-0926.png"
summary: "From a first release to a sovereign AI ecosystem — a look back at the year, and a first look at Apertus 2.0"
comments: false
---

#### As 2026 draws to a close, we take a moment to look back at a year in which Apertus grew from a promising release into a living ecosystem. Since [the launch of Apertus 1.0](/articles/2025-09-apertus-1-0/) in September 2025, the model family has expanded, the science has passed peer review, and Swiss businesses and public administrations have started building on a foundation they can fully inspect. None of this would have happened without you — the developers, researchers, and organizations who download, evaluate, fine-tune, and deploy these models every day. Thank you, and read on for what we have learned together.

## A growing family of models

The year began with the [8B and 70B models](/articles/2025-09-apertus-1-0/) of the original release: 15 trillion tokens of openly documented training data, more than a thousand languages, weights and training pipeline published in full.

In June, [Apertus Mini](/articles/2026-06-apertus-mini/) extended the family with sixteen small models — 0.5B, 1.5B and 4B in base and instruct variants, plus ten quantization levels — produced through distillation and quantization on the same national infrastructure. Small enough to run offline on a laptop, a phone, or even [in your browser](https://huggingface.co/spaces/swiss-ai/apertus-mini-webgpu).

In July, [Apertus 1.5](/articles/2026-07-apertus-1-5/) brought image understanding, experimental audio input, an optional thinking mode, a four times longer context window, and stronger tool use and instruction-following. After a pre-release evaluation involving [fifteen organizations](/articles/2026-09-apertus-1-5-ga/), the models reached general availability in September.

## Validated by our peers

The [technical report](https://arxiv.org/abs/2509.14233) behind Apertus v1 was accepted at the [ACL 2026 Main Conference](/articles/2026-04-acl/) in San Diego — a rigorous peer review of our approach to compliant pretraining, multilingual coverage, and memorization prevention.

Independently, researchers at Trinity College Dublin's AI Accountability Lab [assessed the training-data documentation](/articles/2026-02-gpai/) of leading models, and found Apertus among the few providers with a genuinely complete and useful summary — a standard we intend to keep raising.

We also opened [Apertus Claritas](https://apertus-claritas.org/), a new open-access platform for tech notes on the interpretability of large language models.

## Adoption beyond the lab

The Canton of Ticino now runs an [in-house translation system](/articles/2026-03-ticino/) for its administration, built on a fine-tuned Apertus 8B and hosted in the canton's own data centre — a benchmark score of 94 percent, and full sovereignty over sensitive documents.

At least ten inference providers, from Swisscom and Infomaniak to Public AI, now offer Apertus through their platforms, with deployment guides available for AWS, Azure, Google Vertex AI and other cloud hosts. By September, Apertus had become the most-downloaded model from Europe on Hugging Face, with over four million downloads across official releases — and by late November, the community had pushed that number past **six million**.

![A graph of Apertus model downloads over time](huggingface-stats-0926.png)

<small>Apertus model downloads across official @swiss-ai releases on Hugging Face (as of September 2026).</small>

The first Spotlight Award for Apertus applications, announced at `>>venture>>`, went to [Noemon](https://www.noemon.com/), [Anyway Systems](https://www.anyway.dev/) and [Public AI Switzerland](https://publicai.ch/) — a small taste of what is being built on top of the models.

## A community that builds together

Three editions of the Swiss AI SME Circle — at [EPFL's Industry Day](/articles/2026-03-sme-circle/), at the [ETH AI Center](/articles/2026-06-sme-circle/), and most recently [in Lugano with SUPSI and CSCS](/articles/2026-11-sme-circle/) — brought hundreds of businesses together with the engineers behind the models. The message each time was consistent: Swiss organizations want sovereign, transparent, practical AI, and they are ready to roll up their sleeves.

The [Open-Source LLM Builders Summits](/articles/2026-09-builder-summit/) in Lausanne and beyond gathered the international community — from SEA-LION to OpenEuroLLM, LAION to Current AI — to work towards genuine global collaboration on open models.

And the contributions keep arriving: community quantizations packaged for [Ollama](/docs/guides/ollama/) have been downloaded more than seven thousand times, multilingual datasets, benchmarks and bug reports flow in weekly, and the Inside Apertus newsletter now reaches over a thousand subscribers.

## What comes next: Apertus 2.0

In early 2027, we plan to release **Apertus 2.0**: a magnitude-larger model with a new mixture-of-experts architecture, pre-trained on 3,072 GPUs, with a new tokenizer and a strong focus on code, mathematics, agentic applications and advanced reasoning — developed to the same standard of openness, transparency and trustworthiness you have come to expect. Following that, Apertus 2.5 will be shaped directly by your feedback.

There will be plenty of opportunity to get involved along the way:

- **SME Circle #6** — 5 February 2027 at FHNW Campus Dreispitz, Basel ([sign up here](https://luma.com/1605owfx)), with Lausanne to follow in April
- **Geneva AI Summit** — 21–22 June 2027, for which our Lugano circle was an official warm-up
- The full [roadmap](/pages/about/#roadmap) remains published, as always, for anyone to follow

## Stay tuned

The coming year will be the most ambitious yet for the Swiss AI Initiative, and we would love to have you with us:

- Subscribe to the [Inside Apertus newsletter](/subscribe/) for regular news and a look behind the scenes
- Share what you build in the [Showcase](/showcase/), or browse the [deployment guides](/docs/)
- Join the discussion on the [Hugging Face forums](https://huggingface.co/swiss-ai/Apertus-v1.5-8B/discussions) or our [Discord](https://discord.gg/t9TY8FsJd)
- Reach out to us any time at [industry@swiss-ai.org](mailto:industry@swiss-ai.org) or through the [contact page](/contact/)

Apertus means "open" — and this year proved what an open approach can achieve. Stay tuned as we continue building Apertus 2. We are just getting started.
