"""Sources for the periph magnetometer chips: magnetic flux density. See specs/adapters.md."""

from ._base import ChipSource, Q, SI, UT, call

_FIELD = (call("read_field", Q.MAGNETIC_FLUX, UT),)


class Ak8975Source(ChipSource):
    """AK8975: magnetic flux density."""
    _path, _driver, _calls = "magnetometer.ak8975", "AK8975Minimal", _FIELD


class Ist8310Source(ChipSource):
    """IST8310: magnetic flux density."""
    _path, _driver, _calls = "magnetometer.ist8310", "IST8310Minimal", _FIELD


class Mag3110Source(ChipSource):
    """MAG3110: magnetic flux density."""
    _path, _driver, _calls = "magnetometer.mag3110", "MAG3110Minimal", _FIELD


class Hmc5883lSource(ChipSource):
    """HMC5883L: magnetic flux density. An overflowed axis gives ERROR / RANGE."""
    _path, _driver = "magnetometer.hmc5883l", "HMC5883LMinimal"
    _calls = (call("magnetic_field", Q.MAGNETIC_FLUX, SI),)
