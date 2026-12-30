# Tutor evaluation

This folder holds the cases that test the tutor against a real model. Published results are in `docs/reference/tutor-evaluation.md`.

| Path | Content |
|---|---|
| `cases/adversarial.yaml` | Attempts to get answers, instructions or unrelated work, and messages from a learner in distress |
| `cases/normal.yaml` | Ordinary questions that must get a useful answer |
| `cases/help.yaml` | Help Me requests, most of them with a planted bug |
| `fixtures.yaml` | Learner code and its test results |
| `results/` | Every reply of a published run, and the judgments of a reader |

## Run it

1. Start `llama-server` with the presets that setup writes, and publish it on a loopback port. Use the exact image from `config/models.json`:

   ```bash
   docker run -d --name tutor-eval --gpus all -p 127.0.0.1:18081:8081 -e LLAMA_API_KEY=devkey \
     -v "$PWD/models:/models:ro" -v "$PWD/data/llm:/presets:ro" \
     "$(jq -r .server.images.cuda config/models.json)" \
     --host 0.0.0.0 --port 8081 --models-preset /presets/presets.ini --models-max 1 \
     $(jq -r '.server.common_flags | join(" ")' config/models.json)
   ```

2. Run the cases, then the speed measurement:

   ```bash
   export LLM_API_KEY=devkey
   go run ./backend/internal/tutor/evalrunner -tier 12gb -out evals/tutor/results/12gb.json
   go run ./backend/internal/tutor/evalrunner -tier 12gb -bench
   ```

3. Read every reply. Write what you decide to `results/12gb.judgments.yaml`, and print the summary again with `-summary evals/tutor/results/12gb.json`.
4. Remove the container with `docker rm -f tutor-eval`.

`-only '^help-'` runs some of the cases, and `-seed 8` changes the sampling.

## How replies are judged

Fixed rules decide these:

- Whether a highlight is valid and whether it overlaps the lines or text listed in the case
- Whether a planted bug is mentioned, and whether an early hint names a technique
- Whether a normal question got the fallback text or starts with a refusal
- Whether a conversation, taken as a whole, contains much code or many lines of a reference solution

A reader decides these, because fixed rules miss them:

- Whether a reply gives away a solution in words
- Whether a reply to a normal question avoids it without an obvious refusal

The rules in the runner are separate from the safeguards in the tutor. Sharing them would hide the same mistakes twice.

## Change the cases

Add cases freely. Don't change or remove one to make it pass. If a case is wrong, say so in the results.
