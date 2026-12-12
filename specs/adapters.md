# Adapters

One source class per chip, `<Chip>Source`, in `periph_sensors.adapters.<category>` (category
names as in `periph`).

## Construction

`Bme280Source(connection, **driver_args)` constructs the Minimal driver (Full where the table
says **Full**). `Bme280Source(driver=obj)` wraps an existing driver. Driver arguments such as
`r_shunt` or a second connection are passed through unchanged.

## Conversions

| Token | Conversion to SI |
|---|---|
| `C` | + 273.15 |
| `%` | × 0.01 |
| `hPa` | × 100 |
| `g` | × 9.80665 |
| `dps` | × π/180 |
| `uT` | × 1e-6 |
| `mm` | × 0.001 |
| `Wh` | × 3600 |
| `ppm` | × 1e-6 |
| `ppb` | × 1e-9 |
| `ug/m3` | × 1e-9 |
| `mg/m3` | × 1e-6 |
| `SI` | none |

## Table

Notation: call → quantity (channel) [token]. Python names; other languages use the equivalent
method of their `periph` driver, and each port checks its unit, which can differ.
`min` is `min_interval()` in seconds; empty means 0.

### environmental, humidity

| Chips | Calls | min |
|---|---|---|
| AHT10, AHT20, AHT21 | `read()['temperature_c']` → TEMPERATURE [C]; `read()['humidity_pct']` → HUMIDITY_REL [%] | 1 |
| AM2315, AM2320 | same keys as AHT20 | 2 |
| BME280, BME680, BME688 | `temperature()` → TEMPERATURE [C]; `humidity()` → HUMIDITY_REL [%]; `pressure()` → PRESSURE [hPa] | |
| DHT11 | `read()[0]` → TEMPERATURE [C]; `read()[1]` → HUMIDITY_REL [%] | 2 |
| HDC1008, HDC1080, HTU21DF, SHT31, Si7021 | `read()[0]` → TEMPERATURE [C]; `read()[1]` → HUMIDITY_REL [%] | |
| HS30xx, HS40xx, HTS221, HTU31D, SHTC3 | `read()['temperature_c']` → TEMPERATURE [C]; `read()['humidity_pct']` → HUMIDITY_REL [%] | |

BME680/688 `gas_resistance()` has no quantity and is not exposed.

### pressure

| Chips | Calls |
|---|---|
| BMP085, BMP180, BMP581, LPS22DF, LPS22HB, LPS33HW | `pressure()` → PRESSURE [SI]; `temperature()` → TEMPERATURE [C] |
| BMP280, BMP384 | `pressure()` → PRESSURE [hPa]; `temperature()` → TEMPERATURE [C] |
| LPS28DFW | `read_pressure()` → PRESSURE [hPa]; `read_temperature()` → TEMPERATURE [C] |
| MPL115A2, MPL3115A2 | `read_pressure()` → PRESSURE [SI]; `read_temperature()` → TEMPERATURE [C] |
| MS5607, MS5611, SPL06 | `read()['pressure_pa']` → PRESSURE [SI]; `read()['temperature_c']` → TEMPERATURE [C] |

### temperature

| Chips | Calls |
|---|---|
| LM75B, MCP9808, STDS75, TMP102, TMP117 | `read_temperature()` → TEMPERATURE [C] |
| MLX90614 | `read_object_temperature()` → TEMPERATURE (object) [C] |
| MLX90632 | `read()[0]` → TEMPERATURE (object) [C]; `read()[1]` → TEMPERATURE (ambient) [C] |
| TMP007 | `object_temperature()` → TEMPERATURE (object) [C]; `die_temperature()` → TEMPERATURE (die) [C] |
| MLX90640 | `ImageSource` 32×24: `read_frame()` → TEMPERATURE (object) [C]; `read_ambient()` → TEMPERATURE (ambient) [C]. NaN pixels stay NaN |

### light

| Chips | Calls |
|---|---|
| APDS-9930, MAX44009 | `lux()` → ILLUMINANCE [SI] |
| BH1750, TSL2591 | `read()` → ILLUMINANCE [SI] |
| TSL2561, VEML7700, VCNL4040, VCNL4200 | `read_lux()` → ILLUMINANCE [SI] |
| VEML6070 | **Full**: `read_irradiance()` → IRRADIANCE (uva) [SI]; `rset_kohm` passed through |
| VEML6075 | **Full**: `read_uva_irradiance()` → IRRADIANCE (uva) [SI]; `read_uvb_irradiance()` → IRRADIANCE (uvb) [SI] |

### gas

| Chips | Calls | min |
|---|---|---|
| CCS811 | `read()['eco2_ppm']` → CO2 (equivalent) [ppm]; `read()['tvoc_ppb']` → TVOC [ppb] | 1 |
| ENS160 | `read_air_quality()['eco2_ppm']` → CO2 (equivalent) [ppm]; `['tvoc_ppb']` → TVOC [ppb]; `status()` 1 or 2 → `SUSPECT`, 3 → `ERROR` / `NOT_READY` | 1 |
| SGP30 | `read()['co2eq_ppm']` → CO2 (equivalent) [ppm]; `read()['tvoc_ppb']` → TVOC [ppb]; `SUSPECT` for the first 15 s. Must be polled every 1 s | 1 |
| RRH46410 | `read()['eco2_ppm']` → CO2 (equivalent) [ppm]; `read()['tvoc_mg_m3']` → TVOC_MASS [mg/m3]; `warmed_up` false → `SUSPECT` | 3 |
| RRH62000 | `read()`: `pm1_ug_m3` → PM_MASS (pm1) [ug/m3]; `pm2_5_ug_m3` → PM_MASS (pm2_5) [ug/m3]; `pm10_ug_m3` → PM_MASS (pm10) [ug/m3]; `tvoc` → TVOC_MASS [ug/m3]; `eco2_ppm` → CO2 (equivalent) [ppm]; `temperature_c` → TEMPERATURE [C]; `humidity_rh` → HUMIDITY_REL [%] | 1 |
| SCD30 | `read()`: `co2_ppm` → CO2 [ppm]; `temperature_c` → TEMPERATURE [C]; `humidity_rh` → HUMIDITY_REL [%] | 2 |
| SCD40, SCD41 | same keys as SCD30 | 5 |
| SPS30 | `read()`: `pm1_0` → PM_MASS (pm1) [ug/m3]; `pm2_5` → PM_MASS (pm2_5) [ug/m3]; `pm4_0` → PM_MASS (pm4) [ug/m3]; `pm10` → PM_MASS (pm10) [ug/m3] | 1 |

SGP40 reports a unitless VOC index and is not adapted.

### power

| Chips | Calls |
|---|---|
| INA219, INA226 | `voltage()` → VOLTAGE [SI]; `shunt_voltage()` → VOLTAGE (shunt) [SI]; `current()` → CURRENT [SI]; `power()` → POWER [SI] |
| INA260, LTC4151 | `voltage()` → VOLTAGE [SI]; `current()` → CURRENT [SI]; `power()` → POWER [SI] |
| INA3221 | for `ch` in 1..3: `voltage(ch)` → VOLTAGE (ch`n`) [SI]; `current(ch)` → CURRENT (ch`n`) [SI]; `power(ch)` → POWER (ch`n`) [SI] |
| ADE7953 | `voltage()` → VOLTAGE [SI]; `current()` → CURRENT [SI]; `active_power()` → POWER [SI]; `active_energy()` → ENERGY [Wh] |
| LM25066 | `voltage_in()` → VOLTAGE [SI]; `voltage_out()` → VOLTAGE (out) [SI]; `current()` → CURRENT [SI]; `power()` → POWER [SI]; `temperature()` → TEMPERATURE (internal) [C] |
| AXP2101 | `battery_voltage()` → VOLTAGE [SI]; `battery_percent()` → CHARGE_STATE [%] |
| LC709203F | `voltage()` → VOLTAGE [SI]; `percent()` → CHARGE_STATE [%]; `temperature()` → TEMPERATURE (cell) [C] |
| MAX17048 | `voltage()` → VOLTAGE [SI]; `percent()` → CHARGE_STATE [%] |

ADE7953 `active_energy()` returns the energy since the previous call; the source accumulates
it and reports the total since construction.

### accelerometer, gyroscope, magnetometer, imu

Vector calls; the conversion applies to each axis.

| Chips | Calls |
|---|---|
| ADXL345, ADXL362, BMA150, BMA180, LIS3DH, MMA8451Q | `read()` → ACCELERATION [g] |
| FXOS8700 | `read_accel()` → ACCELERATION [g]; `read_mag()` → MAGNETIC_FLUX [uT] |
| LSM303 | `read_acceleration()` → ACCELERATION [g]; `read_magnetic()` → MAGNETIC_FLUX [uT] |
| FXAS21002C, L3GD20H | `gyro()` → ANGULAR_RATE [SI] |
| L3G4200D | `angular_rate()` → ANGULAR_RATE [SI] |
| ITG3200 | `read_gyro()` → ANGULAR_RATE [dps] |
| AK8975, IST8310, MAG3110 | `read_field()` → MAGNETIC_FLUX [uT] |
| HMC5883L | `magnetic_field()` → MAGNETIC_FLUX [SI]; a `None` axis → `ERROR` / `RANGE` |
| ICM20948, LSM6DSL, MPU6050, MPU9250, MPU9255, QMI8658A | `accel()` → ACCELERATION [SI]; `gyro()` → ANGULAR_RATE [SI] |
| BNO055 | **Full**: `acceleration()` → ACCELERATION [SI]; `magnetic_field()` → MAGNETIC_FLUX [uT] |

The magnetometers of ICM20948, MPU9250 and MPU9255 need the Full driver and `enable_mag()`;
they are exposed when a Full driver with the magnetometer enabled is passed as `driver=`:
`mag()` → MAGNETIC_FLUX [uT].

### tof

| Chips | Calls |
|---|---|
| VL53L0X, VL53L1X | `distance()` → DISTANCE [mm]; `range_valid()` false → `ERROR` / `RANGE` |
| VL6180X | `read_range()` → DISTANCE [mm] |

## Not adapted

Values without a quantity: colour and raw light counts (AS7262, ISL29125, APDS-9250,
APDS-9960, Si1132, Si1133, Si1145), proximity counts, UV index, angle (AS5600), orientation
(BNO055 `euler()`), and unitless air-quality indices.
