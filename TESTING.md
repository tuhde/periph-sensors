# Testing

All tests run on a host without hardware.

| What | Command |
|---|---|
| Golden vectors are current | `python3 scripts/generate-vectors.py --check` |
| Python, CPython | `python3 python/tests/run.py` |
| Python, MicroPython unix port | `micropython python/tests/run.py` |

Each language adds its runner here with its implementation. Every runner must load all files
in `testvectors/filters/` and fail on a filter it does not implement, unless the file is listed
as skipped for that stage. Hardware-in-loop tests are optional add-ons.
