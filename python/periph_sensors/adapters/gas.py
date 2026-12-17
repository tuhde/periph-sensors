"""Sources for the periph gas chips. See specs/adapters.md."""

from ..errors import ErrorCode
from ..model import Quality, ticks_diff, ticks_ms
from ._base import C, ChipSource, MGM3, PCT, PPB, PPM, Q, UGM3, error_reading


def _read(*outputs):
    return (("read", (), outputs),)


def _eco2(key):
    return (key, Q.CO2, "equivalent", PPM)


_SCD = _read(("co2_ppm", Q.CO2, "", PPM), ("temperature_c", Q.TEMPERATURE, "", C),
             ("humidity_rh", Q.HUMIDITY_REL, "", PCT))


class Ccs811Source(ChipSource):
    """CCS811: equivalent CO2, TVOC."""
    _path, _driver, _interval = "gas.ccs811", "CCS811Minimal", 1.0
    _calls = _read(_eco2("eco2_ppm"), ("tvoc_ppb", Q.TVOC, "", PPB))


class Ens160Source(ChipSource):
    """ENS160: equivalent CO2, TVOC.

    Validity 1 and 2 (warm-up, initial start-up) mark values SUSPECT; 3 gives NOT_READY.
    periph's read_air_quality() raises while the validity is not 0, so during those
    phases there is normally no value to mark and the readings are NOT_READY.
    """

    _path, _driver, _interval = "gas.ens160", "ENS160Minimal", 1.0
    _calls = (("read_air_quality", (), (_eco2("eco2_ppm"), ("tvoc_ppb", Q.TVOC, "", PPB))),)

    def _not_ready(self, t_ms):
        return [error_reading(q, c, t_ms, ErrorCode.NOT_READY) for q, c in self.quantities()]

    def _measure(self, t_ms):
        if self.driver.status() == 3:
            return self._not_ready(t_ms)
        try:
            readings = ChipSource._measure(self, t_ms)
        except Exception:
            if self.driver.status() != 0:
                return self._not_ready(t_ms)
            raise
        status = self.driver.status()
        if status == 3:
            return self._not_ready(t_ms)
        if status:
            for r in readings:
                if r.quality == Quality.OK:
                    r.quality = Quality.SUSPECT
        return readings


class Sgp30Source(ChipSource):
    """SGP30: equivalent CO2, TVOC. SUSPECT for the first 15 s after construction.

    The chip's baseline algorithm requires a read() every 1 s.
    """

    _path, _driver, _interval = "gas.sgp30", "SGP30Minimal", 1.0
    _calls = _read(_eco2("co2eq_ppm"), ("tvoc_ppb", Q.TVOC, "", PPB))

    def __init__(self, connection=None, driver=None, clock=ticks_ms, **driver_args):
        ChipSource.__init__(self, connection, driver, clock, **driver_args)
        self._start = clock()
        self._warm = False

    def _measure(self, t_ms):
        readings = ChipSource._measure(self, t_ms)
        # Latched: the age is not evaluated again, so a wrapping clock cannot undo it.
        if not self._warm:
            self._warm = ticks_diff(t_ms, self._start) >= 15000
        if not self._warm:
            for r in readings:
                if r.quality == Quality.OK:
                    r.quality = Quality.SUSPECT
        return readings


class Rrh46410Source(ChipSource):
    """RRH46410: equivalent CO2, TVOC mass. SUSPECT until the driver reports warmed_up."""

    _path, _driver, _interval = "gas.rrh46410", "RRH46410Minimal", 3.0
    _calls = _read(_eco2("eco2_ppm"), ("tvoc_mg_m3", Q.TVOC_MASS, "", MGM3))

    def _measure(self, t_ms):
        result = self.driver.read()
        readings = self._convert(self._calls[0][2], result, t_ms)
        if not result["warmed_up"]:
            for r in readings:
                if r.quality == Quality.OK:
                    r.quality = Quality.SUSPECT
        return readings


class Rrh62000Source(ChipSource):
    """RRH62000: PM1, PM2.5, PM10, TVOC mass, equivalent CO2, temperature, humidity."""
    _path, _driver, _interval = "gas.rrh62000", "RRH62000Minimal", 1.0
    _calls = _read(("pm1_ug_m3", Q.PM_MASS, "pm1", UGM3),
                   ("pm2_5_ug_m3", Q.PM_MASS, "pm2_5", UGM3),
                   ("pm10_ug_m3", Q.PM_MASS, "pm10", UGM3),
                   ("tvoc", Q.TVOC_MASS, "", UGM3), _eco2("eco2_ppm"),
                   ("temperature_c", Q.TEMPERATURE, "", C),
                   ("humidity_rh", Q.HUMIDITY_REL, "", PCT))


class Scd30Source(ChipSource):
    """SCD30: CO2, temperature, relative humidity."""
    _path, _driver, _calls, _interval = "gas.scd30", "SCD30Minimal", _SCD, 2.0


class Scd40Source(ChipSource):
    """SCD40: CO2, temperature, relative humidity."""
    _path, _driver, _calls, _interval = "gas.scd40", "SCD40Minimal", _SCD, 5.0


class Scd41Source(ChipSource):
    """SCD41: CO2, temperature, relative humidity."""
    _path, _driver, _calls, _interval = "gas.scd41", "SCD41Minimal", _SCD, 5.0


class Sps30Source(ChipSource):
    """SPS30: PM1, PM2.5, PM4, PM10."""
    _path, _driver, _interval = "gas.sps30", "SPS30Minimal", 1.0
    _calls = _read(("pm1_0", Q.PM_MASS, "pm1", UGM3), ("pm2_5", Q.PM_MASS, "pm2_5", UGM3),
                   ("pm4_0", Q.PM_MASS, "pm4", UGM3), ("pm10", Q.PM_MASS, "pm10", UGM3))
