"""Full-stage filters, including rate changers and fixed-point variants. See specs/filters.md."""

from .filters import Filter, Median
from .model import Quality, Reading, ticks_add, ticks_diff
from .errors import ErrorCode
from .source import ScalarSource


def _check_int(name, value, low):
    if not isinstance(value, int) or value < low:
        raise ValueError("%s must be an integer >= %d" % (name, low))


class _Windowed(Filter):
    """Base of filters over a preallocated ring buffer of the last n samples."""

    def __init__(self, n):
        _check_int("n", n, 1)
        self._n = n
        self._ring = [0] * n
        self.reset()

    def _push(self, x):
        self._ring[self._pos] = x
        self._pos = (self._pos + 1) % self._n
        if self._count < self._n:
            self._count += 1

    def reset(self):
        self._pos = 0
        self._count = 0
        self.suspect = False


class Mean(_Windowed):
    """Arithmetic mean of the last n samples."""

    def _step(self, x, t_ms):
        self._push(x)
        return sum(self._ring[:self._count]) / self._count


class TrimmedMean(_Windowed):
    """Mean of the last n samples without the k lowest and k highest.

    While the window holds 2k samples or fewer, the output is the median.
    """

    def __init__(self, n, k):
        _check_int("k", k, 0)
        self._k = k
        _Windowed.__init__(self, n)

    def _step(self, x, t_ms):
        self._push(x)
        w = sorted(self._ring[:self._count])
        c, k = self._count, self._k
        if c <= 2 * k:
            return w[c // 2] if c % 2 else (w[c // 2 - 1] + w[c // 2]) / 2
        return sum(w[k:c - k]) / (c - 2 * k)


class Hampel(_Windowed):
    """Replace outliers by the window median and mark them SUSPECT.

    Args:
        n: window size.
        n_sigma: threshold in estimated standard deviations.
        min_sigma: lower bound of the estimate; about one step for quantised sensors.
    """

    def __init__(self, n, n_sigma=3, min_sigma=0):
        if not n_sigma >= 0 or not min_sigma >= 0:
            raise ValueError("n_sigma and min_sigma must be >= 0")
        self._n_sigma = n_sigma
        self._min_sigma = min_sigma
        _Windowed.__init__(self, n)

    def _step(self, x, t_ms):
        self._push(x)
        w = self._ring[:self._count]
        m = _median(w)
        s = max(1.4826 * _median([abs(v - m) for v in w]), self._min_sigma)
        self.suspect = self._count >= 3 and abs(x - m) > self._n_sigma * s
        return m if self.suspect else x


def _median(values):
    w = sorted(values)
    mid = len(w) // 2
    return w[mid] if len(w) % 2 else (w[mid - 1] + w[mid]) / 2


class RateLimiter(Filter):
    """Limit how fast the output follows the input.

    Args:
        max_rate: largest change of the output per second, >= 0.
    """

    def __init__(self, max_rate):
        if not max_rate >= 0:
            raise ValueError("max_rate must be >= 0")
        self._rate = max_rate
        self.reset()

    def _limit(self, dt_ms):
        return self._rate * dt_ms / 1000

    def _step(self, x, t_ms):
        if self._y is None:
            self._y = x
        else:
            limit = self._limit(max(0, ticks_diff(t_ms, self._t)))
            self._y += max(-limit, min(limit, x - self._y))
        self._t = t_ms
        return self._y

    def reset(self):
        self._y = None
        self._t = 0


class Deadband(Filter):
    """Hold the output until the input differs from it by more than width (>= 0)."""

    def __init__(self, width):
        if not width >= 0:
            raise ValueError("width must be >= 0")
        self._width = width
        self._y = None

    def _step(self, x, t_ms):
        if self._y is None or abs(x - self._y) > self._width:
            self._y = x
        return self._y

    def reset(self):
        self._y = None


class Hysteresis(Filter):
    """Two-level switch: 1 at or above high, 0 at or below low, unchanged in between."""

    def __init__(self, low, high):
        if not low <= high:
            raise ValueError("low must be <= high")
        self._low = low
        self._high = high
        self._state = None

    def _step(self, x, t_ms):
        if x >= self._high:
            self._state = 1
        elif x <= self._low or self._state is None:
            self._state = 0
        return self._state

    def reset(self):
        self._state = None


class Stats(Filter):
    """Running statistics (Welford). The output is the input.

    Attributes: count, mean, variance (sample variance), min, max.
    """

    def __init__(self):
        self.reset()

    def _step(self, x, t_ms):
        self.count += 1
        d = x - self.mean
        self.mean += d / self.count
        self._m2 += d * (x - self.mean)
        if self.count == 1:
            self.min = self.max = x
        else:
            self.min = min(self.min, x)
            self.max = max(self.max, x)
        return x

    @property
    def variance(self):
        return self._m2 / (self.count - 1) if self.count > 1 else 0.0

    def reset(self):
        self.count = 0
        self.mean = 0.0
        self._m2 = 0.0
        self.min = None
        self.max = None


class Trend(_Windowed):
    """Least-squares slope, per second, of the last n samples."""

    def __init__(self, n):
        _check_int("n", n, 1)
        self._times = [0] * n
        _Windowed.__init__(self, n)

    def _step(self, x, t_ms):
        self._times[self._pos] = t_ms
        self._push(x)
        c = self._count
        if c < 2:
            return 0.0
        oldest = self._times[self._pos if c == self._n else 0]
        ts = [ticks_diff(t, oldest) / 1000 for t in self._times[:c]]
        xs = self._ring[:c]
        mt = sum(ts) / c
        mx = sum(xs) / c
        num = den = 0.0
        for i in range(c):
            num += (ts[i] - mt) * (xs[i] - mx)
            den += (ts[i] - mt) ** 2
        return num / den if den else 0.0


class _RateChanger(Filter):
    """Base of filters that emit zero or more samples per input.

    Subclasses implement _feed(x, t_ms, quality) and _pop(), which returns the next
    pending (t_ms, x, quality) or None. Pending outputs are produced on demand.
    """

    def update(self, x, t_ms):
        """Consume one sample; return the emitted samples as a list of (t_ms, x)."""
        out = []
        if x == x:
            self._feed(x, t_ms, Quality.OK)
            o = self._pop()
            while o is not None:
                out.append((o[0], o[1]))
                o = self._pop()
        return out

    def filter(self, source):
        return _RateChanged(self, source)


class _RateChanged(ScalarSource):
    def __init__(self, filt, source):
        self._filter = filt
        self._source = source
        self._t_ms = None
        self._out = None

    def quantities(self):
        return self._source.quantities()

    def read(self):
        o = self._filter._pop()
        if o is None:
            r = self._source.read()
            if (self._out is not None and r.t_ms == self._t_ms
                    and self._source.min_interval() > 0):
                return self._out
            self._t_ms = r.t_ms
            if r.quality == Quality.ERROR:
                self._out = r
                return r
            if r.value == r.value:
                self._filter._feed(r.value, r.t_ms, r.quality)
                o = self._filter._pop()
            if o is None:
                q, c = self.quantities()[0]
                self._out = Reading(float("nan"), q, r.t_ms, c, Quality.ERROR,
                                    error=ErrorCode.NOT_READY)
                return self._out
        q, c = self.quantities()[0]
        self._out = Reading(o[1], q, o[0], c, o[2])
        return self._out

    def trigger(self):
        self._source.trigger()

    def is_ready(self):
        return self._source.is_ready()

    def min_interval(self):
        return self._source.min_interval()

    def close(self):
        self._source.close()


class Decimate(_RateChanger):
    """Emit the mean of every m samples, stamped with the time of the newest."""

    def __init__(self, m):
        _check_int("m", m, 1)
        self._m = m
        self.reset()

    def _feed(self, x, t_ms, quality):
        self._sum += x
        self._count += 1
        self._quality = max(self._quality, quality)
        if self._count == self._m:
            self._ready = (t_ms, self._sum / self._m, self._quality)
            self._sum = 0.0
            self._count = 0
            self._quality = Quality.OK

    def _pop(self):
        o = self._ready
        self._ready = None
        return o

    def reset(self):
        self._sum = 0.0
        self._count = 0
        self._quality = Quality.OK
        self._ready = None


class Resample(_RateChanger):
    """Linear interpolation onto a fixed grid that starts at the first sample.

    Args:
        period_ms: grid spacing, integer >= 1.
    """

    def __init__(self, period_ms):
        _check_int("period_ms", period_ms, 1)
        self._period = period_ms
        self.reset()

    def _feed(self, x, t_ms, quality):
        if self._cur is None:
            self._first = True
            self._due = ticks_add(t_ms, self._period)
        self._prev = self._cur
        self._cur = (t_ms, x, quality)

    def _pop(self):
        if self._first:
            self._first = False
            return self._cur
        if self._prev is None or ticks_diff(self._due, self._cur[0]) > 0:
            return None
        t0, x0, q0 = self._prev
        t1, x1, q1 = self._cur
        t = self._due
        span = ticks_diff(t1, t0)
        y = x1 if span == 0 else x0 + (x1 - x0) * ticks_diff(t, t0) / span
        self._due = ticks_add(t, self._period)
        return (t, y, max(q0, q1))

    def reset(self):
        self._first = False
        self._due = 0
        self._prev = None
        self._cur = None


class EmaFixed(Filter):
    """Integer EMA. alpha_q15 is alpha in Q15, 1..32768."""

    def __init__(self, alpha_q15):
        _check_int("alpha_q15", alpha_q15, 1)
        if alpha_q15 > 32768:
            raise ValueError("alpha_q15 must be <= 32768")
        self._alpha = alpha_q15
        self._s = None

    def _step(self, x, t_ms):
        if self._s is None:
            self._s = x << 15
        else:
            self._s += (self._alpha * ((x << 15) - self._s)) >> 15
        return (self._s + 16384) >> 15

    def reset(self):
        self._s = None


class MeanFixed(_Windowed):
    """Integer mean of the last n samples, halves rounded up."""

    def _step(self, x, t_ms):
        self._push(x)
        c = self._count
        return (2 * sum(self._ring[:c]) + c) // (2 * c)


class MedianFixed(_Windowed):
    """Integer median of the last n samples; an even count rounds the middle mean half up."""

    def _step(self, x, t_ms):
        self._push(x)
        w = sorted(self._ring[:self._count])
        mid = self._count // 2
        return w[mid] if self._count % 2 else (w[mid - 1] + w[mid] + 1) // 2


class RateLimiterFixed(RateLimiter):
    """Integer rate limiter. max_rate is in sample units per second."""

    def __init__(self, max_rate):
        _check_int("max_rate", max_rate, 0)
        RateLimiter.__init__(self, max_rate)

    def _limit(self, dt_ms):
        return self._rate * dt_ms // 1000


class DeadbandFixed(Deadband):
    """Integer deadband."""

    def __init__(self, width):
        _check_int("width", width, 0)
        Deadband.__init__(self, width)
