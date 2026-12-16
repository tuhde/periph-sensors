# Data model

## Quantity

| Name | Unit | Value |
|---|---|---|
| `TEMPERATURE` | K | scalar |
| `HUMIDITY_REL` | ratio 0..1 | scalar |
| `PRESSURE` | Pa | scalar |
| `ILLUMINANCE` | lx | scalar |
| `IRRADIANCE` | W/m² | scalar |
| `ACCELERATION` | m/s² | vector (x, y, z) |
| `ANGULAR_RATE` | rad/s | vector (x, y, z) |
| `MAGNETIC_FLUX` | T (flux density) | vector (x, y, z) |
| `DISTANCE` | m | scalar |
| `VOLTAGE` | V | scalar |
| `CURRENT` | A | scalar |
| `POWER` | W | scalar |
| `ENERGY` | J | scalar |
| `CO2` | mol/mol | scalar |
| `TVOC` | mol/mol | scalar |
| `TVOC_MASS` | kg/m³ | scalar |
| `PM_MASS` | kg/m³ | scalar |
| `CHARGE_STATE` | ratio 0..1 | scalar |

`TVOC` and `TVOC_MASS` are separate because sensors report either a mole fraction or a mass
concentration, and converting needs an assumed gas mixture.

## Channel

A short string that tells apart several values of one quantity from one device. The primary
value has the empty channel `""`. Names are fixed per adapter ([adapters.md](adapters.md)),
for example `object`, `ambient`, `shunt`, `pm2_5`, `equivalent`, `uva`, `ch1`.

## Reading

| Field | Type | Meaning |
|---|---|---|
| `value` | float, 3-vector or array | in the unit above; NaN when `quality` is `ERROR` |
| `quantity` | `Quantity` | |
| `channel` | string | default `""` |
| `t_ms` | integer | monotonic milliseconds at acquisition |
| `t_wall` | optional float | Unix time in seconds, only if the platform has a set clock |
| `quality` | `Quality` | `OK`, `STALE`, `SUSPECT`, `ERROR` |
| `uncertainty` | optional float | 1σ, same unit as `value` |
| `error` | optional `ErrorCode` | set when `quality` is `ERROR` ([errors.md](errors.md)) |

Quality, from best to worst: `OK` < `SUSPECT` < `STALE` < `ERROR`. "Worst of" uses this order.

## Time

`t_ms` may wrap. All time arithmetic uses the library's helpers, never plain `+` or `-`:

| Helper | Meaning |
|---|---|
| `ticks_ms()` | current monotonic time in ms |
| `ticks_add(t, ms)` | `t` shifted by `ms`, wrapped to the platform's period |
| `ticks_diff(a, b)` | signed `a − b`; with period `P`: `((a − b + P/2) mod P) − P/2` |

| Python platform | Source | Period `P` |
|---|---|---|
| MicroPython | `time.ticks_ms`, `time.ticks_add`, `time.ticks_diff` | port-defined; delegate to `time` |
| CircuitPython | `supervisor.ticks_ms` | 2^29 |
| CPython | `time.monotonic_ns() // 1_000_000` | none; plain integer `+` and `−` |

With a finite period, `ticks_diff` is only valid while the true difference is in
`[−P/2, P/2)`. Callers must not compare times further apart.

## Unit helpers

For display only; stored values are never converted: `celsius(k)`, `kelvin(c)`, `percent(ratio)`,
`hectopascal(pa)`, `ppm(ratio)`, `ppb(ratio)`, `ug_per_m3(kg_m3)`.
