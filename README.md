# periph-sensors

A sensor abstraction and signal-processing layer on top of the
[`periph`](https://github.com/tuhde/Periph) chip drivers: one interface for every sensor,
SI measurements with timestamps and quality flags, reusable filters and redundant sensors.

**Status:** specification stage; there is no library code yet.

- Specifications: [`specs/`](specs/)
- Shared filter test vectors: [`testvectors/`](testvectors/)
- Tracking: [GitHub issues](https://github.com/tuhde/periph-sensors/issues)

Planned languages: Python (MicroPython, CircuitPython, Linux), C++, Rust, Go/TinyGo,
Node.js, JVM.

## License

Apache-2.0, see [LICENSE](LICENSE).
