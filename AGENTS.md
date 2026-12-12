# AGENTS.md

Guidance for OpenCode. Read [CLAUDE.md](CLAUDE.md) and [docs/workflow.md](docs/workflow.md)
first.

## Role

OpenCode implements. It does not modify `specs/`, `testvectors/`, `scripts/generate-vectors.py`
or `CLAUDE.md`. If a spec is wrong or ambiguous, say so in the issue instead of guessing.

## Rules

- Branch `impl/<topic>/OC-<model>` from `main`, one issue per branch, PR to `main`.
- Implement to the spec; filter output must match the golden vectors (see
  `specs/filters.md` for tolerances).
- Check every driver call against the `periph` source; `specs/adapters.md` lists them.
- Inline API documentation in the platform's native format.
- Examples come in three tiers, `minimal`, `complete`, `demo`, commented as in the Periph
  repository's `AGENTS.md`.
- Do not leave untracked files behind.

## Issue labels

`needs-implementation` → `in-progress` (when you start) → `stage:minimal`, `stage:full`
(as stages land) → `done` + `needs-testing` (PR open, `in-progress` removed).
