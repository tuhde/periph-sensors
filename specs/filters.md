# Filters

## Interface

A filter is a pure object with no I/O.

| Method | Meaning |
|---|---|
| `update(x, t_ms)` | consume one sample; return the output |
| `reset()` | return to the initial state |
| `filter(source)` | wrap a `ScalarSource` |

In Python a filter is also callable: `f(source)` (`__call__`) is an alias for
`f.filter(source)`. Languages without callable objects provide `filter(source)` only.

Rate changers (`Decimate`, `Resample`) return a list of `(t_ms, x)`, possibly empty. All other
filters return one value.

When wrapping a source, an `ERROR` reading passes through unchanged and does not touch the
filter state. A NaN passed to `update` returns NaN and does not touch the state. Output
readings keep `t_ms` and quality of the input, except where a filter sets `SUSPECT`.

### Repeated readings

A source with `min_interval() > 0` returns its previous reading again until the interval has
passed. That is not a new sample. If the wrapped source has `min_interval() > 0` and a reading
has the same `t_ms` as the previous reading the wrapper consumed, the wrapper returns its
previous output unchanged and does not touch the filter state. The comparison is by `t_ms`,
not by object identity. With `min_interval() == 0` every reading is a new sample, even if
`t_ms` is equal.

### Wrapped rate changers

A wrapped `Decimate` or `Resample` is still a `ScalarSource`: every `read()` returns exactly
one `Reading`.

- If outputs are pending, `read()` returns the oldest and does not read the wrapped source.
- Otherwise `read()` reads the wrapped source once and feeds the sample to the filter. If that
  emits outputs, it returns the oldest; if it emits none, it returns `ERROR` / `NOT_READY` with
  the input's `t_ms`. An `ERROR` input passes through unchanged.
- An output has the emitted `t_ms`. Its quality is the worst of the samples it was computed
  from: the `m` samples for `Decimate`, the samples it interpolates between for `Resample`.
- Implementations without heap allocation in hot paths compute pending `Resample` outputs on
  demand; a long gap between two samples must not need a buffer that grows with the gap.

Windowed filters use the samples available while fewer than `n` have arrived. Window sizes
are `>= 1`; invalid parameters raise at construction.

## Definitions

`w` is the window of the last `n` raw samples, including the current one.

| Filter | Stage | Output |
|---|---|---|
| `Ema(alpha)` | Minimal | `y0 = x0`; `y = y + alpha·(x − y)`; `0 < alpha <= 1` |
| `Median(n)` | Minimal | median of `w`; even count: mean of the two middle values |
| `Mean(n)` | Full | arithmetic mean of `w` |
| `TrimmedMean(n, k)` | Full | mean of sorted `w` without the `k` lowest and `k` highest; if `len(w) <= 2k`, the median |
| `Hampel(n, n_sigma=3, min_sigma=0)` | Full | `m = median(w)`, `s = max(1.4826·median(\|w_i − m\|), min_sigma)`; if `len(w) >= 3` and `\|x − m\| > n_sigma·s` output `m` and mark `SUSPECT`, else `x` |
| `RateLimiter(max_rate)` | Full | `y0 = x0`; `y = y + clamp(x − y, −max_rate·dt, max_rate·dt)`, `dt` in seconds since the previous sample; `max_rate` per second |
| `Deadband(width)` | Full | `y0 = x0`; if `\|x − y\| > width` then `y = x` |
| `Hysteresis(low, high)` | Full | 0 or 1; `x >= high` sets 1, `x <= low` sets 0, else unchanged; initial state 1 if `x0 >= high`, else 0 |
| `Decimate(m)` | Full | every `m`-th sample emits the mean of the last `m`, with the `t_ms` of the newest |
| `Resample(period_ms)` | Full | emits linearly interpolated samples at `t0 + k·period_ms` (`t0` = first sample) for every `k` not yet emitted with a time `<= t_ms`; the first sample emits itself |
| `Stats()` | Full | Welford: `count`, `mean`, sample `variance` (`n − 1`; 0 for `count < 2`), `min`, `max`; output is `x` |
| `Trend(n)` | Full | least-squares slope of the last `n` `(t in s, x)` pairs, per second; 0 if fewer than 2 samples or all times equal |

A `Hampel` window with identical samples has `s = min_sigma`; with `min_sigma = 0` any
deviation is then an outlier. For quantised sensors set `min_sigma` to about one step.

`Resample` with two samples at the same `t_ms` uses the newer value.

## Tolerances

Against the golden vectors: `|y − expected| <= max(abs_tol, rel_tol·|expected|)`.

| Arithmetic | `rel_tol` | `abs_tol` |
|---|---|---|
| float64 | 1e-9 | 1e-9 |
| float32 | 1e-5 | 1e-5 |
| fixed point | exact | exact |

## Fixed point

For MCUs without FPU: `EmaFixed`, `MeanFixed`, `MedianFixed`, `RateLimiterFixed`,
`DeadbandFixed` (Full). Samples are `int32` in a caller-chosen unit (for example mK).

| Filter | Definition (`>>` is an arithmetic shift, `floor` rounds down) |
|---|---|
| `EmaFixed(alpha_q15)` | `1 <= alpha_q15 <= 32768`; `int64` state `S0 = x0 << 15`; `S += (alpha_q15·((x << 15) − S)) >> 15`; output `(S + 16384) >> 15` |
| `MeanFixed(n)` | `floor((2·sum + c) / (2·c))`, `c = len(w)` |
| `MedianFixed(n)` | middle value; even count `floor((a + b + 1) / 2)` |
| `RateLimiterFixed(max_rate)` | `max_rate` in units per second; `step = floor(max_rate·dt_ms / 1000)` |
| `DeadbandFixed(width)` | as `Deadband` |

`int64` holds all intermediates for `alpha_q15·((x << 15) − S)` over the whole `int32` range.

## Golden vectors

`testvectors/filters/<name>.json`, produced by `scripts/generate-vectors.py`:

```json
{"filter": "ema", "arithmetic": "float",
 "cases": [{"name": "step", "params": {"alpha": 0.5},
            "input": [{"t": 0, "x": 1.0}], "output": [{"y": 1.0, "suspect": false}]}]}
```

`output` has one entry per input. For rate changers each entry is a list of `{"t", "y"}`.
`Stats` entries add `count`, `mean`, `variance`, `min`, `max`. A JSON `null` is NaN.
