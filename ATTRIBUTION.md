# Attribution

## KodCode

The problems in `content/problems/community` are adapted from [KodCode-V1](https://huggingface.co/datasets/KodCode/KodCode-V1), revision `97d81f0695ddd7c5c02bfe16436db9a17a4a21e5`. `docs/reference/import-report.md` describes the selection.

- **Authors:** Zhangchen Xu, Yang Liu, Yueqin Yin, Mingyuan Zhou and Radha Poovendran
- **Paper:** *KodCode: A Diverse, Challenging, and Verifiable Synthetic Dataset for Coding*, 2025, [arXiv:2503.02951](https://arxiv.org/abs/2503.02951)
- **License:** [CC BY-NC 4.0](https://creativecommons.org/licenses/by-nc/4.0/)
- **Changes:** Problems are filtered and converted to a language-neutral format. Statements are cleaned and clarified. Tests are converted, filtered and added. Some solutions are corrected. Titles, topics, difficulty, constraints, complexity and tutor notes are new. Every solution was tested again.

## Model weights

Model weights are downloaded by the user and aren't distributed with the app. `config/models.json` records the source and license of each one.

| Model | Publisher | Quantized by | License |
|---|---|---|---|
| Qwen3.5 4B and 9B, Qwen3.8 27B | Qwen team, Alibaba Cloud | Unsloth | Apache-2.0 |
| Gemma 4 12B | Google | Google | Apache-2.0 |

## Fonts and libraries

IBM Plex Sans and IBM Plex Mono, copyright IBM Corp., are bundled under the SIL Open Font License 1.1. The sandbox images contain the compilers and runtimes of Python, OpenJDK (Eclipse Temurin), GCC, Node.js and TypeScript, and the type definitions `@types/node`. They are built on the user's computer from pinned base images and aren't distributed with the app.

Licenses of code dependencies, such as `golang.org/x/sys`, are recorded in `frontend/package-lock.json` and the Go module files.
