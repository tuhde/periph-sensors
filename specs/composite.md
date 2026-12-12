# Composite sensors

All are Full stage except `Poller`.

## RedundantSensor

`RedundantSensor(sources, strategy="median", weights=None, max_deviation=None, fail_after=3,
recover_after=3, stale_after=None)`

`sources` are `ScalarSource`s of the same quantity; a mismatch raises. It is itself a
`ScalarSource`. Channels may differ, except that `equivalent` CO2 cannot be mixed with other
CO2 channels.

Each `read()`:

1. Read all sources, excluded ones too.
2. **Candidates:** readings with quality `OK` or `SUSPECT`, finite value and, if `stale_after`
   (seconds) is set, age `<= stale_after`.
3. **Outliers:** only if `max_deviation` is set and there are at least 3 candidates from
   non-excluded sources: those with `|x − median| > max_deviation`.
4. **Fuse** the remaining candidates of non-excluded sources: `median`, `mean`, or `weighted`
   (`Σw·x / Σw`).
5. **Count:** a source that is not a candidate or is an outlier gets `bad += 1`, `good = 0`;
   otherwise `bad = 0`, and `good += 1`. An excluded source counts as good only if it is a
   candidate and within `max_deviation` of the fused value (any candidate if unset).
6. A source is **excluded** when `bad >= fail_after` and **readmitted** when
   `good >= recover_after`.

Result: `ERROR` with `NOT_READY` if nothing could be fused. `SUSPECT` if exactly two sources
were fused and they differ by more than `max_deviation` (which one is wrong is unknown).
Otherwise `OK`. `t_ms` is the oldest among the fused readings.

`health()` returns per source: `state` (`OK`, `SUSPECT` while `bad > 0`, `EXCLUDED`), `bad`,
`good`, `last_error`.

## DerivedSensor

`DerivedSensor(fn, inputs, quantity, channel="")`: reads every input and returns
`fn(*values)`. Any `ERROR` input gives `ERROR` with that input's code; otherwise quality is the
worst input quality. `t_ms` is the oldest input time. An exception or NaN from `fn` gives
`ERROR` / `RANGE`.

## Poller (Minimal)

`Poller(source, period_s)` iterates over readings. Acquisition `k` is due at `t0 + k·p`, with
`p = max(period_s, source.min_interval())`, so timing does not drift. Missed slots are
skipped, not caught up. A `Sensor` yields all its readings per slot.

## Scheduler

`add(source, period_s, callback)`, `run_once() -> seconds until the next acquisition is due`,
`run()`. Same timing rule per source. No threads; storage for entries is fixed at
construction on embedded targets.
