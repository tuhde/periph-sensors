"""Sources for the periph time-of-flight chips: distance. See specs/adapters.md."""

from ..errors import ErrorCode
from ._base import ChipSource, MM, Q, call, error_reading


class _Checked(ChipSource):
    _calls = (call("distance", Q.DISTANCE, MM),)

    def _measure(self, t_ms):
        readings = ChipSource._measure(self, t_ms)
        if not self.driver.range_valid():
            return [error_reading(Q.DISTANCE, "", t_ms, ErrorCode.RANGE)]
        return readings


class Vl53l0xSource(_Checked):
    """VL53L0X: distance. A measurement the driver flags as invalid gives ERROR / RANGE."""
    _path, _driver = "tof.vl53l0x", "VL53L0XMinimal"


class Vl53l1xSource(_Checked):
    """VL53L1X: distance. A measurement the driver flags as invalid gives ERROR / RANGE."""
    _path, _driver = "tof.vl53l1x", "VL53L1XMinimal"


class Vl6180xSource(ChipSource):
    """VL6180X: distance."""
    _path, _driver = "tof.vl6180x", "VL6180XMinimal"
    _calls = (call("read_range", Q.DISTANCE, MM),)
