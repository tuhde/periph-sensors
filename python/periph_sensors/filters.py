"""Filter base class and the Minimal-stage filters, Ema and Median. See specs/filters.md."""

from .model import Quality, Reading
from .source import ScalarSource


class Filter:
    """Base class of single-output filters.

    Subclasses implement _step(x, t_ms) and reset(). A filter is callable:
    f(source) is f.filter(source). A subclass sets suspect to True when the output
    of the last update() must be marked SUSPECT.
    """

    suspect = False

    def update(self, x, t_ms):
        """Consume one sample and return the output. NaN returns NaN, state untouched."""
        if x != x:
            return x
        return self._step(x, t_ms)

    def _step(self, x, t_ms):
        raise NotImplementedError

    def reset(self):
        """Return to the initial state."""
        raise NotImplementedError

    def filter(self, source):
        """Wrap a ScalarSource; the result is again a ScalarSource."""
        return _Filtered(self, source)

    def __call__(self, source):
        return self.filter(source)


class _Filtered(ScalarSource):
    def __init__(self, filt, source):
        self._filter = filt
        self._source = source
        self._t_ms = None
        self._out = None

    def quantities(self):
        return self._source.quantities()

    def read(self):
        r = self._source.read()
        # A rate-limited source repeats its previous Reading until min_interval()
        # has passed, recognisable by its t_ms. That is not a new sample.
        if self._out is not None and r.t_ms == self._t_ms and self._source.min_interval() > 0:
            return self._out
        if r.quality == Quality.ERROR:
            out = r
        else:
            y = self._filter.update(r.value, r.t_ms)
            q = r.quality
            if self._filter.suspect and y == y:
                q = max(q, Quality.SUSPECT)
            out = Reading(y, r.quantity, r.t_ms, r.channel, q, r.t_wall, r.uncertainty, r.error)
        self._t_ms = r.t_ms
        self._out = out
        return out

    def trigger(self):
        self._source.trigger()

    def is_ready(self):
        return self._source.is_ready()

    def min_interval(self):
        return self._source.min_interval()

    def close(self):
        self._source.close()


class Ema(Filter):
    """Exponential moving average: y0 = x0, then y = y + alpha * (x - y).

    Args:
        alpha: smoothing factor, 0 < alpha <= 1.
    """

    def __init__(self, alpha):
        if not 0 < alpha <= 1:
            raise ValueError("alpha must be in (0, 1]")
        self._alpha = alpha
        self._y = None

    def _step(self, x, t_ms):
        if self._y is None:
            self._y = x
        else:
            self._y = self._y + self._alpha * (x - self._y)
        return self._y

    def reset(self):
        self._y = None


class Median(Filter):
    """Median of the last n samples (of the samples available while fewer have arrived).

    Args:
        n: window size, integer >= 1. An even count gives the mean of the two middle values.
    """

    def __init__(self, n):
        if not isinstance(n, int) or n < 1:
            raise ValueError("n must be an integer >= 1")
        self._n = n
        self._ring = [0.0] * n
        self.reset()

    def _step(self, x, t_ms):
        self._ring[self._pos] = x
        self._pos = (self._pos + 1) % self._n
        if self._count < self._n:
            self._count += 1
        w = sorted(self._ring[:self._count])
        mid = self._count // 2
        if self._count % 2:
            return w[mid]
        return (w[mid - 1] + w[mid]) / 2

    def reset(self):
        self._pos = 0
        self._count = 0
