# Source interface

## Sensor

| Method | Returns | Meaning |
|---|---|---|
| `quantities()` | list of (quantity, channel) | what `read()` delivers, in this order |
| `read()` | list of `Reading` | blocking; performs a measurement if one is needed |
| `trigger()` | — | start a measurement; no-op by default |
| `is_ready()` | bool | `read()` would not wait; `True` by default |
| `min_interval()` | seconds (float) | shortest time between two measurements; 0 if unrestricted |
| `close()` | — | release the source; does not close the connection |

Rules:

- `read()` does not raise for measurement failures. It returns one `ERROR` reading per entry of
  `quantities()`. Construction errors and wrong arguments raise.
- A call sooner than `min_interval()` after the last measurement returns the previous readings
  unchanged, including `t_ms`. Consumers decide staleness from the age.
- Readings from one measurement share one `t_ms`.

## Typed sub-interfaces

| Interface | `read()` | Notes |
|---|---|---|
| `ScalarSource` | one `Reading` | returned by `sensor.channel(quantity, channel="")` |
| `Vector3Source` | one `Reading` with a 3-vector | returned by `channel()` for vector quantities |
| `ImageSource` | one `Reading` with a row-major array | also `width()`, `height()` |

`channel()` raises if the sensor does not provide the pair. Channels of one sensor share the
underlying measurement: reading two channels within `min_interval()` measures once. With
`min_interval() == 0` every `read()` measures.

## Applying filters

A filter applied to a `ScalarSource` is again a `ScalarSource`:
`temp = Ema(alpha=0.2)(src.channel(Quantity.TEMPERATURE))`. See [filters.md](filters.md).

## Mock source

`MockSource(quantity, values, channel="")` returns the given values in order (an `ErrorCode`
in the list produces an `ERROR` reading) with a caller-controlled clock. Tests and examples
use it to run without hardware.

| Method | Meaning |
|---|---|
| `now()` | current clock value in ms; starts at 0 |
| `advance(ms)` | move the clock forward by `ms`, an integer `>= 0`, using `ticks_add`; a negative value raises |

- The clock moves only through `advance`. `read()` does not move it, and its reading has
  `t_ms = now()`.
- `min_interval()` is 0: every `read()` consumes the next entry of `values`.
- Once `values` is exhausted, every further `read()` returns an `ERROR` reading with
  `NOT_READY`. The values do not repeat.
