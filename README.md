# periph-sensors

A sensor abstraction and signal-processing layer on top of the
[`periph`](https://github.com/tuhde/Periph) chip drivers: one interface for every sensor,
SI measurements with timestamps and quality flags, reusable filters and redundant sensors.

**Status:** the Minimal and Full stages and the `periph` adapters are implemented in Python
([`python/`](python/)), C++ ([`cpp/`](cpp/)), Rust ([`rust/`](rust/)), Go / TinyGo
([`go/`](go/)), Node.js ([`nodejs/`](nodejs/)) and on the JVM ([`jvm/`](jvm/)). There is no
release yet. The tests run without hardware, see
[TESTING.md](TESTING.md); the adapters have not been tested on real chips.

## Python

Each chip of `periph` with a supported quantity has a source class in
`periph_sensors.adapters.<category>` ([specs/adapters.md](specs/adapters.md)):

```python
from periph_sensors import Quantity, celsius
from periph_sensors.adapters.humidity import Sht31Source

sensor = Sht31Source(connection)  # a periph I2CConnection; or Sht31Source(driver=obj)
reading = sensor.channel(Quantity.TEMPERATURE).read()
print(celsius(reading.value))
```

On MicroPython, install the manifest of the adapter category (it pulls in the core) and
`periph`'s manifest of the chip:

```sh
mpremote mip install github:tuhde/periph-sensors/python/periph_sensors_humidity.json
mpremote mip install github:tuhde/Periph/python/periph/chips/humidity/sht31.json
```

See [`python/examples/`](python/examples/): `minimal.py`, `complete.py` and `demo.py` (three
redundant temperature sensors, one failing). All three run without hardware.

### Footprint

Flash on RP2040: size of the `.mpy` files, compiled with mpy-cross 1.25.0
(`-march=armv6m`), without filesystem overhead and without `periph`.

| Part | Manifest | Bytes |
|---|---|---:|
| Minimal (core) | `periph_sensors.json` | 6 881 |
| Full, in addition | `periph_sensors_full.json` | 10 883 |
| Adapter base, once for all categories | each category manifest | 1 587 |
| accelerometer | `periph_sensors_accelerometer.json` | 1 123 |
| environmental | `periph_sensors_environmental.json` | 1 213 |
| gas | `periph_sensors_gas.json` | 2 341 |
| gyroscope | `periph_sensors_gyroscope.json` | 652 |
| humidity | `periph_sensors_humidity.json` | 1 341 |
| imu | `periph_sensors_imu.json` | 1 139 |
| light | `periph_sensors_light.json` | 1 442 |
| magnetometer | `periph_sensors_magnetometer.json` | 638 |
| power | `periph_sensors_power.json` | 1 929 |
| pressure | `periph_sensors_pressure.json` | 1 753 |
| temperature | `periph_sensors_temperature.json` | 1 966 |
| tof | `periph_sensors_tof.json` | 659 |

The temperature, accelerometer, gyroscope, magnetometer and imu manifests also install Full,
which provides the image and vector source types.

RAM use on RP2040 has not been measured yet.

## C++

Header-only C++14 without heap allocation. Add `cpp/src` to the include path and include
`periph_sensors.h` (Minimal) or `periph_sensors_full.h`. Window sizes and source counts are
template arguments. Values are `double`, or `float` with `-DPERIPH_SENSORS_FLOAT32`. Wrong
arguments throw `std::invalid_argument`, or abort if exceptions are disabled.

The adapter headers load no drivers: include the `periph` header of the chip as well.

```cpp
#include <chips/humidity/SHT31.h>
#include <periph_sensors.h>
#include <periph_sensors/adapters/humidity.h>

using namespace periph_sensors;

adapters::humidity::Sht31Source sensor(i2c);  // a periph I2CConnection
Reading r = sensor.channel(Quantity::TEMPERATURE).read();
if (r.quality == Quality::OK) show(celsius(r.scalar()));
```

Notes on the adapters:

- Many `periph` drivers report a failed transfer only through `Connection::ok()`. A source
  constructed on a connection detects this by itself. If you construct the driver, construct
  it on an `adapters::Probe` and pass both, or such failures go unnoticed (and the LPS22DF
  driver blocks forever); see `adapters/detail.h`.
- Some `periph` drivers call `abort()` in their constructor if the chip does not answer, for
  example BMP085, MPU6050, TMP117 and VL53L0X. A source cannot prevent that. Once constructed,
  a chip that disappears gives `ERROR` readings like any other.
- The magnetometers of ICM20948, MPU9250 and MPU9255 are exposed by `Icm20948MagSource`,
  `Mpu9250MagSource` and `Mpu9255MagSource`, which take a Full driver with `enable_mag()` called.

See [`cpp/examples/`](cpp/examples/): `minimal.cpp`, `complete.cpp` and `demo.cpp`. All three run
without hardware; the latter two need `periph`'s headers on the include path.

### Footprint

Linked size minus that of an empty program, without `periph`: arm-none-eabi-g++ 14.2, `-Os`,
newlib-nano, `--gc-sections`, no exceptions or RTTI, `-DPERIPH_SENSORS_FLOAT32`, with `abort`,
`operator delete` and `__cxa_pure_virtual` stubbed as embedded frameworks do. RAM is static
(`.data` + `.bss`) and does not include stack. No heap is used.

| Program | Cortex-M0+ (RP2040) flash | RAM | Cortex-M4F flash | RAM |
|---|---:|---:|---:|---:|
| Minimal: one source, `Ema`, `Median<5>`, `Poller` | 12 348 B | 828 B | 3 360 B | 828 B |
| Full: three sources, `Ema`, `Median<5>`, `Hampel<7>`, `StuckDetector<10>`, `RedundantSensor<3>`, `Scheduler<2>` | 17 876 B | 688 B | 7 588 B | 688 B |

The Cortex-M0+ has no FPU, so its flash numbers include the soft-float routines.

## Rust

The crate `periph-sensors` is `no_std` and does not allocate. Until it is released, depend on it
by git:

```toml
periph-sensors = { git = "https://github.com/tuhde/periph-sensors", features = ["periph"] }
```

| Feature | Adds |
|---|---|
| (none) | Minimal: sources, `Ema`, `Median`, pollers |
| `full` | the other filters, fixed-point filters, `RedundantSensor`, `DerivedSensor`, `Scheduler`, `StuckDetector` |
| `periph` | the adapters on the `periph` crate, `>=1.7, <2`; implies `full` |
| `std` | `StdClock`, `StdSleep` |
| `float32` | `f32` instead of `f64` values |

Window sizes and source counts are const generics. Wrong arguments return `ConfigError`.

```rust
use core::cell::RefCell;
use periph_sensors::adapters::humidity::Sht31Source;
use periph_sensors::{celsius, Quantity, ScalarSource, SensorCell};

// An embedded-hal 1.0 I2c and DelayNs, and a closure returning milliseconds.
let sensor = RefCell::new(Sht31Source::new(i2c, 0x44, delay, || millis())?);
let reading = sensor.channel(Quantity::Temperature, "")?.read();
let t = celsius(reading.value);
```

Notes on the adapters:

- Some `periph` drivers panic if the chip does not identify itself during construction:
  ADXL345, ADXL362, BMA150, BMA180, ENS160, FXAS21002C, FXOS8700, LIS3DH, LPS28DFW, LSM303,
  MMA8451Q, MPU6050, MPU9250, MPU9255 (BMP085/BMP180 on invalid calibration data). A source
  cannot prevent that. Once constructed, a failing bus gives `Error` readings.
- The LPS22DF driver polls its data-ready bit without a timeout. A chip that answers but never
  sets the bit blocks `read()`.
- `periph`'s ENS160 driver panics when it is read before its output is valid, so the source
  reports `NotReady` during warm-up and initial start-up, where the spec asks for `Suspect`.
- The magnetometers of ICM20948, MPU9250 and MPU9255 are exposed by `Icm20948MagSource`,
  `Mpu9250MagSource` and `Mpu9255MagSource`, which take a Full driver.
- The MLX90640 image is available through `Mlx90640Source::image()`. The source holds the image
  buffer (6 kB, or 3 kB with `float32`).
- DHT11 is `Dht11Source` for pin-based drivers on bare metal and `Dht11LinuxSource` with `std`.
  Neither is covered by the tests beyond compiling.

See [`rust/examples/`](rust/examples/): `minimal.rs` (`--features std`), `complete.rs` and
`demo.rs` (`--features periph,std`). All three run without hardware.

### Footprint

Linked size minus that of an empty program, without `periph`: stable Rust, `opt-level = "z"`,
LTO, `panic = "abort"`, feature `float32`. No heap is used. There is no static RAM besides the
objects the program creates; their sizes are listed below and are the same on both targets.
Stack is not included.

| Program | riscv32imc (ESP32-C3, no FPU) flash | riscv32imafc (FPU) flash |
|---|---:|---:|
| Minimal: one source, `Ema`, `Median<5>`, `Poller` | 6 381 B | 4 439 B |
| Full: three sources, `Ema`, `Median<5>`, `Hampel<7>`, `StuckDetector<10>`, `RedundantSensor<3>`, `Scheduler<2>` | 15 344 B | 11 822 B |

| Object | RAM |
|---|---:|
| `Ema` | 12 B |
| `Median<5>` | 32 B |
| `Hampel<7>` | 52 B |
| `StuckDetector<_, 10>`, without its source | 104 B |
| `RedundantSensor<_, _, 3>`, sources as `&mut dyn ScalarSource` | 112 B |
| `Scheduler<_, _, 2>` | 76 B |

## Go and TinyGo

The module is `github.com/tuhde/periph-sensors/go`:

| Package | Content |
|---|---|
| `.../go` (package `sensors`) | Minimal: sources, `Ema`, `Median`, `Poller` |
| `.../go/full` | the other filters, fixed-point filters, `RedundantSensor`, `DerivedSensor`, `Scheduler`, `StuckDetector` |
| `.../go/adapters/<category>` | the sources for the `periph` drivers; only these import `periph` |

Buffers are allocated in the constructors; reading a source and updating a filter do not
allocate (the `periph` drivers themselves may). Values are `float64`, or `float32` with
`-tags periph_sensors_float32`.

```go
import (
	sensors "github.com/tuhde/periph-sensors/go"
	"github.com/tuhde/periph-sensors/go/adapters/humidity"
)

sensor, err := humidity.NewSht31Source(conn) // a periph connection.Connection
if err != nil {
	return err
}
temp, err := sensor.Channel(sensors.Temperature, "")
if err != nil {
	return err
}
if r := temp.Read(); r.Quality == sensors.OK {
	fmt.Println(sensors.Celsius(r.Value))
}
```

Notes:

- `periph` has no `go/v*` tags, so `go.mod` requires it by pseudo-version. The minimum is the
  commit of `periph` 1.7.0; 1.8.0 is tested as well.
- Every adapter has a second constructor, `New<Chip>SourceFromDriver`, which wraps an existing
  Minimal or Full driver.
- `periph`'s ENS160 driver returns an error until its output is valid, so the source reports
  `NotReady` during warm-up and initial start-up, where the spec asks for `Suspect`.
- Driver timeouts are reported as `Timeout` where `periph` exports the error value, otherwise
  as `Bus`.
- The magnetometers of ICM20948, MPU9250 and MPU9255 are exposed by
  `NewIcm20948MagSourceFromDriver`, `NewMpu9250MagSourceFromDriver` and
  `NewMpu9255MagSourceFromDriver`, which take a Full driver with `EnableMag` called.

See [`go/examples/`](go/examples/): `minimal`, `complete` and `demo`, run with
`go run ./examples/<name>` from `go/`. All three run without hardware.

### Footprint

Linked size minus that of an empty program, without `periph`: TinyGo 0.41.1, `-opt=z`,
`-panic=trap`, `-scheduler=none`, `-tags periph_sensors_float32`. Flash includes the runtime
support the program pulls in, such as soft-float routines for `float64` time arithmetic.

| Program | Cortex-M0+ (`pico`) flash | static RAM | Cortex-M4F (`feather-m4`) flash | static RAM |
|---|---:|---:|---:|---:|
| Minimal: one source, `Ema`, `Median` of 5, `Poller` | 14 548 B | 96 B | 13 812 B | 96 B |
| Full: three sources, `Ema`, `Median` of 5, `Hampel` of 7, `StuckDetector` of 10, `RedundantSensor` of 3, `Scheduler` of 2 | 23 072 B | 96 B | 21 736 B | 96 B |

Sources, filters and their windows live on the heap, allocated once at construction; static
RAM does not include them or the stack.

## Node.js

The package `periph-sensors` is CommonJS for Node 18 or newer. `periph` is an optional peer
dependency, `>=1.7, <2`, needed only for constructing drivers.

| Module | Content |
|---|---|
| `periph-sensors` | Minimal: sources, `Ema`, `Median`, `Poller` |
| `periph-sensors/full` | Minimal, plus the other filters, fixed-point filters, `RedundantSensor`, `DerivedSensor`, `Scheduler`, `StuckDetector` |
| `periph-sensors/adapters/<category>` | the sources for the `periph` drivers |

Everything that measures is asynchronous: `read()` returns a promise, and a `Poller` is an async
iterator.

```js
const { Quantity, Quality, celsius } = require('periph-sensors');
const { Sht31Source } = require('periph-sensors/adapters/humidity');

const sensor = await Sht31Source.create(connection); // a periph I2C connection
const reading = await sensor.channel(Quantity.TEMPERATURE).read();
if (reading.quality === Quality.OK) console.log(celsius(reading.value));
```

Notes on the adapters:

- `await <Source>.create(connection, { driverArgs })` constructs the driver, waits for its
  initialisation and rejects if that fails. `new <Source>(driver)` wraps a driver that is already
  initialised. Chips with two addresses take the second connection in `driverArgs` (LSM303,
  VEML6070).
- Many `periph` drivers start their initialisation in the constructor without awaiting it, so
  constructing them directly on a chip that does not answer can end the process with an
  unhandled promise rejection. `create()` catches this by wrapping the drivers' private init
  methods.
- `periph`'s ENS160 driver throws until its output is valid, so the source reports `NOT_READY`
  during warm-up and initial start-up, where the spec asks for `SUSPECT`.
- `periph` drivers report timeouts as plain `Error`s. They are recognised as `TIMEOUT` by their
  message; other driver errors are `BUS`.
- The magnetometers of ICM20948, MPU9250 and MPU9255 are exposed when the source wraps a Full
  driver on which `enableMag()` was called.

See [`nodejs/examples/`](nodejs/examples/): `minimal.js`, `complete.js` and `demo.js`, run with
`node examples/<name>.js` from `nodejs/`. All three run without hardware.

### Footprint

There is no flash limit to meet on the platforms that run Node.js. The npm package without
`periph` is 21 kB packed and 74 kB unpacked. Loading it adds about 190 KiB of V8 heap for
`periph-sensors` and about 490 KiB for `periph-sensors/full` (Node 20.19, x86-64, after garbage
collection).

## JVM

The Maven artifact `it.uhde:periph-sensors` is a Java library for Java 25 or newer, the version
`periph` requires. Until it is released, build and install it with `mvn install` in `jvm/`.
`periph` is an optional dependency, needed only for the adapters; declare it yourself:

```xml
<dependency>
    <groupId>it.uhde</groupId>
    <artifactId>periph-sensors</artifactId>
    <version>0.1.0-SNAPSHOT</version>
</dependency>
<dependency>
    <groupId>it.uhde</groupId>
    <artifactId>periph-java</artifactId>
    <version>1.8.0</version> <!-- 1.7 or newer, below 2 -->
</dependency>
<dependency>
    <groupId>it.uhde</groupId>
    <artifactId>periph-connection</artifactId>
    <version>1.8.0</version>
</dependency>
```

| Package | Content |
|---|---|
| `it.uhde.periph.sensors` | Minimal: sources, `Ema`, `Median`, `Poller` |
| `it.uhde.periph.sensors.full` | the other filters, fixed-point filters, `RedundantSensor`, `DerivedSensor`, `Scheduler`, `StuckDetector`, vector and image channels |
| `it.uhde.periph.sensors.adapters.<category>` | the sources for the `periph` drivers |

```java
import it.uhde.periph.connection.I2CConnection;
import it.uhde.periph.sensors.Quality;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.Reading;
import it.uhde.periph.sensors.Units;
import it.uhde.periph.sensors.adapters.humidity.Sht31Source;

var sensor = Sht31Source.create(new I2CConnection(1, 0x44)); // or new Sht31Source(driver)
Reading r = sensor.channel(Quantity.TEMPERATURE).read();
if (r.quality() == Quality.OK) System.out.println(Units.celsius(r.value()));
```

Notes:

- Use the library on the class path. `periph-java` 1.8.0's module descriptor does not export
  some of its driver packages (among them `humidity` and `gas`), so those drivers cannot be
  used from the module path.
- `Sensor.read()` returns all readings of one measurement. A single scalar comes from
  `sensor.channel(...)`, vectors and images from `Channels.vector(...)` and `Channels.image(...)`.
- `periph` drivers report timeouts as plain `IOException`s. They are recognised as `TIMEOUT` by
  their message; other driver exceptions are `BUS`.
- `periph`'s ENS160 driver throws until its output is valid, so the source reports `NOT_READY`
  during warm-up and initial start-up, where the spec asks for `SUSPECT`.
- The LPS22DF driver polls its data-ready bit without a timeout. A chip that answers but never
  sets the bit blocks `read()`.
- The magnetometers of ICM20948, MPU9250 and MPU9255 are exposed when the source wraps a Full
  driver on which `enableMag` was called.

See [`jvm/examples/`](jvm/examples/): `Minimal.java`, `Complete.java` and `Demo.java`, run with
`jvm/examples/run.sh`. All three run without hardware.

### Footprint

There is no flash limit to meet on the platforms that run a JVM. The jar, without `periph`, is
197 kB: about 19 kB of compressed classes for Minimal, 36 kB for Full and 109 kB for the 97
adapters. Classes are loaded on first use, so unused adapters cost no memory.

## More

- Specifications: [`specs/`](specs/)
- Shared filter test vectors: [`testvectors/`](testvectors/)
- Tracking: [GitHub issues](https://github.com/tuhde/periph-sensors/issues)

## License

Apache-2.0, see [LICENSE](LICENSE).
