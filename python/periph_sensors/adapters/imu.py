"""Sources for the periph IMU chips. See specs/adapters.md."""

from ..model import ticks_ms
from ._base import ChipSource, Q, SI, UT, call

_MOTION = (call("accel", Q.ACCELERATION, SI), call("gyro", Q.ANGULAR_RATE, SI))


class _WithOptionalMag(ChipSource):
    """Adds mag() if the source wraps a Full driver whose magnetometer is enabled."""

    _calls = _MOTION

    def __init__(self, connection=None, driver=None, clock=ticks_ms, **driver_args):
        ChipSource.__init__(self, connection, driver, clock, **driver_args)
        # periph has no public accessor for this state; enable_mag() sets the flag.
        if driver is not None and getattr(driver, "_mag_enabled", False):
            self._calls = _MOTION + (call("mag", Q.MAGNETIC_FLUX, UT),)


class Icm20948Source(_WithOptionalMag):
    """ICM20948: acceleration, angular rate; magnetic flux with an enabled Full driver=."""
    _path, _driver = "imu.icm20948", "ICM20948Minimal"


class Mpu9250Source(_WithOptionalMag):
    """MPU9250: acceleration, angular rate; magnetic flux with an enabled Full driver=."""
    _path, _driver = "imu.mpu9250", "MPU9250Minimal"


class Mpu9255Source(_WithOptionalMag):
    """MPU9255: acceleration, angular rate; magnetic flux with an enabled Full driver=."""
    _path, _driver = "imu.mpu9255", "MPU9255Minimal"


class Lsm6dslSource(ChipSource):
    """LSM6DSL: acceleration, angular rate."""
    _path, _driver, _calls = "imu.lsm6dsl", "LSM6DSLMinimal", _MOTION


class Mpu6050Source(ChipSource):
    """MPU6050: acceleration, angular rate."""
    _path, _driver, _calls = "imu.mpu6050", "MPU6050Minimal", _MOTION


class Qmi8658aSource(ChipSource):
    """QMI8658A: acceleration, angular rate."""
    _path, _driver, _calls = "imu.qmi8658a", "QMI8658AMinimal", _MOTION


class Bno055Source(ChipSource):
    """BNO055: acceleration, magnetic flux density. Uses the Full driver."""
    _path, _driver = "imu.bno055", "BNO055Full"
    _calls = (call("acceleration", Q.ACCELERATION, SI), call("magnetic_field", Q.MAGNETIC_FLUX, UT))
