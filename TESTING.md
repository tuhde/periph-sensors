# Testing

All tests run on a host without hardware.

| What | Command |
|---|---|
| Golden vectors are current | `python3 scripts/generate-vectors.py --check` |
| Python, CPython | `python3 python/tests/run.py` |
| Python, MicroPython unix port | `micropython python/tests/run.py` |
| C++, core and golden vectors (float64 and float32) | `cpp/tests/run.sh` |
| C++, additionally the adapters against the `periph` drivers | `PERIPH_DIR=/path/to/Periph cpp/tests/run.sh` |
| Rust, core and golden vectors (float64) | `cd rust && cargo test --features full,std` |
| Rust, core and golden vectors (float32) | `cd rust && cargo test --features full,std,float32 --tests --lib` |
| Rust, additionally the adapters against the `periph` drivers | `cd rust && cargo test --features periph,std --all-targets` |
| Go, core, golden vectors and adapters (float64) | `cd go && go test ./...` |
| Go, the same in float32 | `cd go && go test -tags periph_sensors_float32 ./...` |
| Node.js, core, golden vectors and adapters on stub drivers | `cd nodejs && npm test` |
| Node.js, additionally the adapters against the `periph` drivers | `cd nodejs && npm install --no-save --no-package-lock --ignore-scripts periph@1.8.0 && npm test` |
| JVM, core, golden vectors and adapters | `cd jvm && mvn test` |
| JVM, the same against another `periph` release | `cd jvm && mvn test -Dperiph.version=1.7.0` |

The JVM tests need JDK 25 and Maven. They run every adapter on a stub driver, and construct every
source on the real driver with a connection that fails every transfer.

The Node.js tests need Node 18 or newer. The tests against the drivers are skipped while `periph`
is not installed, unless `PERIPH_SENSORS_REQUIRE_PERIPH` is set. They include constructing every
source on a connection that fails every transfer.

The Go adapter tests run every source on a stub driver, and a few on the real drivers with
`periph`'s mock connection. `periph` has no `go/v*` tags; select a release by its commit, for
example `go get github.com/tuhde/Periph/go@ee7fa3f036d2` for 1.8.0. CI does not build with
TinyGo.

The Rust adapter tests build against `periph` from crates.io; select a version with
`cargo update -p periph --precise 1.7.0`. They construct the sources on a fake bus, disconnect
it and check that every reading is an error.

The C++ adapter tests compile every source against the real drivers and run it on a fake bus
without a chip. They take about a minute, mostly driver timeouts.

Each language adds its runner here with its implementation. Every runner must load all files
in `testvectors/filters/` and fail on a filter it does not implement, unless the file is listed
as skipped for that stage. Hardware-in-loop tests are optional add-ons.
