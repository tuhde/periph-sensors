"""periph-sensors: sensor abstraction and filters on top of the periph chip drivers."""

from .composite import Poller
from .errors import ErrorCode, from_exception, is_stale
from .filters import Ema, Median
from .model import (Quality, Quantity, Reading, celsius, hectopascal, kelvin, percent, ppb, ppm,
                    ticks_add, ticks_diff, ticks_ms, ug_per_m3)
from .source import MockSource, ScalarSource, Sensor

__version__ = "0.1.0"

# Full-stage names are imported on first use, so that Minimal programs do not pay for them.
_FULL = {
    "_filters_full": (
        "Deadband", "DeadbandFixed", "Decimate", "EmaFixed", "Hampel", "Hysteresis", "Mean",
        "MeanFixed", "MedianFixed", "RateLimiter", "RateLimiterFixed", "Resample", "Stats",
        "Trend", "TrimmedMean",
    ),
    "_composite_full": ("DerivedSensor", "RedundantSensor", "Scheduler"),
    "_health": ("StuckDetector",),
    "_source_full": ("ImageSource", "Vector3Source"),
}


def __getattr__(name):
    for module, names in _FULL.items():
        if name in names:
            return getattr(__import__(__name__ + "." + module, None, None, (name,)), name)
    raise AttributeError(name)
