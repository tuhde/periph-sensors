"""Error codes, exception mapping and stale detection. See specs/errors.md."""

from .model import ticks_diff

try:
    from errno import ETIMEDOUT
except ImportError:
    ETIMEDOUT = 110

try:
    _TIMEOUT_ERROR = TimeoutError
except NameError:  # MicroPython has no TimeoutError
    _TIMEOUT_ERROR = None


class _Code:
    def __init__(self, name):
        self.name = name

    def __repr__(self):
        return "ErrorCode." + self.name


class ErrorCode:
    """Uniform error codes. They are objects, so they never compare equal to a value."""

    NOT_READY = _Code("NOT_READY")
    TIMEOUT = _Code("TIMEOUT")
    BUS = _Code("BUS")
    RANGE = _Code("RANGE")
    NOT_SUPPORTED = _Code("NOT_SUPPORTED")


def from_exception(exc):
    """Map an exception raised by a driver's read method to an ErrorCode."""
    if _TIMEOUT_ERROR is not None and isinstance(exc, _TIMEOUT_ERROR):
        return ErrorCode.TIMEOUT
    if isinstance(exc, OSError) and exc.args and exc.args[0] == ETIMEDOUT:
        return ErrorCode.TIMEOUT
    if isinstance(exc, NotImplementedError):
        return ErrorCode.NOT_SUPPORTED
    return ErrorCode.BUS


def is_stale(reading, now_ms, stale_after_s):
    """True if the age of reading at now_ms exceeds stale_after_s seconds."""
    return ticks_diff(now_ms, reading.t_ms) > stale_after_s * 1000
