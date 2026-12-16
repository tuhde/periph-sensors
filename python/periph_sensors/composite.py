"""Minimal-stage composite: Poller. See specs/composite.md."""

import math
import time

from .model import ticks_add, ticks_diff, ticks_ms

try:
    _sleep_ms = time.sleep_ms
except AttributeError:
    def _sleep_ms(ms):
        time.sleep(ms / 1000)


def _period_ms(seconds):
    ms = 1000 * seconds
    # ceil, but not pushed up a whole ms by binary rounding (1000 * 1.001 is not 1001.0)
    return max(1, math.ceil(ms - ms * 1e-6))


class Poller:
    """Iterate over the readings of a source at a fixed, drift-free period.

    Args:
        source: a Sensor (all its readings are yielded per slot) or a ScalarSource.
        period_s: period in seconds, > 0; raised to source.min_interval() if shorter.
        clock: callable returning ms in the domain of ticks_ms().
        sleep: callable blocking for an integer number of ms.
    """

    def __init__(self, source, period_s, clock=ticks_ms, sleep=_sleep_ms):
        if not period_s > 0:
            raise ValueError("period_s must be > 0")
        self._source = source
        self._clock = clock
        self._sleep = sleep
        self._p = _period_ms(max(period_s, source.min_interval()))
        self._due = None
        self._pending = []

    def __iter__(self):
        return self

    def __next__(self):
        while not self._pending:
            self._wait()
            r = self._source.read()
            self._pending = r if isinstance(r, list) else [r]
        return self._pending.pop(0)

    def _wait(self):
        if self._due is None:
            self._due = self._clock()
            return
        p = self._p
        self._due = ticks_add(self._due, p)
        late = ticks_diff(self._clock(), self._due)
        if late < 0:
            self._sleep(-late)
        elif late >= p:
            self._due = ticks_add(self._due, (late // p) * p)
