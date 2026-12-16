# periph-sensors

A sensor abstraction and signal-processing layer on top of the
[`periph`](https://github.com/tuhde/Periph) chip drivers: one interface for every sensor,
SI measurements with timestamps and quality flags, reusable filters and redundant sensors.

**Status:** the Python Minimal and Full stages are implemented in [`python/`](python/) (all
filters, composite sensors, health); there are no `periph` adapters and no release yet. See [TESTING.md](TESTING.md) for the tests.
RAM and flash use have not been measured yet.

- Specifications: [`specs/`](specs/)
- Shared filter test vectors: [`testvectors/`](testvectors/)
- Tracking: [GitHub issues](https://github.com/tuhde/periph-sensors/issues)

Planned languages: Python (MicroPython, CircuitPython, Linux), C++, Rust, Go/TinyGo,
Node.js, JVM.

## License

Apache-2.0, see [LICENSE](LICENSE).
