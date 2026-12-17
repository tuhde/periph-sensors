# periph-sensors

A sensor abstraction and signal-processing layer on top of the
[`periph`](https://github.com/tuhde/Periph) chip drivers: one interface for every sensor,
SI measurements with timestamps and quality flags, reusable filters and redundant sensors.

**Status:** the Python Minimal and Full stages and the `periph` adapters are implemented in
[`python/`](python/). There is no release yet. The tests run without hardware, see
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

## More

- Specifications: [`specs/`](specs/)
- Shared filter test vectors: [`testvectors/`](testvectors/)
- Tracking: [GitHub issues](https://github.com/tuhde/periph-sensors/issues)

Planned languages: Python (MicroPython, CircuitPython, Linux), C++, Rust, Go/TinyGo,
Node.js, JVM.

## License

Apache-2.0, see [LICENSE](LICENSE).
