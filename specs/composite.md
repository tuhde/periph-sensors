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
   candidate and, if `max_deviation` is set, within `max_deviation` of the **reference** (see
   below); without a reference it does not count as good.
6. A source is **excluded** when `bad >= fail_after` and **readmitted** when
   `good >= recover_after`.

### Reference for readmission

The reference is the fused value, except when all sources were excluded at the start of the
`read()`. Then nothing is fused, and without a rule of its own no source could return.

Each source has a flag `disagreed`, initially false. It is set when the source is a candidate
and either is an outlier in step 3, or is excluded and does not count as good while a value was
fused. It is cleared when the source counts as good. While all sources are excluded:

- If there are candidates without `disagreed`, the reference is their median, and candidates
  with `disagreed` do not count as good. Sources that only failed to answer can therefore
  return, also one by one.
- Otherwise the reference is the median of all candidates, but only if more than half of all
  sources are candidates within `max_deviation` of it. A source that was excluded for
  disagreeing is therefore never readmitted just because it is the only one answering.

Result: `ERROR` with `NOT_READY` if nothing could be fused. `SUSPECT` if exactly two sources
were fused, `max_deviation` is set and they differ by more than `max_deviation` (which one is
wrong is unknown). Otherwise `OK`; in particular, with `max_deviation=None` there is no
disagreement check. `t_ms` is the oldest among the fused readings.

`health()` returns per source: `state` (`OK`, `SUSPECT` while `bad > 0`, `EXCLUDED`), `bad`,
`good`, `last_error`.

## DerivedSensor

`DerivedSensor(fn, inputs, quantity, channel="")`: reads every input and returns
`fn(*values)`. Any `ERROR` input gives `ERROR` with that input's code; otherwise quality is the
worst input quality. `t_ms` is the oldest input time. An exception or NaN from `fn` gives
`ERROR` / `RANGE`.

## Poller (Minimal)

`Poller(source, period_s, clock=ticks_ms, sleep=<platform sleep>)` iterates over readings.
`clock()` returns ms in the domain of `ticks_ms`; `sleep(ms)` blocks for an integer number of
ms. Both are injectable, and `Poller` uses no other source of time. `period_s <= 0` raises.

The period in ms is `p = max(1, ceil(x − 0.001))` with
`x = 1000 · max(period_s, source.min_interval())`. The tolerance of 0.001 ms keeps binary
rounding from adding a whole millisecond. It is absolute: a relative tolerance would shorten
long periods (3600 s must give `p = 3600000`). Acquisition `k` is due at `t0 + k·p`, so
timing does not drift:

- `t0 = clock()` at the first `next()`, not at construction. Slot 0 is acquired immediately.
- `Poller` stores the current due time `due` (initially `t0`) and advances it with
  `ticks_add`. It never computes `k·p` from `t0`, so it keeps working across a wrap.
- For each later slot: `due = ticks_add(due, p)`, then `late = ticks_diff(clock(), due)`.
  If `late < 0`, call `sleep(-late)`. If `late >= p`, the fully elapsed slots are skipped:
  `due = ticks_add(due, (late // p) · p)`. Then acquire.
- Missed slots are not caught up: there is at most one acquisition per slot.

Example, `p = 1000`, `t0 = 0`: if the consumer asks for the next slot at 3400, slots 1 and 2
are skipped and slot 3 is acquired at once; the one after that is acquired at 4000.

A `Sensor` yields all its readings per slot: they are yielded one by one, in the order of
`quantities()`, and the next slot starts only after the last of them.

## Scheduler

`add(source, period_s, callback)`, `run_once() -> seconds until the next acquisition is due`,
`run()`. Same timing rule per source. No threads; storage for entries is fixed at
construction on embedded targets.
