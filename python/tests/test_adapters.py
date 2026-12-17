"""Adapter tests with mocked drivers and connections; imported by run.py.

The expectations are written out from specs/adapters.md and do not use the adapters' own tables.
"""

import sys

import periph_sensors as ps
from periph_sensors.adapters import _base

E = ps.ErrorCode
Q = ps.Quantity
NAN = float("nan")


class Driver:
    """Fake driver. returns maps a method name to a value, a function or an exception."""

    def __init__(self, returns, **attrs):
        self._returns = returns
        self.calls = []
        for k, v in attrs.items():
            setattr(self, k, v)

    def __getattr__(self, name):
        if name not in self._returns:
            raise AttributeError(name)

        def method(*args):
            self.calls.append((name, args))
            v = self._returns[name]
            if isinstance(v, Exception):
                raise v
            return v(*args) if callable(v) else v

        return method


def category(name):
    return getattr(__import__("periph_sensors.adapters." + name), "adapters").__dict__[name]


def source(cat, chip, returns, **kw):
    return getattr(category(cat), chip + "Source")(driver=Driver(returns), **kw)


def close(got, want):
    # Relative, and loose enough for single-precision MicroPython ports.
    if isinstance(want, tuple):
        return len(got) == len(want) and all(close(g, w) for g, w in zip(got, want))
    return abs(got - want) <= 1e-6 * abs(want)


def check(readings, expected, where):
    assert len(readings) == len(expected), (where, readings)
    for r, (q, c, v) in zip(readings, expected):
        assert (r.quantity, r.channel, r.quality, r.error) == (q, c, 0, None), (where, r)
        assert close(r.value, v), (where, r, v)


TH = [(Q.TEMPERATURE, "", 298.15), (Q.HUMIDITY_REL, "", 0.4)]
TH_DICT = {"read": {"temperature_c": 25.0, "humidity_pct": 40.0}}
TH_TUPLE = {"read": (25.0, 40.0)}
THP = {"temperature": 25.0, "humidity": 40.0, "pressure": 1000.0}
THP_OUT = TH + [(Q.PRESSURE, "", 100000.0)]
PT = [(Q.PRESSURE, "", 100000.0), (Q.TEMPERATURE, "", 298.15)]
PT_PA = {"pressure": 100000.0, "temperature": 25.0}
PT_HPA = {"pressure": 1000.0, "temperature": 25.0}
PT_READ_PA = {"read_pressure": 100000.0, "read_temperature": 25.0}
PT_DICT = {"read": {"pressure_pa": 100000.0, "temperature_c": 25.0}}
T = [(Q.TEMPERATURE, "", 298.15)]
READ_T = {"read_temperature": 25.0}
LX = [(Q.ILLUMINANCE, "", 120.0)]
SCD = {"read": {"co2_ppm": 800.0, "temperature_c": 25.0, "humidity_rh": 40.0}}
SCD_OUT = [(Q.CO2, "", 8e-4)] + TH
VIP = {"voltage": 12.0, "current": 0.5, "power": 6.0}
VIP_OUT = [(Q.VOLTAGE, "", 12.0), (Q.CURRENT, "", 0.5), (Q.POWER, "", 6.0)]
SHUNT = {"voltage": 12.0, "shunt_voltage": 0.05, "current": 0.5, "power": 6.0}
SHUNT_OUT = VIP_OUT[:1] + [(Q.VOLTAGE, "shunt", 0.05)] + VIP_OUT[1:]
ACC_G = [(Q.ACCELERATION, "", (9.80665, -19.6133, 4.903325))]
G = (1.0, -2.0, 0.5)
FIELD_UT = (20.0, -30.0, 40.0)
FIELD_OUT = [(Q.MAGNETIC_FLUX, "", (20e-6, -30e-6, 40e-6))]
V3 = (1.0, -2.0, 3.0)
ACC_SI = [(Q.ACCELERATION, "", V3)]
RATE = [(Q.ANGULAR_RATE, "", V3)]
MOTION = {"accel": V3, "gyro": V3}

# (category, chip, periph module, periph class, min_interval, driver returns, expected readings)
CHIPS = [
    ("environmental", "Aht10", "aht10", "AHT10Minimal", 1, TH_DICT, TH),
    ("environmental", "Aht20", "aht20", "AHT20Minimal", 1, TH_DICT, TH),
    ("environmental", "Aht21", "aht21", "AHT21Minimal", 1, TH_DICT, TH),
    ("environmental", "Am2315", "am2315", "AM2315Minimal", 2, TH_DICT, TH),
    ("environmental", "Am2320", "am2320", "AM2320Minimal", 2, TH_DICT, TH),
    ("environmental", "Bme280", "bme280", "BME280Minimal", 0, THP, THP_OUT),
    ("environmental", "Bme680", "bme680", "BME680Minimal", 0, THP, THP_OUT),
    ("environmental", "Bme688", "bme688", "BME688Minimal", 0, THP, THP_OUT),
    ("humidity", "Dht11", "dht11", "DHT11Minimal", 2, TH_TUPLE, TH),
    ("humidity", "Hdc1008", "hdc1008", "HDC1008Minimal", 0, TH_TUPLE, TH),
    ("humidity", "Hdc1080", "hdc1080", "HDC1080Minimal", 0, TH_TUPLE, TH),
    ("humidity", "Htu21df", "htu21df", "HTU21DFMinimal", 0, TH_TUPLE, TH),
    ("humidity", "Sht31", "sht31", "SHT31Minimal", 0, TH_TUPLE, TH),
    ("humidity", "Si7021", "si7021", "Si7021Minimal", 0, TH_TUPLE, TH),
    ("humidity", "Hs30xx", "hs30xx", "HS30xxMinimal", 0, TH_DICT, TH),
    ("humidity", "Hs40xx", "hs40xx", "HS40xxMinimal", 0, TH_DICT, TH),
    ("humidity", "Hts221", "hts221", "HTS221Minimal", 0, TH_DICT, TH),
    ("humidity", "Htu31d", "htu31d", "HTU31DMinimal", 0, TH_DICT, TH),
    ("humidity", "Shtc3", "shtc3", "SHTC3Minimal", 0, TH_DICT, TH),
    ("pressure", "Bmp085", "bmp085", "BMP085Minimal", 0, PT_PA, PT),
    ("pressure", "Bmp180", "bmp180", "BMP180Minimal", 0, PT_PA, PT),
    ("pressure", "Bmp581", "bmp581", "BMP581Minimal", 0, PT_PA, PT),
    ("pressure", "Lps22df", "lps22df", "LPS22DFMinimal", 0, PT_PA, PT),
    ("pressure", "Lps22hb", "lps22hb", "LPS22HBMinimal", 0, PT_PA, PT),
    ("pressure", "Lps33hw", "lps33hw", "LPS33HWMinimal", 0, PT_PA, PT),
    ("pressure", "Bmp280", "bmp280", "BMP280Minimal", 0, PT_HPA, PT),
    ("pressure", "Bmp384", "bmp384", "BMP384Minimal", 0, PT_HPA, PT),
    ("pressure", "Lps28dfw", "lps28dfw", "LPS28DFWMinimal", 0,
     {"read_pressure": 1000.0, "read_temperature": 25.0}, PT),
    ("pressure", "Mpl115a2", "mpl115a2", "MPL115A2Minimal", 0, PT_READ_PA, PT),
    ("pressure", "Mpl3115a2", "mpl3115a2", "MPL3115A2Minimal", 0, PT_READ_PA, PT),
    ("pressure", "Ms5607", "ms5607", "MS5607Minimal", 0, PT_DICT, PT),
    ("pressure", "Ms5611", "ms5611", "MS5611Minimal", 0, PT_DICT, PT),
    ("pressure", "Spl06", "spl06", "SPL06Minimal", 0, PT_DICT, PT),
    ("temperature", "Lm75b", "lm75b", "LM75BMinimal", 0, READ_T, T),
    ("temperature", "Mcp9808", "mcp9808", "MCP9808Minimal", 0, READ_T, T),
    ("temperature", "Stds75", "stds75", "STDS75Minimal", 0, READ_T, T),
    ("temperature", "Tmp102", "tmp102", "TMP102Minimal", 0, READ_T, T),
    ("temperature", "Tmp117", "tmp117", "TMP117Minimal", 0, READ_T, T),
    ("temperature", "Mlx90614", "mlx90614", "MLX90614Minimal", 0,
     {"read_object_temperature": 25.0}, [(Q.TEMPERATURE, "object", 298.15)]),
    ("temperature", "Mlx90632", "mlx90632", "MLX90632Minimal", 0, {"read": (30.0, 25.0)},
     [(Q.TEMPERATURE, "object", 303.15), (Q.TEMPERATURE, "ambient", 298.15)]),
    ("temperature", "Tmp007", "tmp007", "TMP007Minimal", 0,
     {"object_temperature": 30.0, "die_temperature": 25.0},
     [(Q.TEMPERATURE, "object", 303.15), (Q.TEMPERATURE, "die", 298.15)]),
    ("light", "Apds9930", "apds_9930", "APDS9930Minimal", 0, {"lux": 120.0}, LX),
    ("light", "Max44009", "max44009", "MAX44009Minimal", 0, {"lux": 120.0}, LX),
    ("light", "Bh1750", "bh1750", "BH1750Minimal", 0, {"read": 120.0}, LX),
    ("light", "Tsl2591", "tsl2591", "TSL2591Minimal", 0, {"read": 120.0}, LX),
    ("light", "Tsl2561", "tsl2561", "TSL2561Minimal", 0, {"read_lux": 120.0}, LX),
    ("light", "Veml7700", "veml7700", "VEML7700Minimal", 0, {"read_lux": 120.0}, LX),
    ("light", "Vcnl4040", "vcnl4040", "VCNL4040Minimal", 0, {"read_lux": 120.0}, LX),
    ("light", "Vcnl4200", "vcnl4200", "VCNL4200Minimal", 0, {"read_lux": 120.0}, LX),
    ("light", "Veml6070", "veml6070", "VEML6070Full", 0, {"read_irradiance": lambda r: 1.5},
     [(Q.IRRADIANCE, "uva", 1.5)]),
    ("light", "Veml6075", "veml6075", "VEML6075Full", 0,
     {"read_uva_irradiance": 1.5, "read_uvb_irradiance": 0.25},
     [(Q.IRRADIANCE, "uva", 1.5), (Q.IRRADIANCE, "uvb", 0.25)]),
    ("gas", "Ccs811", "ccs811", "CCS811Minimal", 1, {"read": {"eco2_ppm": 600, "tvoc_ppb": 50}},
     [(Q.CO2, "equivalent", 6e-4), (Q.TVOC, "", 5e-8)]),
    ("gas", "Ens160", "ens160", "ENS160Minimal", 1,
     {"status": 0, "read_air_quality": {"eco2_ppm": 600.0, "tvoc_ppb": 50.0}},
     [(Q.CO2, "equivalent", 6e-4), (Q.TVOC, "", 5e-8)]),
    ("gas", "Sgp30", "sgp30", "SGP30Minimal", 1, {"read": {"co2eq_ppm": 600, "tvoc_ppb": 50}},
     [(Q.CO2, "equivalent", 6e-4), (Q.TVOC, "", 5e-8)]),
    ("gas", "Rrh46410", "rrh46410", "RRH46410Minimal", 3,
     {"read": {"eco2_ppm": 600, "tvoc_mg_m3": 0.3, "warmed_up": True}},
     [(Q.CO2, "equivalent", 6e-4), (Q.TVOC_MASS, "", 3e-7)]),
    ("gas", "Rrh62000", "rrh62000", "RRH62000Minimal", 1,
     {"read": {"pm1_ug_m3": 3.0, "pm2_5_ug_m3": 5.0, "pm10_ug_m3": 9.0, "tvoc": 250.0,
               "eco2_ppm": 600, "temperature_c": 25.0, "humidity_rh": 40.0}},
     [(Q.PM_MASS, "pm1", 3e-9), (Q.PM_MASS, "pm2_5", 5e-9), (Q.PM_MASS, "pm10", 9e-9),
      (Q.TVOC_MASS, "", 2.5e-7), (Q.CO2, "equivalent", 6e-4)] + TH),
    ("gas", "Scd30", "scd30", "SCD30Minimal", 2, SCD, SCD_OUT),
    ("gas", "Scd40", "scd40", "SCD40Minimal", 5, SCD, SCD_OUT),
    ("gas", "Scd41", "scd41", "SCD41Minimal", 5, SCD, SCD_OUT),
    ("gas", "Sps30", "sps30", "SPS30Minimal", 1,
     {"read": {"pm1_0": 3.0, "pm2_5": 5.0, "pm4_0": 7.0, "pm10": 9.0}},
     [(Q.PM_MASS, "pm1", 3e-9), (Q.PM_MASS, "pm2_5", 5e-9), (Q.PM_MASS, "pm4", 7e-9),
      (Q.PM_MASS, "pm10", 9e-9)]),
    ("power", "Ina219", "ina219", "INA219Minimal", 0, SHUNT, SHUNT_OUT),
    ("power", "Ina226", "ina226", "INA226Minimal", 0, SHUNT, SHUNT_OUT),
    ("power", "Ina260", "ina260", "INA260Minimal", 0, VIP, VIP_OUT),
    ("power", "Ltc4151", "ltc4151", "LTC4151Minimal", 0, VIP, VIP_OUT),
    ("power", "Ina3221", "ina3221", "INA3221Minimal", 0,
     {"voltage": lambda n: 10.0 + n, "current": lambda n: 0.1 * n, "power": lambda n: 2.0 * n},
     [x for n in (1, 2, 3) for x in ((Q.VOLTAGE, "ch%d" % n, 10.0 + n),
                                     (Q.CURRENT, "ch%d" % n, 0.1 * n),
                                     (Q.POWER, "ch%d" % n, 2.0 * n))]),
    ("power", "Ade7953", "ade7953", "ADE7953Minimal", 0,
     {"voltage": 230.0, "current": 2.0, "active_power": 450.0, "active_energy": 0.5},
     [(Q.VOLTAGE, "", 230.0), (Q.CURRENT, "", 2.0), (Q.POWER, "", 450.0),
      (Q.ENERGY, "", 1800.0)]),
    ("power", "Lm25066", "lm25066", "LM25066Minimal", 0,
     {"voltage_in": 12.0, "voltage_out": 11.8, "current": 0.5, "power": 6.0, "temperature": 25.0},
     [(Q.VOLTAGE, "", 12.0), (Q.VOLTAGE, "out", 11.8), (Q.CURRENT, "", 0.5), (Q.POWER, "", 6.0),
      (Q.TEMPERATURE, "internal", 298.15)]),
    ("power", "Axp2101", "axp2101", "AXP2101Minimal", 0,
     {"battery_voltage": 3.9, "battery_percent": 80},
     [(Q.VOLTAGE, "", 3.9), (Q.CHARGE_STATE, "", 0.8)]),
    ("power", "Lc709203f", "lc709203f", "LC709203FMinimal", 0,
     {"voltage": 3.9, "percent": 80.0, "temperature": 25.0},
     [(Q.VOLTAGE, "", 3.9), (Q.CHARGE_STATE, "", 0.8), (Q.TEMPERATURE, "cell", 298.15)]),
    ("power", "Max17048", "max17048", "MAX17048Minimal", 0, {"voltage": 3.9, "percent": 80.0},
     [(Q.VOLTAGE, "", 3.9), (Q.CHARGE_STATE, "", 0.8)]),
    ("accelerometer", "Adxl345", "adxl345", "ADXL345Minimal", 0, {"read": G}, ACC_G),
    ("accelerometer", "Adxl362", "adxl362", "ADXL362Minimal", 0, {"read": G}, ACC_G),
    ("accelerometer", "Bma150", "bma150", "BMA150Minimal", 0, {"read": G}, ACC_G),
    ("accelerometer", "Bma180", "bma180", "BMA180Minimal", 0, {"read": G}, ACC_G),
    ("accelerometer", "Lis3dh", "lis3dh", "LIS3DHMinimal", 0, {"read": G}, ACC_G),
    ("accelerometer", "Mma8451q", "mma8451q", "MMA8451QMinimal", 0, {"read": G}, ACC_G),
    ("accelerometer", "Fxos8700", "fxos8700", "FXOS8700Minimal", 0,
     {"read_accel": G, "read_mag": FIELD_UT}, ACC_G + FIELD_OUT),
    ("accelerometer", "Lsm303", "lsm303", "LSM303Minimal", 0,
     {"read_acceleration": G, "read_magnetic": FIELD_UT}, ACC_G + FIELD_OUT),
    ("gyroscope", "Fxas21002c", "fxas21002c", "FXAS21002CMinimal", 0, {"gyro": V3}, RATE),
    ("gyroscope", "L3gd20h", "l3gd20h", "L3GD20HMinimal", 0, {"gyro": V3}, RATE),
    ("gyroscope", "L3g4200d", "l3g4200d", "L3G4200DMinimal", 0, {"angular_rate": V3}, RATE),
    ("gyroscope", "Itg3200", "itg3200", "ITG3200Minimal", 0, {"read_gyro": (180.0, -90.0, 45.0)},
     [(Q.ANGULAR_RATE, "", (3.14159265, -1.570796327, 0.7853981634))]),
    ("magnetometer", "Ak8975", "ak8975", "AK8975Minimal", 0, {"read_field": FIELD_UT}, FIELD_OUT),
    ("magnetometer", "Ist8310", "ist8310", "IST8310Minimal", 0, {"read_field": FIELD_UT}, FIELD_OUT),
    ("magnetometer", "Mag3110", "mag3110", "MAG3110Minimal", 0, {"read_field": FIELD_UT}, FIELD_OUT),
    ("magnetometer", "Hmc5883l", "hmc5883l", "HMC5883LMinimal", 0,
     {"magnetic_field": (20e-6, -30e-6, 40e-6)}, FIELD_OUT),
    ("imu", "Icm20948", "icm20948", "ICM20948Minimal", 0, MOTION, ACC_SI + RATE),
    ("imu", "Lsm6dsl", "lsm6dsl", "LSM6DSLMinimal", 0, MOTION, ACC_SI + RATE),
    ("imu", "Mpu6050", "mpu6050", "MPU6050Minimal", 0, MOTION, ACC_SI + RATE),
    ("imu", "Mpu9250", "mpu9250", "MPU9250Minimal", 0, MOTION, ACC_SI + RATE),
    ("imu", "Mpu9255", "mpu9255", "MPU9255Minimal", 0, MOTION, ACC_SI + RATE),
    ("imu", "Qmi8658a", "qmi8658a", "QMI8658AMinimal", 0, MOTION, ACC_SI + RATE),
    ("imu", "Bno055", "bno055", "BNO055Full", 0, {"acceleration": V3, "magnetic_field": FIELD_UT},
     ACC_SI + FIELD_OUT),
    ("tof", "Vl53l0x", "vl53l0x", "VL53L0XMinimal", 0, {"distance": 750, "range_valid": True},
     [(Q.DISTANCE, "", 0.75)]),
    ("tof", "Vl53l1x", "vl53l1x", "VL53L1XMinimal", 0, {"distance": 750, "range_valid": True},
     [(Q.DISTANCE, "", 0.75)]),
    ("tof", "Vl6180x", "vl6180x", "VL6180XMinimal", 0, {"read_range": 75},
     [(Q.DISTANCE, "", 0.075)]),
]


def test_adapter_table():
    for cat, chip, _, _, interval, returns, expected in CHIPS:
        clock = [0]
        s = source(cat, chip, returns, clock=lambda: clock[0])
        assert s.min_interval() == interval, chip
        assert s.quantities() == [(q, c) for q, c, _ in expected], chip
        if chip == "Sgp30":
            clock[0] = 15000
        check(s.read(), expected, chip)


def test_adapter_construction():
    seen = []
    saved = _base._load

    def load(path, name):
        def construct(connection, **kwargs):
            seen.append((path, name, connection, kwargs))
            return Driver({})

        return construct

    conn, second = object(), object()
    _base._load = load
    try:
        for cat, chip, module, cls, _, _, _ in CHIPS:
            del seen[:]
            getattr(category(cat), chip + "Source")(conn, some_arg=second)
            assert seen == [(cat + "." + module, cls, conn, {"some_arg": second})], (chip, seen)
    finally:
        _base._load = saved


def test_adapter_arguments():
    cls = category("power").Ina219Source
    for args, kwargs in (((), {}), ((object(),), {"driver": Driver({})}),
                         ((), {"driver": Driver({}), "r_shunt": 0.1})):
        try:
            cls(*args, **kwargs)
        except ValueError:
            continue
        raise AssertionError((args, kwargs))


def test_adapter_construction_error_raises():
    saved = _base._load

    def load(path, name):
        def construct(connection):
            raise OSError(19)

        return construct

    _base._load = load
    try:
        category("humidity").Sht31Source(object())
    except OSError:
        pass
    else:
        raise AssertionError("expected OSError")
    finally:
        _base._load = saved


def test_adapter_import_loads_no_drivers():
    for cat in set(c[0] for c in CHIPS):
        category(cat)
    assert not [m for m in sys.modules if m == "periph" or m.startswith("periph.")]


def test_adapter_driver_failure():
    for exc, code in ((ValueError("crc"), E.BUS), (RuntimeError(), E.BUS),
                      (OSError(ps.errors.ETIMEDOUT), E.TIMEOUT),
                      (NotImplementedError(), E.NOT_SUPPORTED)):
        rs = source("environmental", "Bme280",
                    {"temperature": 25.0, "humidity": 40.0, "pressure": exc}).read()
        assert [(r.quality, r.error) for r in rs] == [(3, code)] * 3, rs


def test_adapter_none_and_nan_are_range():
    for v in (None, NAN):
        r = source("light", "Bh1750", {"read": v}).read()[0]
        assert (r.quality, r.error) == (3, E.RANGE) and r.value != r.value
    for v in ((1e-6, None, 1e-6), (None, None, None), (1e-6, 1e-6, NAN)):
        r = source("magnetometer", "Hmc5883l", {"magnetic_field": v}).read()[0]
        assert r.error is E.RANGE and len(r.value) == 3


def test_adapter_one_measurement_per_interval():
    now = [0]
    s = source("environmental", "Aht20", TH_DICT, clock=lambda: now[0])
    a = s.channel(Q.TEMPERATURE).read()
    now[0] = 999
    b = s.channel(Q.HUMIDITY_REL).read()
    assert len(s.driver.calls) == 1 and a.t_ms == b.t_ms == 0
    now[0] = 1000
    s.read()
    assert len(s.driver.calls) == 2


def test_adapter_veml6070_rset():
    s = source("light", "Veml6070", {"read_irradiance": lambda r: 1.5}, rset_kohm=270)
    s.read()
    assert s.driver.calls == [("read_irradiance", (270,))]


def test_adapter_ade7953_accumulates():
    steps = [0.5, 0.25, 1.0]
    returns = {"voltage": 230.0, "current": 2.0, "active_power": 450.0,
               "active_energy": lambda: steps.pop(0)}
    s = source("power", "Ade7953", returns)
    assert [s.read()[3].value for _ in range(2)] == [1800.0, 2700.0]
    returns["current"] = OSError(5)
    assert s.read()[3].error is E.BUS and steps == [1.0]
    returns["current"] = 2.0
    assert s.read()[3].value == 6300.0


def ens160(statuses, result):
    seq = list(statuses)
    return source("gas", "Ens160",
                  {"status": lambda: seq.pop(0), "read_air_quality": result}).read()


def test_adapter_ens160_status():
    data = {"eco2_ppm": 600.0, "tvoc_ppb": 50.0}
    for s in (1, 2):
        assert [r.quality for r in ens160([0, s], data)] == [1, 1]
        rs = ens160([s, s], RuntimeError("not valid"))
        assert [r.error for r in rs] == [E.NOT_READY] * 2
    assert [r.error for r in ens160([3], data)] == [E.NOT_READY] * 2
    assert [r.error for r in ens160([0, 3], data)] == [E.NOT_READY] * 2
    assert [r.error for r in ens160([0, 0], OSError(5))] == [E.BUS] * 2


def test_adapter_sgp30_warmup():
    now = [500]
    s = source("gas", "Sgp30", {"read": {"co2eq_ppm": 400, "tvoc_ppb": 0}}, clock=lambda: now[0])
    for t, q in ((500, 1), (14499, 1), (15500, 0), (16500, 0)):
        now[0] = t
        assert [r.quality for r in s.read()] == [q, q], t


def test_adapter_rrh46410_warmup():
    s = source("gas", "Rrh46410", {"read": {"eco2_ppm": 600, "tvoc_mg_m3": 0.3,
                                            "warmed_up": False}})
    assert [r.quality for r in s.read()] == [1, 1]


def test_adapter_tof_invalid_range():
    for chip in ("Vl53l0x", "Vl53l1x"):
        r = source("tof", chip, {"distance": 8190, "range_valid": False}).read()[0]
        assert (r.quality, r.error) == (3, E.RANGE) and r.value != r.value


def test_adapter_imu_magnetometer():
    returns = {"accel": V3, "gyro": V3, "mag": FIELD_UT}
    for chip in ("Icm20948", "Mpu9250", "Mpu9255"):
        cls = getattr(category("imu"), chip + "Source")
        check(cls(driver=Driver(returns, _mag_enabled=True)).read(),
              ACC_SI + RATE + FIELD_OUT, chip)
        check(cls(driver=Driver(returns, _mag_enabled=False)).read(), ACC_SI + RATE, chip)


def test_adapter_mlx90640():
    frame = [25.0] * 768
    frame[5] = NAN
    s = source("temperature", "Mlx90640", {"read_frame": frame, "read_ambient": 30.0})
    img = s.channel(Q.TEMPERATURE, "object")
    assert isinstance(img, ps.ImageSource) and (img.width(), img.height()) == (32, 24)
    r = img.read()
    assert r.quality == 0 and len(r.value) == 768
    assert close(r.value[0], 298.15) and r.value[5] != r.value[5]
    assert frame[0] == 25.0  # the driver's list is not modified
    assert close(s.channel(Q.TEMPERATURE, "ambient").read().value, 303.15)


def test_adapter_redundant_across_chips():
    r = ps.RedundantSensor([
        source("environmental", "Bme280", THP).channel(Q.TEMPERATURE),
        source("humidity", "Sht31", TH_TUPLE).channel(Q.TEMPERATURE),
        source("environmental", "Aht20", {"read": OSError(5)}).channel(Q.TEMPERATURE),
    ], fail_after=1)
    assert close(r.read().value, 298.15)
    assert [h["state"] for h in r.health()] == ["OK", "OK", "EXCLUDED"]


def test_adapter_manifests():
    # Every category manifest plus its dependencies must contain what its module imports.
    import json

    root = __file__.rsplit("/", 1)[0] + "/.." if "/" in __file__ else ".."

    def files(name):
        with open(root + "/" + name) as f:
            m = json.load(f)
        out = [u[0] for u in m["urls"]]
        for url, _ in m.get("deps", ()):
            out += files(url.rsplit("/", 1)[1])
        return out

    for cat in set(c[0] for c in CHIPS):
        have = files("periph_sensors_%s.json" % cat)
        assert "periph_sensors/adapters/%s.py" % cat in have, cat
        assert "periph_sensors/adapters/_base.py" in have, cat
        assert "periph_sensors/source.py" in have, cat
        if cat in ("temperature", "accelerometer", "gyroscope", "magnetometer", "imu"):
            assert "periph_sensors/_source_full.py" in have, cat
