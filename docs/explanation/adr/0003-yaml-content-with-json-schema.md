---
status: accepted
date: 2026-12-30
---

# Write content in YAML and validate it with JSON Schema

## Context and problem statement

The brief defines content with JSON Schema. Problems contain multi-line Markdown and code in four languages, which are hard to write and review as escaped JSON strings.

## Considered options

- JSON files
- YAML files validated by the same JSON Schemas
- One folder per problem with separate code files

## Decision outcome

Use YAML for problems, questions and design prompts, and Markdown with YAML front matter for lessons. The importer can write JSON for the community bank. `tools/content-check` validates both.

### Consequences

- Good: code and prose stay readable in diffs.
- Bad: YAML splits unquoted text at commas inside `{ }`. The schemas reject the result, and the authoring skill warns about it.
