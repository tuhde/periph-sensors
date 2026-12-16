"""periph-sensors: sensor abstraction and filters on top of the periph chip drivers."""

from .composite import Poller
from .errors import ErrorCode, from_exception, is_stale
from .filters import Ema, Median
from .model import (Quality, Quantity, Reading, celsius, hectopascal, kelvin, percent, ppb, ppm,
                    ticks_add, ticks_diff, ticks_ms, ug_per_m3)
from .source import MockSource, ScalarSource, Sensor

__version__ = "0.1.0"
