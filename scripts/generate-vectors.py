#!/usr/bin/env python3
"""Write testvectors/filters/*.json from the definitions in specs/filters.md.

A deliberately naive reference: it recomputes from the whole history at every step and
shares no code with any library implementation. ``--check`` fails if a file is stale.
"""
import json
import math
import pathlib
import sys

OUT = pathlib.Path(__file__).resolve().parent.parent / 'testvectors' / 'filters'


def median(v):
    s = sorted(v)
    m = len(s) // 2
    return s[m] if len(s) % 2 else (s[m - 1] + s[m]) / 2


def out(y, suspect=False):
    return {'y': y, 'suspect': suspect}


def per_sample(samples, step):
    """Run step(history) for every valid sample; NaN (None) inputs leave no trace."""
    history, result = [], []
    for t, x in samples:
        if x is None:
            result.append(out(None))
            continue
        history.append((t, x))
        result.append(step(history))
    return result


def window(h, n):
    return [x for _, x in h[-n:]]


def ema(s, alpha):
    def step(h):
        y = h[0][1]
        for _, x in h[1:]:
            y += alpha * (x - y)
        return out(y)
    return per_sample(s, step)


def median_f(s, n):
    return per_sample(s, lambda h: out(median(window(h, n))))


def mean(s, n):
    return per_sample(s, lambda h: out(sum(window(h, n)) / len(window(h, n))))


def trimmed_mean(s, n, k):
    def step(h):
        w = sorted(window(h, n))
        if len(w) <= 2 * k:
            return out(median(w))
        core = w[k:len(w) - k]
        return out(sum(core) / len(core))
    return per_sample(s, step)


def hampel(s, n, n_sigma=3, min_sigma=0):
    def step(h):
        w, x = window(h, n), h[-1][1]
        m = median(w)
        sigma = max(1.4826 * median([abs(v - m) for v in w]), min_sigma)
        if len(w) >= 3 and abs(x - m) > n_sigma * sigma:
            return out(m, True)
        return out(x)
    return per_sample(s, step)


def rate_limiter(s, max_rate):
    def step(h):
        t_prev, y = h[0]
        for t, x in h[1:]:
            limit = max_rate * (t - t_prev) / 1000
            y += max(-limit, min(limit, x - y))
            t_prev = t
        return out(y)
    return per_sample(s, step)


def deadband(s, width):
    def step(h):
        y = h[0][1]
        for _, x in h[1:]:
            if abs(x - y) > width:
                y = x
        return out(y)
    return per_sample(s, step)


def hysteresis(s, low, high):
    def step(h):
        state = 1 if h[0][1] >= high else 0
        for _, x in h:
            state = 1 if x >= high else 0 if x <= low else state
        return out(state)
    return per_sample(s, step)


def stats(s):
    def step(h):
        v = [x for _, x in h]
        m = sum(v) / len(v)
        var = sum((x - m) ** 2 for x in v) / (len(v) - 1) if len(v) > 1 else 0.0
        return dict(out(v[-1]), count=len(v), mean=m, variance=var, min=min(v), max=max(v))
    return per_sample(s, step)


def trend(s, n):
    def step(h):
        w = h[-n:]
        ts = [t / 1000 for t, _ in w]
        xs = [x for _, x in w]
        mt, mx = sum(ts) / len(ts), sum(xs) / len(xs)
        den = sum((t - mt) ** 2 for t in ts)
        if len(w) < 2 or den == 0:
            return out(0.0)
        return out(sum((t - mt) * (x - mx) for t, x in zip(ts, xs)) / den)
    return per_sample(s, step)


def decimate(s, m):
    history, result = [], []
    for t, x in s:
        emitted = []
        if x is not None:
            history.append(x)
            if len(history) % m == 0:
                emitted = [{'t': t, 'y': sum(history[-m:]) / m}]
        result.append(emitted)
    return result


def resample(s, period_ms):
    result, previous, due = [], None, None
    for t, x in s:
        emitted = []
        if x is not None:
            if previous is None:
                emitted.append({'t': t, 'y': x})
                due = t + period_ms
            else:
                t0, x0 = previous
                while due <= t:
                    y = x if t == t0 else x0 + (x - x0) * (due - t0) / (t - t0)
                    emitted.append({'t': due, 'y': y})
                    due += period_ms
            previous = (t, x)
        result.append(emitted)
    return result


def ema_fixed(s, alpha_q15):
    def step(h):
        state = h[0][1] << 15
        for _, x in h[1:]:
            state += (alpha_q15 * ((x << 15) - state)) >> 15
        return out((state + 16384) >> 15)
    return per_sample(s, step)


def mean_fixed(s, n):
    def step(h):
        w = window(h, n)
        return out((2 * sum(w) + len(w)) // (2 * len(w)))
    return per_sample(s, step)


def median_fixed(s, n):
    def step(h):
        w = sorted(window(h, n))
        m = len(w) // 2
        return out(w[m] if len(w) % 2 else (w[m - 1] + w[m] + 1) // 2)
    return per_sample(s, step)


def rate_limiter_fixed(s, max_rate):
    def step(h):
        t_prev, y = h[0]
        for t, x in h[1:]:
            limit = max_rate * (t - t_prev) // 1000
            y += max(-limit, min(limit, x - y))
            t_prev = t
        return out(y)
    return per_sample(s, step)


def series(values, dt=1000):
    return [(i * dt, v) for i, v in enumerate(values)]


NOISY = series([20.0, 20.4, 19.8, 20.1, 35.0, 20.2, 19.9, 20.0, 5.0, 20.3, 20.1])
GAPS = series([1.0, None, 3.0, 5.0, None, 7.0])
STEP = series([0.0, 10.0, 10.0, 10.0, 0.0, 0.0])
PRESSURE = series([101325.0, 101327.5, 101322.0, 101330.0, 101324.5])
UNEVEN = [(0, 0.0), (250, 1.0), (1000, 4.0), (1000, 6.0), (3600, -2.0), (4000, -2.0)]
CONSTANT = series([5.0, 5.0, 5.0, 5.0, 5.5, 5.0])
SIGNALS = {'noisy': NOISY, 'gaps': GAPS, 'step': STEP, 'pressure': PRESSURE,
           'uneven': UNEVEN, 'constant': CONSTANT}

INTS = series([20000, 20400, 19800, 20100, 35000, -20200, 19901, 20000, 1, 2])
INT_LIMITS = series([2147483647, -2147483648, 2147483647, 0, -1, -2147483648])
FIXED_SIGNALS = {'noisy': INTS, 'limits': INT_LIMITS}

# name -> (function, [parameter sets])
FLOAT_FILTERS = {
    'ema': (ema, [{'alpha': 0.2}, {'alpha': 1.0}]),
    'median': (median_f, [{'n': 1}, {'n': 4}, {'n': 5}]),
    'mean': (mean, [{'n': 4}]),
    'trimmed_mean': (trimmed_mean, [{'n': 5, 'k': 1}, {'n': 4, 'k': 2}]),
    'hampel': (hampel, [{'n': 5, 'n_sigma': 3, 'min_sigma': 0},
                        {'n': 5, 'n_sigma': 3, 'min_sigma': 0.5}]),
    'rate_limiter': (rate_limiter, [{'max_rate': 0.5}, {'max_rate': 100.0}]),
    'deadband': (deadband, [{'width': 0.3}]),
    'hysteresis': (hysteresis, [{'low': 2.0, 'high': 8.0}]),
    'decimate': (decimate, [{'m': 3}]),
    'resample': (resample, [{'period_ms': 500}, {'period_ms': 1500}]),
    'stats': (stats, [{}]),
    'trend': (trend, [{'n': 4}]),
}
FIXED_FILTERS = {
    'ema_fixed': (ema_fixed, [{'alpha_q15': 6554}, {'alpha_q15': 32768}, {'alpha_q15': 1}]),
    'mean_fixed': (mean_fixed, [{'n': 4}]),
    'median_fixed': (median_fixed, [{'n': 4}, {'n': 5}]),
    'rate_limiter_fixed': (rate_limiter_fixed, [{'max_rate': 500}]),
    'deadband_fixed': (deadband, [{'width': 300}]),
}


def render(name, fn, parameter_sets, signals, arithmetic):
    lines = []
    for params in parameter_sets:
        label = ','.join('%s=%s' % kv for kv in params.items())
        for signal, samples in signals.items():
            case = {'name': '%s %s' % (signal, label) if label else signal,
                    'params': params,
                    'input': [{'t': t, 'x': x} for t, x in samples],
                    'output': fn(samples, **params)}
            lines.append(json.dumps(case, allow_nan=False, separators=(',', ':')))
    return '{"filter":"%s","arithmetic":"%s","cases":[\n%s\n]}\n' % (
        name, arithmetic, ',\n'.join(lines))


def main():
    check = '--check' in sys.argv[1:]
    files = {}
    for filters, signals, arithmetic in ((FLOAT_FILTERS, SIGNALS, 'float'),
                                         (FIXED_FILTERS, FIXED_SIGNALS, 'fixed')):
        for name, (fn, parameter_sets) in filters.items():
            files[name + '.json'] = render(name, fn, parameter_sets, signals, arithmetic)
    stale = [n for n, text in files.items()
             if not (OUT / n).exists() or (OUT / n).read_text() != text]
    stale += [p.name for p in OUT.glob('*.json') if p.name not in files]
    if check:
        if stale:
            print('stale vectors: ' + ', '.join(sorted(stale)))
            return 1
        print('%d vector files up to date' % len(files))
        return 0
    OUT.mkdir(parents=True, exist_ok=True)
    for name, text in files.items():
        (OUT / name).write_text(text)
    print('wrote %d vector files' % len(files))
    return 0


if __name__ == '__main__':
    sys.exit(main())
