package it.uhde.periph.sensors.adapters;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.Mockito.*;

import it.uhde.periph.chips.accelerometer.*;
import it.uhde.periph.chips.environmental.*;
import it.uhde.periph.chips.gas.*;
import it.uhde.periph.chips.gyroscope.*;
import it.uhde.periph.chips.humidity.*;
import it.uhde.periph.chips.imu.*;
import it.uhde.periph.chips.light.*;
import it.uhde.periph.chips.magnetometer.*;
import it.uhde.periph.chips.power.*;
import it.uhde.periph.chips.pressure.*;
import it.uhde.periph.chips.temperature.*;
import it.uhde.periph.chips.tof.*;
import it.uhde.periph.sensors.*;
import it.uhde.periph.sensors.adapters.accelerometer.*;
import it.uhde.periph.sensors.adapters.accelerometer.Lis3dhSource;
import it.uhde.periph.sensors.adapters.environmental.*;
import it.uhde.periph.sensors.adapters.gas.*;
import it.uhde.periph.sensors.adapters.gyroscope.*;
import it.uhde.periph.sensors.adapters.humidity.*;
import it.uhde.periph.sensors.adapters.imu.*;
import it.uhde.periph.sensors.adapters.light.*;
import it.uhde.periph.sensors.adapters.magnetometer.*;
import it.uhde.periph.sensors.adapters.power.*;
import it.uhde.periph.sensors.adapters.pressure.*;
import it.uhde.periph.sensors.adapters.temperature.*;
import it.uhde.periph.sensors.adapters.tof.*;
import it.uhde.periph.sensors.full.Channels;
import it.uhde.periph.sensors.full.ImageSource;
import java.io.IOException;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.stream.Stream;
import org.junit.jupiter.api.DynamicTest;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.TestFactory;

/**
 * Every source on a stub driver, checked against the table in specs/adapters.md: which driver
 * methods are called, the channels in order, and the conversion to SI.
 */
class AdaptersTest {
    /** A driver whose methods return the given values, by method name. */
    private static <D> D stub(Class<D> type, Object... nameValue) {
        return mock(type, inv -> {
            for (int i = 0; i < nameValue.length; i += 2) {
                if (inv.getMethod().getName().equals(nameValue[i])) return nameValue[i + 1];
            }
            throw new AssertionError("unexpected driver call " + inv.getMethod().getName());
        });
    }

    private static double[] d(double... v) {
        return v;
    }

    private record Want(Quantity q, String ch, double[] v) {}

    private static Want w(Quantity q, String ch, double... v) {
        return new Want(q, ch, v);
    }

    private static final Quantity T = Quantity.TEMPERATURE, H = Quantity.HUMIDITY_REL, P = Quantity.PRESSURE,
            LX = Quantity.ILLUMINANCE, A = Quantity.ACCELERATION, G = Quantity.ANGULAR_RATE, M = Quantity.MAGNETIC_FLUX,
            V = Quantity.VOLTAGE, I = Quantity.CURRENT, W = Quantity.POWER, SOC = Quantity.CHARGE_STATE,
            CO2 = Quantity.CO2, TVOC = Quantity.TVOC, TM = Quantity.TVOC_MASS, PM = Quantity.PM_MASS;

    private final List<DynamicTest> tests = new ArrayList<>();

    private void check(Sensor source, Want... wants) {
        tests.add(DynamicTest.dynamicTest(source.getClass().getSimpleName(), () -> {
            List<Reading> got = source.read();
            assertEquals(wants.length, got.size());
            for (int i = 0; i < wants.length; i++) {
                Reading r = got.get(i);
                assertEquals(new Channel(wants[i].q, wants[i].ch), source.quantities().get(i));
                assertEquals(wants[i].q, r.quantity());
                assertEquals(wants[i].ch, r.channel());
                assertNotEquals(Quality.ERROR, r.quality(), r.toString());
                assertArrayEquals(wants[i].v, r.values(), 1e-9, r.toString());
            }
        }));
    }

    private static final double[] TH_RAW = {25, 50};
    private static final Want[] TH = {w(T, "", 298.15), w(H, "", 0.5)};

    @TestFactory
    Stream<DynamicTest> table() {
        tests.clear();
        double g = 9.80665;

        // environmental
        check(new Aht10Source(stub(Aht10Minimal.class, "read", TH_RAW)), TH);
        check(new Aht20Source(stub(Aht20Minimal.class, "read", TH_RAW)), TH);
        check(new Aht21Source(stub(Aht21Minimal.class, "read", TH_RAW)), TH);
        check(new Am2315Source(stub(AM2315Minimal.class, "read", TH_RAW)), TH);
        check(new Am2320Source(stub(AM2320Minimal.class, "read", TH_RAW)), TH);
        Object[] bme = {"temperature", 25.0, "humidity", 50.0, "pressure", 1000.0};
        Want[] thp = {w(T, "", 298.15), w(H, "", 0.5), w(P, "", 100000)};
        check(new Bme280Source(stub(Bme280Minimal.class, bme)), thp);
        check(new Bme680Source(stub(Bme680Minimal.class, bme)), thp);
        check(new Bme688Source(stub(Bme688Minimal.class, bme)), thp);

        // humidity
        check(new Dht11Source(stub(Dht11Minimal.class, "read", TH_RAW)), TH);
        check(new Hdc1008Source(stub(HDC1008Minimal.class, "read", TH_RAW)), TH);
        check(new Hdc1080Source(stub(HDC1080Minimal.class, "read", TH_RAW)), TH);
        check(new Htu21dfSource(stub(HTU21DFMinimal.class, "read", TH_RAW)), TH);
        check(new Sht31Source(stub(SHT31Minimal.class, "read", TH_RAW)), TH);
        check(new Si7021Source(stub(Si7021Minimal.class, "read", TH_RAW)), TH);
        check(new Hs30xxSource(stub(HS30xxMinimal.class, "read", TH_RAW)), TH);
        check(new Hs40xxSource(stub(HS40xxMinimal.class, "read", TH_RAW)), TH);
        check(new Hts221Source(stub(Hts221Minimal.class, "read", TH_RAW)), TH);
        check(new Htu31dSource(stub(Htu31dMinimal.class, "read", TH_RAW)), TH);
        check(new Shtc3Source(stub(Shtc3Minimal.class, "read", TH_RAW)), TH);

        // pressure
        Want[] pa = {w(P, "", 100000), w(T, "", 298.15)};
        Object[] si = {"pressure", 100000.0, "temperature", 25.0};
        Object[] hpa = {"pressure", 1000.0, "temperature", 25.0};
        check(new Bmp085Source(stub(Bmp085Minimal.class, si)), pa);
        check(new Bmp180Source(stub(Bmp180Minimal.class, si)), pa);
        check(new Bmp280Source(stub(Bmp280Minimal.class, hpa)), pa);
        check(new Bmp384Source(stub(Bmp384Minimal.class, hpa)), pa);
        check(new Bmp581Source(stub(Bmp581Minimal.class, si)), pa);
        check(new Lps22dfSource(stub(Lps22dfMinimal.class, si)), pa);
        check(new Lps22hbSource(stub(Lps22hbMinimal.class, si)), pa);
        check(new Lps33hwSource(stub(Lps33hwMinimal.class, si)), pa);
        check(new Lps28dfwSource(stub(Lps28dfwMinimal.class, "readPressure", 1000.0, "readTemperature", 25.0)), pa);
        check(new Mpl115a2Source(stub(MPL115A2Minimal.class, "readPressure", 100000.0, "readTemperature", 25.0)), pa);
        check(new Mpl3115a2Source(stub(Mpl3115a2Minimal.class, "readPressure", 100000.0, "readTemperature", 25.0)), pa);
        check(new Ms5607Source(stub(Ms5607Minimal.class, "read", d(25, 100000))), pa);
        check(new Ms5611Source(stub(Ms5611Minimal.class, "read", d(25, 100000))), pa);
        check(new Spl06Source(stub(Spl06Minimal.class, "read", new Spl06Minimal.Measurement(25, 100000))), pa);

        // temperature
        Object[] rt = {"readTemperature", 25.0};
        check(new Lm75bSource(stub(LM75BMinimal.class, rt)), w(T, "", 298.15));
        check(new Mcp9808Source(stub(MCP9808Minimal.class, rt)), w(T, "", 298.15));
        check(new Stds75Source(stub(STDS75Minimal.class, rt)), w(T, "", 298.15));
        check(new Tmp102Source(stub(TMP102Minimal.class, rt)), w(T, "", 298.15));
        check(new Tmp117Source(stub(TMP117Minimal.class, rt)), w(T, "", 298.15));
        check(new Mlx90614Source(stub(MLX90614Minimal.class, "readObjectTemperature", 25.0)), w(T, "object", 298.15));
        check(new Mlx90632Source(stub(Mlx90632Minimal.class, "read", d(25, 20))), w(T, "object", 298.15), w(T, "ambient", 293.15));
        check(new Tmp007Source(stub(TMP007Minimal.class, "objectTemperature", 25.0, "dieTemperature", 20.0)),
                w(T, "object", 298.15), w(T, "die", 293.15));

        // light
        check(new Apds9930Source(stub(Apds9930Minimal.class, "lux", 120f)), w(LX, "", 120));
        check(new Max44009Source(stub(MAX44009Minimal.class, "lux", 120.0)), w(LX, "", 120));
        check(new Bh1750Source(stub(Bh1750Minimal.class, "read", 120.0)), w(LX, "", 120));
        check(new Tsl2591Source(stub(Tsl2591Minimal.class, "read", 120.0)), w(LX, "", 120));
        check(new Tsl2561Source(stub(TSL2561Minimal.class, "readLux", 120.0)), w(LX, "", 120));
        check(new Veml7700Source(stub(Veml7700Minimal.class, "readLux", 120.0)), w(LX, "", 120));
        check(new Vcnl4040Source(stub(Vcnl4040Minimal.class, "readLux", 120.0)), w(LX, "", 120));
        check(new Vcnl4200Source(stub(Vcnl4200Minimal.class, "readLux", 120.0)), w(LX, "", 120));
        check(new Veml6070Source(stub(Veml6070Full.class, "readIrradiance", 1.5)), w(Quantity.IRRADIANCE, "uva", 1.5));
        check(new Veml6075Source(stub(Veml6075Full.class, "readUvaIrradiance", 1.5, "readUvbIrradiance", 0.5)),
                w(Quantity.IRRADIANCE, "uva", 1.5), w(Quantity.IRRADIANCE, "uvb", 0.5));

        // gas
        check(new Ccs811Source(stub(Ccs811Minimal.class, "read", new Ccs811Minimal.Measurement(600, 120))),
                w(CO2, "equivalent", 600e-6), w(TVOC, "", 120e-9));
        check(new Ens160Source(stub(Ens160Minimal.class, "status", 0, "readAirQuality", d(2, 120, 600))),
                w(CO2, "equivalent", 600e-6), w(TVOC, "", 120e-9));
        check(new Sgp30Source(stub(Sgp30Minimal.class, "read", new Sgp30Minimal.Measurement(600, 120))),
                w(CO2, "equivalent", 600e-6), w(TVOC, "", 120e-9));
        check(new Rrh46410Source(stub(Rrh46410Minimal.class, "read", new Rrh46410Minimal.Measurement(1, 1.5, 0.3, 0.1, 600, 100, true, false))),
                w(CO2, "equivalent", 600e-6), w(TM, "", 0.3e-6));
        check(new Rrh62000Source(stub(Rrh62000Minimal.class, "read", new Rrh62000Minimal.Measurement(3, 5, 8, 25, 50, 120, 600, 1.5))),
                w(PM, "pm1", 3e-9), w(PM, "pm2_5", 5e-9), w(PM, "pm10", 8e-9), w(TM, "", 120e-9),
                w(CO2, "equivalent", 600e-6), w(T, "", 298.15), w(H, "", 0.5));
        Want[] scd = {w(CO2, "", 800e-6), w(T, "", 298.15), w(H, "", 0.5)};
        check(new Scd30Source(stub(Scd30Minimal.class, "read", new Scd30Minimal.Measurement(800, 25, 50))), scd);
        check(new Scd40Source(stub(Scd40Minimal.class, "read", new Scd40Minimal.Measurement(800, 25, 50))), scd);
        check(new Scd41Source(stub(Scd41Minimal.class, "read", new Scd41Minimal.Measurement(800, 25, 50))), scd);
        check(new Sps30Source(stub(Sps30Minimal.class, "read", new Sps30Minimal.Mass(3, 5, 7, 8))),
                w(PM, "pm1", 3e-9), w(PM, "pm2_5", 5e-9), w(PM, "pm4", 7e-9), w(PM, "pm10", 8e-9));

        // power
        Object[] vip = {"voltage", 12.0, "current", 0.5, "power", 6.0};
        Object[] shunt = {"voltage", 12.0, "shuntVoltage", 0.05, "current", 0.5, "power", 6.0};
        Want[] withShunt = {w(V, "", 12), w(V, "shunt", 0.05), w(I, "", 0.5), w(W, "", 6)};
        check(new Ina219Source(stub(Ina219Minimal.class, shunt)), withShunt);
        check(new Ina226Source(stub(Ina226Minimal.class, shunt)), withShunt);
        check(new Ina260Source(stub(Ina260Minimal.class, vip)), w(V, "", 12), w(I, "", 0.5), w(W, "", 6));
        check(new Ltc4151Source(stub(Ltc4151Minimal.class, vip)), w(V, "", 12), w(I, "", 0.5), w(W, "", 6));
        check(new Ina3221Source(mock(Ina3221Minimal.class, inv -> {
            int ch = inv.getArgument(0);
            return switch (inv.getMethod().getName()) {
                case "voltage" -> 10.0 + ch;
                case "current" -> 0.1 * ch;
                case "power" -> 1.0 * ch;
                default -> throw new AssertionError(inv.getMethod().getName());
            };
        })), w(V, "ch1", 11), w(I, "ch1", 0.1), w(W, "ch1", 1), w(V, "ch2", 12), w(I, "ch2", 0.2), w(W, "ch2", 2),
                w(V, "ch3", 13), w(I, "ch3", 0.3), w(W, "ch3", 3));
        check(new Ade7953Source(stub(Ade7953Minimal.class, "voltage", 230.0, "current", 2.0, "activePower", 450.0, "activeEnergy", 0.5)),
                w(V, "", 230), w(I, "", 2), w(W, "", 450), w(Quantity.ENERGY, "", 1800));
        check(new Lm25066Source(stub(LM25066Minimal.class, "voltageIn", 12.0, "voltageOut", 11.8, "current", 0.5, "power", 6.0, "temperature", 25.0)),
                w(V, "", 12), w(V, "out", 11.8), w(I, "", 0.5), w(W, "", 6), w(T, "internal", 298.15));
        check(new Axp2101Source(stub(AXP2101Minimal.class, "batteryVoltage", 3.9, "batteryPercent", 80)), w(V, "", 3.9), w(SOC, "", 0.8));
        check(new Lc709203fSource(stub(LC709203FMinimal.class, "voltage", 3.9, "percent", 80.0, "temperature", 25.0)),
                w(V, "", 3.9), w(SOC, "", 0.8), w(T, "cell", 298.15));
        check(new Max17048Source(stub(Max17048Minimal.class, "voltage", 3.9, "percent", 80.0)), w(V, "", 3.9), w(SOC, "", 0.8));

        // accelerometer
        Want acc = w(A, "", g, 2 * g, 3 * g);
        check(new Adxl345Source(stub(Adxl345Minimal.class, "read", d(1, 2, 3))), acc);
        check(new Adxl362Source(stub(Adxl362Minimal.class, "read", new float[]{1, 2, 3})), acc);
        check(new Bma150Source(stub(Bma150Minimal.class, "read", d(1, 2, 3))), acc);
        check(new Bma180Source(stub(Bma180Minimal.class, "read", new float[]{1, 2, 3})), acc);
        check(new Lis3dhSource(stub(Lis3dhMinimal.class, "read", d(1, 2, 3))), acc);
        check(new Mma8451qSource(stub(MMA8451QMinimal.class, "read", d(1, 2, 3))), acc);
        check(new Fxos8700Source(stub(FXOS8700Minimal.class, "readAccel", d(1, 2, 3), "readMag", d(10, 20, 30))),
                acc, w(M, "", 10e-6, 20e-6, 30e-6));
        check(new Lsm303Source(stub(LSM303Minimal.class, "readAcceleration", d(1, 2, 3), "readMagnetic", d(10, 20, 30))),
                acc, w(M, "", 10e-6, 20e-6, 30e-6));

        // gyroscope
        check(new Fxas21002cSource(stub(FXAS21002CMinimal.class, "gyro", d(1, 2, 3))), w(G, "", 1, 2, 3));
        check(new L3gd20hSource(stub(L3gd20hMinimal.class, "gyro", new float[]{1, 2, 3})), w(G, "", 1, 2, 3));
        check(new L3g4200dSource(stub(L3g4200dMinimal.class, "angularRate", new float[]{1, 2, 3})), w(G, "", 1, 2, 3));
        check(new Itg3200Source(stub(ITG3200Minimal.class, "readGyro", d(180, 90, -180))), w(G, "", Math.PI, Math.PI / 2, -Math.PI));

        // magnetometer
        check(new Ak8975Source(stub(AK8975Minimal.class, "readField", d(10, 20, 30))), w(M, "", 10e-6, 20e-6, 30e-6));
        check(new Ist8310Source(stub(IST8310Minimal.class, "readField", d(10, 20, 30))), w(M, "", 10e-6, 20e-6, 30e-6));
        check(new Mag3110Source(stub(MAG3110Minimal.class, "readField", d(10, 20, 30))), w(M, "", 10e-6, 20e-6, 30e-6));
        check(new Hmc5883lSource(stub(Hmc5883lMinimal.class, "magneticField", new Double[]{1e-5, 2e-5, 3e-5})), w(M, "", 1e-5, 2e-5, 3e-5));

        // imu
        Object[] motion = {"accel", d(0, 0, 9.8), "gyro", d(1, 2, 3)};
        Want[] ag = {w(A, "", 0, 0, 9.8), w(G, "", 1, 2, 3)};
        check(new Icm20948Source(stub(ICM20948Minimal.class, motion)), ag);
        check(new Mpu9250Source(stub(MPU9250Minimal.class, motion)), ag);
        check(new Mpu9255Source(stub(MPU9255Minimal.class, motion)), ag);
        check(new Lsm6dslSource(stub(LSM6DSLMinimal.class, motion)), ag);
        check(new Mpu6050Source(stub(MPU6050Minimal.class, motion)), ag);
        check(new Qmi8658aSource(stub(QMI8658AMinimal.class, motion)), ag);
        check(new Bno055Source(stub(BNO055Full.class, "acceleration", d(0, 0, 9.8), "magneticField", d(10, 20, 30))),
                w(A, "", 0, 0, 9.8), w(M, "", 10e-6, 20e-6, 30e-6));
        Object[] nine = {"accel", d(0, 0, 9.8), "gyro", d(1, 2, 3), "mag", d(10, 20, 30)};
        Want[] agm = {w(A, "", 0, 0, 9.8), w(G, "", 1, 2, 3), w(M, "", 10e-6, 20e-6, 30e-6)};
        check(new Icm20948Source(stub(ICM20948Full.class, nine)), agm);
        check(new Mpu9250Source(stub(MPU9250Full.class, nine)), agm);
        check(new Mpu9255Source(stub(MPU9255Full.class, nine)), agm);

        // tof
        check(new Vl53l0xSource(stub(VL53L0XMinimal.class, "distance", 250, "rangeValid", true)), w(Quantity.DISTANCE, "", 0.25));
        check(new Vl53l1xSource(stub(VL53L1XMinimal.class, "distance", 250, "rangeValid", true)), w(Quantity.DISTANCE, "", 0.25));
        check(new Vl6180xSource(stub(VL6180XMinimal.class, "readRange", 42)), w(Quantity.DISTANCE, "", 0.042));

        return tests.stream();
    }

    @Test
    void minIntervals() {
        Map<Sensor, Integer> expected = Map.ofEntries(
                Map.entry(new Aht10Source(mock(Aht10Minimal.class)), 1),
                Map.entry(new Aht20Source(mock(Aht20Minimal.class)), 1),
                Map.entry(new Aht21Source(mock(Aht21Minimal.class)), 1),
                Map.entry(new Am2315Source(mock(AM2315Minimal.class)), 2),
                Map.entry(new Am2320Source(mock(AM2320Minimal.class)), 2),
                Map.entry(new Dht11Source(mock(Dht11Minimal.class)), 2),
                Map.entry(new Ccs811Source(mock(Ccs811Minimal.class)), 1),
                Map.entry(new Ens160Source(mock(Ens160Minimal.class)), 1),
                Map.entry(new Sgp30Source(mock(Sgp30Minimal.class)), 1),
                Map.entry(new Rrh46410Source(mock(Rrh46410Minimal.class)), 3),
                Map.entry(new Rrh62000Source(mock(Rrh62000Minimal.class)), 1),
                Map.entry(new Scd30Source(mock(Scd30Minimal.class)), 2),
                Map.entry(new Scd40Source(mock(Scd40Minimal.class)), 5),
                Map.entry(new Scd41Source(mock(Scd41Minimal.class)), 5),
                Map.entry(new Sps30Source(mock(Sps30Minimal.class)), 1),
                Map.entry(new Sht31Source(mock(SHT31Minimal.class)), 0));
        expected.forEach((s, v) -> assertEquals(v.doubleValue(), s.minInterval(), s.getClass().getSimpleName()));
    }

    @Test
    void hmcOverflowIsRange() {
        var s = new Hmc5883lSource(stub(Hmc5883lMinimal.class, "magneticField", new Double[]{1e-5, null, 3e-5}));
        assertEquals(ErrorCode.RANGE, s.read().get(0).error());
    }

    @Test
    void invalidRangeIsRange() {
        var s = new Vl53l0xSource(stub(VL53L0XMinimal.class, "distance", 8190, "rangeValid", false));
        assertEquals(ErrorCode.RANGE, s.read().get(0).error());
    }

    @Test
    void driverTimeoutIsTimeout() throws IOException {
        Aht20Minimal driver = mock(Aht20Minimal.class);
        when(driver.read()).thenThrow(new IOException("AHT20 measurement timeout"));
        assertEquals(ErrorCode.TIMEOUT, new Aht20Source(driver).read().get(0).error());
    }

    @Test
    void ade7953AccumulatesEnergy() throws IOException {
        Ade7953Minimal driver = mock(Ade7953Minimal.class);
        when(driver.activeEnergy()).thenReturn(0.5, 0.25);
        var s = new Ade7953Source(driver);
        assertEquals(1800, s.read().get(3).value(), 1e-9);
        assertEquals(2700, s.read().get(3).value(), 1e-9);
    }

    @Test
    void ade7953DoesNotClearTheAccumulatorWhenAnEarlierReadFails() throws IOException {
        Ade7953Minimal driver = mock(Ade7953Minimal.class);
        when(driver.current()).thenThrow(new IOException("NACK"));
        new Ade7953Source(driver).read();
        verify(driver, never()).activeEnergy();
    }

    private long now;

    private List<Reading> ens160(int status) throws IOException {
        Ens160Minimal driver = mock(Ens160Minimal.class);
        when(driver.status()).thenReturn(status);
        when(driver.readAirQuality()).thenReturn(d(2, 120, 600));
        return new Ens160Source(driver).read();
    }

    @Test
    void ens160Validity() throws IOException {
        assertEquals(Quality.OK, ens160(0).get(0).quality());
        assertEquals(Quality.SUSPECT, ens160(1).get(0).quality());
        assertEquals(Quality.SUSPECT, ens160(2).get(0).quality());
        assertEquals(ErrorCode.NOT_READY, ens160(3).get(0).error());
    }

    @Test
    void ens160ThrowingDriver() throws IOException {
        Ens160Minimal driver = mock(Ens160Minimal.class);
        when(driver.readAirQuality()).thenThrow(new IOException("not valid"));
        when(driver.status()).thenReturn(0, 1);
        assertEquals(ErrorCode.NOT_READY, new Ens160Source(driver).read().get(0).error());
        when(driver.status()).thenReturn(0);
        assertEquals(ErrorCode.BUS, new Ens160Source(driver).read().get(0).error());
    }

    @Test
    void sgp30IsSuspectFor15Seconds() {
        Sensor s = new Sgp30Source(stub(Sgp30Minimal.class, "read", new Sgp30Minimal.Measurement(600, 120)))
                .withClock(() -> now);
        assertEquals(Quality.SUSPECT, s.read().get(0).quality());
        now = 14_999;
        assertEquals(Quality.SUSPECT, s.read().get(0).quality());
        now = 16_000;
        assertEquals(Quality.OK, s.read().get(0).quality());
    }

    @Test
    void rrh46410IsSuspectUntilWarm() throws IOException {
        Rrh46410Minimal driver = mock(Rrh46410Minimal.class);
        when(driver.read()).thenReturn(new Rrh46410Minimal.Measurement(1, 1.5, 0.3, 0.1, 600, 100, false, false),
                new Rrh46410Minimal.Measurement(2, 1.5, 0.3, 0.1, 600, 100, true, false));
        Sensor s = new Rrh46410Source(driver).withClock(() -> now);
        assertEquals(Quality.SUSPECT, s.read().get(0).quality());
        now = 3000;
        assertEquals(Quality.OK, s.read().get(0).quality());
    }

    @Test
    void magnetometerNeedsEnableMag() throws IOException {
        MPU9250Full driver = mock(MPU9250Full.class);
        when(driver.mag()).thenThrow(new IllegalStateException("not enabled"));
        assertEquals(2, new Mpu9250Source(driver).quantities().size());
    }

    @Test
    void magnetometerEnabledButNotAnswering() throws IOException {
        ICM20948Full driver = mock(ICM20948Full.class);
        when(driver.mag()).thenThrow(new IOException("NACK"));
        assertEquals(3, new Icm20948Source(driver).quantities().size());
    }

    @Test
    void mlx90640Image() {
        double[] frame = new double[768];
        frame[0] = Double.NaN;
        var s = new Mlx90640Source(stub(Mlx90640Minimal.class, "readFrame", frame, "readAmbient", 20.0));
        ImageSource image = Channels.image(s, T, "object");
        assertEquals(32, image.width());
        assertEquals(24, image.height());
        Reading r = image.read();
        assertEquals(Quality.OK, r.quality());
        assertTrue(Double.isNaN(r.values()[0]));
        assertEquals(273.15, r.values()[1], 1e-9);
        assertEquals(293.15, s.channel(T, "ambient").read().value(), 1e-9);
        assertThrows(IllegalArgumentException.class, () -> s.channel(T, "object"));
    }
}
