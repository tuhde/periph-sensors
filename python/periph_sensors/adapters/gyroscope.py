"""Sources for the periph gyroscope chips: angular rate. See specs/adapters.md."""

from ._base import ChipSource, DPS, Q, SI, call


class Fxas21002cSource(ChipSource):
    """FXAS21002C: angular rate."""
    _path, _driver = "gyroscope.fxas21002c", "FXAS21002CMinimal"
    _calls = (call("gyro", Q.ANGULAR_RATE, SI),)


class L3gd20hSource(ChipSource):
    """L3GD20H: angular rate."""
    _path, _driver = "gyroscope.l3gd20h", "L3GD20HMinimal"
    _calls = (call("gyro", Q.ANGULAR_RATE, SI),)


class L3g4200dSource(ChipSource):
    """L3G4200D: angular rate."""
    _path, _driver = "gyroscope.l3g4200d", "L3G4200DMinimal"
    _calls = (call("angular_rate", Q.ANGULAR_RATE, SI),)


class Itg3200Source(ChipSource):
    """ITG3200: angular rate."""
    _path, _driver = "gyroscope.itg3200", "ITG3200Minimal"
    _calls = (call("read_gyro", Q.ANGULAR_RATE, DPS),)
