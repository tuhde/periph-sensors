"""Sources for the periph accelerometer chips. See specs/adapters.md."""

from ._base import ChipSource, G, Q, UT, call

_READ = (call("read", Q.ACCELERATION, G),)


class Adxl345Source(ChipSource):
    """ADXL345: acceleration."""
    _path, _driver, _calls = "accelerometer.adxl345", "ADXL345Minimal", _READ


class Adxl362Source(ChipSource):
    """ADXL362: acceleration."""
    _path, _driver, _calls = "accelerometer.adxl362", "ADXL362Minimal", _READ


class Bma150Source(ChipSource):
    """BMA150: acceleration."""
    _path, _driver, _calls = "accelerometer.bma150", "BMA150Minimal", _READ


class Bma180Source(ChipSource):
    """BMA180: acceleration."""
    _path, _driver, _calls = "accelerometer.bma180", "BMA180Minimal", _READ


class Lis3dhSource(ChipSource):
    """LIS3DH: acceleration."""
    _path, _driver, _calls = "accelerometer.lis3dh", "LIS3DHMinimal", _READ


class Mma8451qSource(ChipSource):
    """MMA8451Q: acceleration."""
    _path, _driver, _calls = "accelerometer.mma8451q", "MMA8451QMinimal", _READ


class Fxos8700Source(ChipSource):
    """FXOS8700: acceleration, magnetic flux density."""
    _path, _driver = "accelerometer.fxos8700", "FXOS8700Minimal"
    _calls = (call("read_accel", Q.ACCELERATION, G), call("read_mag", Q.MAGNETIC_FLUX, UT))


class Lsm303Source(ChipSource):
    """LSM303: acceleration, magnetic flux density.

    The connection is the accelerometer's; pass the second one as mag_connection=.
    """
    _path, _driver = "accelerometer.lsm303", "LSM303Minimal"
    _calls = (call("read_acceleration", Q.ACCELERATION, G),
              call("read_magnetic", Q.MAGNETIC_FLUX, UT))
