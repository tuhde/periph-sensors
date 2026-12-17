# Testing

All tests run on a host without hardware.

| What | Command |
|---|---|
| Golden vectors are current | `python3 scripts/generate-vectors.py --check` |
| Python, CPython | `python3 python/tests/run.py` |
| Python, MicroPython unix port | `micropython python/tests/run.py` |
| C++, core and golden vectors (float64 and float32) | `cpp/tests/run.sh` |
| C++, additionally the adapters against the `periph` drivers | `PERIPH_DIR=/path/to/Periph cpp/tests/run.sh` |

The C++ adapter tests compile every source against the real drivers and run it on a fake bus
without a chip. They take about a minute, mostly driver timeouts.

Each language adds its runner here with its implementation. Every runner must load all files
in `testvectors/filters/` and fail on a filter it does not implement, unless the file is listed
as skipped for that stage. Hardware-in-loop tests are optional add-ons.
