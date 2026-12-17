"""Sources for the periph light chips. See specs/adapters.md."""

from ..model import ticks_ms
from ._base import ChipSource, Q, SI, call


def _lux(method):
    return (call(method, Q.ILLUMINANCE, SI),)


class Apds9930Source(ChipSource):
    """APDS-9930: illuminance."""
    _path, _driver, _calls = "light.apds_9930", "APDS9930Minimal", _lux("lux")


class Max44009Source(ChipSource):
    """MAX44009: illuminance."""
    _path, _driver, _calls = "light.max44009", "MAX44009Minimal", _lux("lux")


class Bh1750Source(ChipSource):
    """BH1750: illuminance."""
    _path, _driver, _calls = "light.bh1750", "BH1750Minimal", _lux("read")


class Tsl2591Source(ChipSource):
    """TSL2591: illuminance."""
    _path, _driver, _calls = "light.tsl2591", "TSL2591Minimal", _lux("read")


class Tsl2561Source(ChipSource):
    """TSL2561: illuminance."""
    _path, _driver, _calls = "light.tsl2561", "TSL2561Minimal", _lux("read_lux")


class Veml7700Source(ChipSource):
    """VEML7700: illuminance."""
    _path, _driver, _calls = "light.veml7700", "VEML7700Minimal", _lux("read_lux")


class Vcnl4040Source(ChipSource):
    """VCNL4040: illuminance."""
    _path, _driver, _calls = "light.vcnl4040", "VCNL4040Minimal", _lux("read_lux")


class Vcnl4200Source(ChipSource):
    """VCNL4200: illuminance."""
    _path, _driver, _calls = "light.vcnl4200", "VCNL4200Minimal", _lux("read_lux")


class Veml6070Source(ChipSource):
    """VEML6070: UVA irradiance on channel "uva". Uses the Full driver.

    Args:
        rset_kohm: the RSET resistor in kOhm, passed to the driver's read_irradiance().
        The other arguments are those of ChipSource; connection_msb is a driver argument.
    """

    _path, _driver = "light.veml6070", "VEML6070Full"

    def __init__(self, connection=None, driver=None, clock=ticks_ms, rset_kohm=300,
                 **driver_args):
        self._calls = (call("read_irradiance", Q.IRRADIANCE, SI, "uva", args=(rset_kohm,)),)
        ChipSource.__init__(self, connection, driver, clock, **driver_args)


class Veml6075Source(ChipSource):
    """VEML6075: irradiance on channels "uva" and "uvb". Uses the Full driver."""
    _path, _driver = "light.veml6075", "VEML6075Full"
    _calls = (call("read_uva_irradiance", Q.IRRADIANCE, SI, "uva"),
              call("read_uvb_irradiance", Q.IRRADIANCE, SI, "uvb"))
