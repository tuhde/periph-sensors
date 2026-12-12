# Architecture

## Packages

| Language | Package | Import / path |
|---|---|---|
| Python | PyPI `periph-sensors`, mip from GitHub | `periph_sensors` (`python/periph_sensors/`) |
| C++ | `periph-sensors` | `cpp/` |
| Rust | crates.io `periph-sensors` | `rust/`, `no_std` |
| Go | `github.com/tuhde/periph-sensors/go` | `go/` |
| Node.js | npm `periph-sensors` | `nodejs/` |
| JVM | Maven `it.uhde:periph-sensors` | `jvm/` |

Versions are independent of `periph`, starting at 0.1.0.

## Layers

| Module | Content | May import `periph` |
|---|---|---|
| `model` | `Quantity`, `Reading`, quality, unit helpers ([data_model.md](data_model.md)) | no |
| `source` | `Sensor` and sub-interfaces, mock source ([source_interface.md](source_interface.md)) | no |
| `filters` | [filters.md](filters.md) | no |
| `composite` | [composite.md](composite.md) | no |
| `errors` | [errors.md](errors.md) | no |
| `adapters` | [adapters.md](adapters.md) | **yes** |

- The dependency on `periph` (`>=1.7,<2`) is used by `adapters` only and is optional where the
  package manager allows it. Adapters import a driver when its source is constructed, so
  importing an adapter module loads no drivers.
- Nothing depends on a concrete bus implementation. Adapters receive a `periph` `Connection`
  or a ready driver object.

## MicroPython

periph-sensors does not declare the whole `periph` library as a `mip` dependency. Users install
the per-chip manifest that `periph` ships, for example
`github:tuhde/Periph/python/periph/chips/humidity/sht31.json`. periph-sensors provides one
manifest for the core and one per adapter category.

## Footprint

Python Minimal (`model`, `source`, `errors`, EMA and median) adds less than 20 kB of flash on
RP2040 (`.mpy`), not counting `periph`. Each implementation records measured RAM and flash
numbers in the README. No allocation in hot paths in C++, Rust and Go.

## Stages

| Stage | Content |
|---|---|
| Minimal | `model`, `Sensor`, `ScalarSource`, `errors`, `Ema`, `Median`, `Poller` |
| Full | all other filters, fixed-point variants, `Vector3Source`, `ImageSource`, `RedundantSensor`, `DerivedSensor`, `Scheduler`, `StuckDetector` |

Adapters are delivered after Full, all categories together.
