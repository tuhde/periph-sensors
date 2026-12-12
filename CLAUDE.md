# CLAUDE.md

Guidance for Claude Code in this repository.

## Project

`periph-sensors`: sensor abstraction, filters and redundancy on top of the `periph` chip
drivers (https://github.com/tuhde/Periph). Package layout, names and dependency rules are in
`specs/architecture.md`; the specs in `specs/` are the reference documentation.

## Workflow

Claude Code plans and specs; OpenCode implements. See `docs/workflow.md` and `AGENTS.md`.

## Conventions

- **Language order:** Python (MicroPython first, then CircuitPython, then CPython/Linux) →
  C++ → Rust → Go/TinyGo → Node.js → JVM.
- **Minimal / Full:** Minimal covers the primary use case with zero configuration; Full
  extends Minimal and never duplicates it.
- **SI units only.** Internally temperature is K; °C is a display helper.
- **Spec first.** A behaviour change starts in `specs/`; if it touches filters, regenerate the
  vectors with `python3 scripts/generate-vectors.py`.
- **Never depend on a concrete bus implementation.** Only `adapters/` may import `periph`.
- **Embedded:** no heap allocation in hot paths (C++/Rust/Go), preallocated buffers,
  documented RAM/flash numbers per target.
- **Examples:** `minimal`, `complete`, `demo` per library and language.
- **Testing** needs no hardware: mock sources and recorded traces.
- **Blockly / Node-RED** surfaces use the accent color `#C084FC`.

## Generated files

`testvectors/filters/*.json` is generated; never edit it by hand. Check with
`python3 scripts/generate-vectors.py --check`.

## Remotes

`github`, `gitlab` (mirror) and `all` (pushes both). There is no `origin`. Keep GitLab in sync.
