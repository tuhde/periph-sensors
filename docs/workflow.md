# Workflow

1. Claude Code writes or changes the spec in `specs/` and lands it on `main` through a PR
   without CI (`[skip ci]` in every commit message and the PR title).
2. Claude Code opens an implementation issue labelled `needs-implementation`, naming the specs.
3. OpenCode implements on `impl/<topic>/OC-<model>`, cut from `main`, and opens a PR with CI
   enabled. Label handling is in `AGENTS.md`.
4. Releases: versions are independent of `periph`, starting at 0.1.0.
