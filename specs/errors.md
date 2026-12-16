# Errors and health

## ErrorCode

| Code | Meaning | Typical cause in `periph` drivers |
|---|---|---|
| `NOT_READY` | no valid value yet | warm-up, no source left to fuse, exhausted `MockSource` |
| `TIMEOUT` | the device did not answer in time | `TimeoutError`, `OSError` with `ETIMEDOUT` |
| `BUS` | transfer or data integrity failure | `OSError`, CRC or checksum error, driver error classes |
| `RANGE` | value outside the measurable range | overflow, `None`, NaN, invalid range status |
| `NOT_SUPPORTED` | the operation does not exist on this device | `NotImplementedError` |

Python adapters map exceptions raised by a driver's read methods: `TimeoutError` or
`ETIMEDOUT` → `TIMEOUT` (test first), `NotImplementedError` → `NOT_SUPPORTED`, every other
`Exception` → `BUS`. This covers `ValueError` (CRC in several drivers), `RuntimeError` and the
`<Chip>Error` classes, some of which are not `OSError`. Other languages map their driver error
types to the same codes.

## Stale detection

A reading is stale when its age exceeds `stale_after`; consumers that hold readings
(`RedundantSensor`, displays) apply it. `is_stale(reading, now_ms, stale_after_s)` is provided.

## StuckDetector (Full)

`StuckDetector(n, epsilon=0)` wraps a `ScalarSource`. When the last `n` non-error values all
lie within `epsilon` of each other, readings are marked `SUSPECT`. Choose `n` large enough
that a quiet quantised sensor does not trigger it. A repeated reading
([filters.md](filters.md#repeated-readings)) does not count as another value.
