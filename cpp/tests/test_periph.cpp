// Every adapter, compiled and run against the real periph drivers. Needs the periph sources
// on the include path (cpp/tests/run.sh does this). No hardware: the connections are fakes.
#include <periph_sensors/adapters/accelerometer.h>
#include <periph_sensors/adapters/environmental.h>
#include <periph_sensors/adapters/gas.h>
#include <periph_sensors/adapters/gyroscope.h>
#include <periph_sensors/adapters/humidity.h>
#include <periph_sensors/adapters/imu.h>
#include <periph_sensors/adapters/light.h>
#include <periph_sensors/adapters/magnetometer.h>
#include <periph_sensors/adapters/power.h>
#include <periph_sensors/adapters/pressure.h>
#include <periph_sensors/adapters/temperature.h>
#include <periph_sensors/adapters/tof.h>

#include <chips/accelerometer/ADXL345.h>
#include <chips/accelerometer/ADXL362.h>
#include <chips/accelerometer/BMA150.h>
#include <chips/accelerometer/BMA180.h>
#include <chips/accelerometer/FXOS8700.h>
#include <chips/accelerometer/LIS3DH.h>
#include <chips/accelerometer/LSM303.h>
#include <chips/accelerometer/MMA8451Q.h>
#include <chips/environmental/AHT10.h>
#include <chips/environmental/AHT20.h>
#include <chips/environmental/AHT21.h>
#include <chips/environmental/AM2315.h>
#include <chips/environmental/AM2320.h>
#include <chips/environmental/BME280.h>
#include <chips/environmental/BME680.h>
#include <chips/environmental/BME688.h>
#include <chips/gas/Ccs811.h>
#include <chips/gas/ENS160.h>
#include <chips/gas/Rrh46410.h>
#include <chips/gas/Rrh62000.h>
#include <chips/gas/Scd30.h>
#include <chips/gas/Scd40.h>
#include <chips/gas/Scd41.h>
#include <chips/gas/Sgp30.h>
#include <chips/gas/Sps30.h>
#include <chips/gyroscope/FXAS21002C.h>
#include <chips/gyroscope/ITG3200.h>
#include <chips/gyroscope/L3G4200D.h>
#include <chips/gyroscope/L3gd20h.h>
#include <chips/humidity/DHT11.h>
#include <chips/humidity/HDC1008.h>
#include <chips/humidity/HDC1080.h>
#include <chips/humidity/HS30xx.h>
#include <chips/humidity/HS40xx.h>
#include <chips/humidity/HTU21DF.h>
#include <chips/humidity/Hts221.h>
#include <chips/humidity/Htu31d.h>
#include <chips/humidity/SHT31.h>
#include <chips/humidity/Shtc3.h>
#include <chips/humidity/Si7021.h>
#include <chips/imu/BNO055.h>
#include <chips/imu/ICM20948.h>
#include <chips/imu/LSM6DSL.h>
#include <chips/imu/MPU6050.h>
#include <chips/imu/MPU9250.h>
#include <chips/imu/MPU9255.h>
#include <chips/imu/QMI8658A.h>
#include <chips/light/Apds9930.h>
#include <chips/light/Bh1750.h>
#include <chips/light/MAX44009.h>
#include <chips/light/TSL2561.h>
#include <chips/light/Tsl2591.h>
#include <chips/light/Vcnl4040.h>
#include <chips/light/Vcnl4200.h>
#include <chips/light/Veml6070.h>
#include <chips/light/Veml6075.h>
#include <chips/light/Veml7700.h>
#include <chips/magnetometer/AK8975.h>
#include <chips/magnetometer/HMC5883L.h>
#include <chips/magnetometer/IST8310.h>
#include <chips/magnetometer/MAG3110.h>
#include <chips/power/ADE7953.h>
#include <chips/power/AXP2101.h>
#include <chips/power/INA219.h>
#include <chips/power/INA226.h>
#include <chips/power/INA260.h>
#include <chips/power/INA3221.h>
#include <chips/power/LC709203F.h>
#include <chips/power/LM25066.h>
#include <chips/power/LTC4151.h>
#include <chips/power/Max17048.h>
#include <chips/pressure/BMP085.h>
#include <chips/pressure/BMP180.h>
#include <chips/pressure/BMP280.h>
#include <chips/pressure/BMP384.h>
#include <chips/pressure/BMP581.h>
#include <chips/pressure/LPS22DF.h>
#include <chips/pressure/LPS28DFW.h>
#include <chips/pressure/Lps22hb.h>
#include <chips/pressure/Lps33hw.h>
#include <chips/pressure/MPL115A2.h>
#include <chips/pressure/Mpl3115a2.h>
#include <chips/pressure/Ms5607.h>
#include <chips/pressure/Ms5611.h>
#include <chips/pressure/Spl06.h>
#include <chips/temperature/LM75B.h>
#include <chips/temperature/MCP9808.h>
#include <chips/temperature/MLX90614.h>
#include <chips/temperature/Mlx90632.h>
#include <chips/temperature/Mlx90640.h>
#include <chips/temperature/STDS75.h>
#include <chips/temperature/TMP007.h>
#include <chips/temperature/TMP102.h>
#include <chips/temperature/TMP117.h>
#include <chips/tof/VL53L0X.h>
#include <chips/tof/VL53L1X.h>
#include <chips/tof/VL6180X.h>
#include <connection/RegisterConnection.h>

#include <chrono>
#include <future>
#include <memory>
#include <thread>

#include "test.h"

using namespace periph_sensors;
namespace ad = periph_sensors::adapters;

namespace {

/** A bus on which every transfer fails, as with no chip attached. */
class DeadBus : public RegisterConnection {
public:
    /** While true, transfers succeed and read as 0x11 (zero calibration data would divide by zero). */
    bool alive = false;

protected:
    void _write(const uint8_t*, size_t) override { _setOk(alive); }
    void _read(uint8_t* buf, size_t len) override {
        memset(buf, alive ? 0x11 : 0, len);
        _setOk(alive);
    }
    void _write_read(const uint8_t*, size_t, uint8_t* buf, size_t len) override {
        memset(buf, alive ? 0x11 : 0, len);
        _setOk(alive);
    }
};

/** A register file of big-endian 16-bit registers that can be unplugged. */
class WordBus : public RegisterConnection {
public:
    uint16_t regs[256] = {};
    bool plugged = true;

    void read(uint32_t reg, uint8_t* buf, size_t len) override {
        _setOk(plugged);
        memset(buf, 0, len);
        if (!plugged) return;
        if (len > 0) buf[0] = (uint8_t)(regs[reg & 0xFF] >> 8);
        if (len > 1) buf[1] = (uint8_t)(regs[reg & 0xFF] & 0xFF);
    }
    void write(uint32_t, const uint8_t*, size_t) override { _setOk(plugged); }

protected:
    void _write(const uint8_t*, size_t) override { _setOk(plugged); }
    void _read(uint8_t* buf, size_t len) override {
        memset(buf, 0, len);
        _setOk(plugged);
    }
    void _write_read(const uint8_t* data, size_t, uint8_t* buf, size_t len) override {
        read(data[0], buf, len);
    }
};

struct DeadDht {
    bool read(uint8_t*) { return false; }
};

template <class S>
struct DriverOf {
    typedef typename std::remove_reference<decltype(std::declval<S&>().driver())>::type type;
};

/** Read src once; every reading must be an error, none may carry a value. */
template <class S>
void expect_dead(const char* chip, S& src) {
    Reading out[MAX_READINGS];
    size_t n = src.read_all(out, MAX_READINGS);
    bool ok = n == src.quantity_count() && n > 0;
    for (size_t i = 0; i < n; i++)
        ok = ok && out[i].quality == Quality::ERROR &&
             (out[i].error == ErrorCode::BUS || out[i].error == ErrorCode::TIMEOUT);
    if (!ok) {
        printf("  %s on a dead bus:", chip);
        for (size_t i = 0; i < n; i++)
            printf(" [quality %d error %s value %g]", (int)out[i].quality, name(out[i].error),
                   (double)out[i].scalar());
        printf("\n");
        failures()++;
    }
}

/** Three ways a chip can be missing: never there; gone after the source was built; gone after
 *  the caller built (and owns) the driver. */
template <class Chip, class S = ad::detail::ChipSource<Chip>>
void dead(const char* chip) {
    typedef typename Chip::Conn C;
    typedef typename Chip::Driver D;
    DeadBus bus;
    {
        std::unique_ptr<S> src(new S(static_cast<C&>(bus)));
        expect_dead(chip, *src);
    }
    {
        bus.alive = true;
        std::unique_ptr<S> src(new S(static_cast<C&>(bus)));
        bus.alive = false;
        expect_dead(chip, *src);
    }
    {
        ad::Probe<C> probe(bus);
        bus.alive = true;
        std::unique_ptr<D> driver(new D(probe));
        bus.alive = false;
        std::unique_ptr<S> src(new S(*driver, probe));
        expect_dead(chip, *src);
    }
}

#define DEAD(category, Name) DEAD_DRIVER(category, Name, Name##Source)
#define DEAD_DRIVER(category, Name, Alias) dead<ad::category::Name##Chip<DriverOf<ad::category::Alias>::type>, ad::category::Alias>(#Name)

}  // namespace

TEST(environmental_dead_bus) {
    DEAD(environmental, Aht10);
    DEAD(environmental, Aht20);
    DEAD(environmental, Aht21);
    DEAD(environmental, Am2315);
    DEAD(environmental, Am2320);
    DEAD(environmental, Bme280);
    DEAD(environmental, Bme680);
    DEAD(environmental, Bme688);
}

TEST(humidity_dead_bus) {
    DEAD(humidity, Hdc1008);
    DEAD(humidity, Hdc1080);
    DEAD(humidity, Htu21df);
    DEAD(humidity, Sht31);
    DEAD(humidity, Si7021);
    DEAD(humidity, Hs30xx);
    DEAD(humidity, Hs40xx);
    DEAD(humidity, Hts221);
    DEAD(humidity, Htu31d);
    DEAD(humidity, Shtc3);
    DeadDht dht;
    ad::humidity::Dht11Source<DeadDht> src(dht);
    expect_dead("Dht11", src);
}

TEST(pressure_dead_bus) {
    DEAD(pressure, Bmp085);
    DEAD(pressure, Bmp180);
    DEAD(pressure, Bmp581);
    DEAD(pressure, Lps22df);
    DEAD(pressure, Lps22hb);
    DEAD(pressure, Lps33hw);
    DEAD(pressure, Bmp280);
    DEAD(pressure, Bmp384);
    DEAD(pressure, Lps28dfw);
    DEAD(pressure, Mpl115a2);
    DEAD(pressure, Mpl3115a2);
    DEAD(pressure, Ms5607);
    DEAD(pressure, Ms5611);
    DEAD(pressure, Spl06);
}

TEST(temperature_dead_bus) {
    DEAD(temperature, Lm75b);
    DEAD(temperature, Mcp9808);
    DEAD(temperature, Stds75);
    DEAD(temperature, Tmp102);
    DEAD(temperature, Tmp117);
    DEAD(temperature, Mlx90614);
    DEAD(temperature, Mlx90632);
    DEAD(temperature, Tmp007);
    DEAD(temperature, Mlx90640);
}

TEST(light_dead_bus) {
    DEAD(light, Apds9930);
    DEAD(light, Max44009);
    DEAD(light, Bh1750);
    DEAD(light, Tsl2591);
    DEAD(light, Tsl2561);
    DEAD(light, Veml7700);
    DEAD(light, Vcnl4040);
    DEAD(light, Vcnl4200);
    DEAD(light, Veml6075);
    DeadBus lsb, msb;
    ad::light::Veml6070Source uv(lsb, msb);
    expect_dead("Veml6070", uv);
}

TEST(gas_dead_bus) {
    DEAD(gas, Ccs811);
    DEAD(gas, Ens160);
    DEAD(gas, Sgp30);
    DEAD(gas, Rrh46410);
    DEAD(gas, Rrh62000);
    DEAD(gas, Scd30);
    DEAD(gas, Scd40);
    DEAD(gas, Scd41);
    DEAD(gas, Sps30);
}

TEST(power_dead_bus) {
    DEAD(power, Ina219);
    DEAD(power, Ina226);
    DEAD(power, Ina260);
    DEAD(power, Ltc4151);
    DEAD(power, Ina3221);
    DEAD(power, Lm25066);
    DEAD(power, Axp2101);
    DEAD(power, Lc709203f);
    DEAD(power, Max17048);
    DeadBus bus;
    ad::power::Ade7953Source meter(bus, 1.0f, 1.0f);
    expect_dead("Ade7953", meter);
}

TEST(accelerometer_dead_bus) {
    DEAD(accelerometer, Adxl345);
    DEAD(accelerometer, Adxl362);
    DEAD(accelerometer, Bma150);
    DEAD(accelerometer, Bma180);
    DEAD(accelerometer, Lis3dh);
    DEAD(accelerometer, Mma8451q);
    DEAD(accelerometer, Fxos8700);
    DeadBus accel, mag;
    ad::accelerometer::Lsm303Source lsm(accel, mag);
    expect_dead("Lsm303", lsm);
}

TEST(gyroscope_dead_bus) {
    DEAD(gyroscope, Fxas21002c);
    DEAD(gyroscope, L3gd20h);
    DEAD(gyroscope, L3g4200d);
    DEAD(gyroscope, Itg3200);
}

TEST(magnetometer_dead_bus) {
    DEAD(magnetometer, Ak8975);
    DEAD(magnetometer, Ist8310);
    DEAD(magnetometer, Mag3110);
    DEAD(magnetometer, Hmc5883l);
}

TEST(imu_dead_bus) {
    DEAD(imu, Icm20948);
    DEAD(imu, Lsm6dsl);
    DEAD(imu, Mpu6050);
    DEAD(imu, Mpu9250);
    DEAD(imu, Mpu9255);
    DEAD(imu, Qmi8658a);
    DEAD(imu, Bno055);
}

TEST(imu_mag_sources_with_probe) {
    DeadBus bus, mag;
    {
        ad::Probe<RegisterConnection> probe(bus);
        ICM20948Full drv(probe);
        ad::imu::Icm20948MagSource src(drv, probe);
        CHECK(src.quantity_count() == 3);
        expect_dead("Icm20948Mag", src);
    }
    {
        ad::Probe<RegisterConnection> probe(bus);
        MPU9250Full drv(probe, mag);
        ad::imu::Mpu9250MagSource src(drv, probe);
        expect_dead("Mpu9250Mag", src);
    }
    {
        ad::Probe<RegisterConnection> probe(bus);
        MPU9255Full drv(probe, mag);
        ad::imu::Mpu9255MagSource src(drv, probe);
        expect_dead("Mpu9255Mag", src);
    }
}

TEST(tof_dead_bus) {
    DEAD(tof, Vl53l0x);
    DEAD(tof, Vl53l1x);
    DEAD(tof, Vl6180x);
}

// The real TMP102 driver on a fake register file: value, unit, failure and recovery.
TEST(tmp102_end_to_end) {
    WordBus bus;
    bus.regs[0x00] = 25 * 16 << 4;  // 25 °C, 12 bit, left-justified
    ad::temperature::Tmp102Source src(bus);
    ScalarChannel t = src.channel(Quantity::TEMPERATURE);
    Reading r = t.read();
    CHECK(r.quality == Quality::OK);
    CHECK(fabs(r.scalar() - 298.15) < 0.01);
    bus.plugged = false;
    r = t.read();
    CHECK(r.quality == Quality::ERROR && r.error == ErrorCode::BUS);
    bus.plugged = true;
    CHECK(t.read().quality == Quality::OK);
}

TEST(wrapped_driver_with_probe_sees_failures) {
    WordBus bus;
    ad::Probe<RegisterConnection> probe(bus);
    TMP102Full drv(probe);
    ad::detail::ChipSource<ad::temperature::Tmp102Chip<TMP102Minimal>> src(drv, probe);
    CHECK(src.read_at(0).quality == Quality::OK);
    bus.plugged = false;
    CHECK(src.read_at(0).error == ErrorCode::BUS);
}

int main() { return run_tests(); }
