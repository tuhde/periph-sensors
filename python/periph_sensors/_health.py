"""StuckDetector (Full stage). See specs/errors.md."""

from .model import Quality, Reading
from .source import ScalarSource


class StuckDetector:
    """Mark readings SUSPECT while the last n non-error values lie within epsilon.

    Like a filter, it is applied to a source: StuckDetector(20)(source).

    Args:
        n: number of values that must agree, integer >= 2.
        epsilon: largest spread (max - min) that still counts as stuck.
    """

    def __init__(self, n, epsilon=0):
        if not isinstance(n, int) or n < 2:
            raise ValueError("n must be an integer >= 2")
        if not epsilon >= 0:
            raise ValueError("epsilon must be >= 0")
        self._n = n
        self._epsilon = epsilon

    def filter(self, source):
        """Wrap a ScalarSource; each wrapped source has its own history."""
        return _Watched(source, self._n, self._epsilon)

    def __call__(self, source):
        return self.filter(source)


class _Watched(ScalarSource):
    def __init__(self, source, n, epsilon):
        self._source = source
        self._n = n
        self._epsilon = epsilon
        self._ring = [0.0] * n
        self._pos = 0
        self._count = 0
        self._t_ms = None
        self._out = None

    def quantities(self):
        return self._source.quantities()

    def read(self):
        r = self._source.read()
        if self._out is not None and r.t_ms == self._t_ms and self._source.min_interval() > 0:
            return self._out
        self._t_ms = r.t_ms
        out = r
        if r.quality != Quality.ERROR and r.value == r.value:
            self._ring[self._pos] = r.value
            self._pos = (self._pos + 1) % self._n
            if self._count < self._n:
                self._count += 1
            if self._count == self._n and max(self._ring) - min(self._ring) <= self._epsilon:
                out = Reading(r.value, r.quantity, r.t_ms, r.channel,
                              max(r.quality, Quality.SUSPECT), r.t_wall, r.uncertainty)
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
