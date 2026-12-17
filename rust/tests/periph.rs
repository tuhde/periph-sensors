//! The adapters against the real periph drivers, on a fake I2C bus. No hardware.
#![cfg(all(feature = "periph", feature = "std"))]

use core::convert::Infallible;
use std::cell::{Cell, RefCell};
use std::collections::HashMap;
use std::rc::Rc;

use embedded_hal::delay::DelayNs;
use embedded_hal::i2c::{self, I2c, Operation};
use embedded_hal::spi::{self, SpiDevice};
use periph_sensors::adapters::*;
use periph_sensors::{ErrorCode, Quality, Quantity, Sensor, Value};

#[derive(Debug)]
struct Nack;
impl i2c::Error for Nack {
    fn kind(&self) -> i2c::ErrorKind {
        i2c::ErrorKind::Other
    }
}
impl spi::Error for Nack {
    fn kind(&self) -> spi::ErrorKind {
        spi::ErrorKind::Other
    }
}

#[derive(Default)]
struct State {
    fill: u8,
    regs: HashMap<Vec<u8>, Vec<u8>>,
    selected: Vec<u8>,
    dead: bool,
    transactions: usize,
}

/// Answers a read with the bytes registered for the preceding write, else with `fill`.
#[derive(Clone, Default)]
struct Bus(Rc<RefCell<State>>);

impl Bus {
    fn new() -> Self {
        Self::default()
    }
    fn fill(self, byte: u8) -> Self {
        self.0.borrow_mut().fill = byte;
        self
    }
    fn reg(self, select: &[u8], value: &[u8]) -> Self {
        self.0
            .borrow_mut()
            .regs
            .insert(select.to_vec(), value.to_vec());
        self
    }
    fn kill(&self) {
        self.0.borrow_mut().dead = true;
    }
    fn transactions(&self) -> usize {
        self.0.borrow().transactions
    }
}

impl i2c::ErrorType for Bus {
    type Error = Nack;
}
impl I2c for Bus {
    fn transaction(&mut self, _: u8, operations: &mut [Operation<'_>]) -> Result<(), Nack> {
        let mut s = self.0.borrow_mut();
        s.transactions += 1;
        if s.dead {
            return Err(Nack);
        }
        for op in operations {
            match op {
                Operation::Write(w) => s.selected = w.to_vec(),
                Operation::Read(out) => {
                    let value = s.regs.get(&s.selected).cloned().unwrap_or_default();
                    let fill = s.fill;
                    for (i, b) in out.iter_mut().enumerate() {
                        *b = value.get(i).copied().unwrap_or(fill);
                    }
                }
            }
        }
        Ok(())
    }
}

#[derive(Clone, Default)]
struct Spi(Rc<Cell<bool>>);
impl spi::ErrorType for Spi {
    type Error = Nack;
}
impl SpiDevice for Spi {
    fn transaction(&mut self, ops: &mut [spi::Operation<'_, u8>]) -> Result<(), Nack> {
        if self.0.get() {
            return Err(Nack);
        }
        for op in ops {
            match op {
                spi::Operation::Read(out) => {
                    out.copy_from_slice(&[0xAD, 0x1D, 0xF2, 0, 0, 0, 0, 0][..out.len()])
                }
                spi::Operation::Transfer(out, _) => {
                    for (b, v) in out
                        .iter_mut()
                        .zip([0xAD, 0x1D, 0xF2].into_iter().chain(core::iter::repeat(0)))
                    {
                        *b = v;
                    }
                }
                spi::Operation::TransferInPlace(out) => {
                    let id = [0xAD, 0x1D, 0xF2];
                    let skip = out.len().saturating_sub(3);
                    for (b, v) in out[skip..].iter_mut().zip(id) {
                        *b = v;
                    }
                }
                _ => {}
            }
        }
        Ok(())
    }
}

#[derive(Clone, Copy)]
struct NoDelay;
impl DelayNs for NoDelay {
    fn delay_ns(&mut self, _: u32) {}
}

fn clock() -> u32 {
    1000
}

/// Construct a source on a live bus, unplug the bus and read once.
fn unplugged<S: Sensor, E: core::fmt::Debug>(
    bus: Bus,
    build: impl FnOnce(Bus) -> Result<S, E>,
) -> Result<(), String> {
    let handle = bus.clone();
    let outcome = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let mut source = build(bus).map_err(|e| format!("constructor failed: {e:?}"))?;
        handle.kill();
        let expected = source.quantities().to_vec();
        let readings = source.read();
        if readings.len() != expected.len() {
            return Err(format!(
                "{} readings for {} quantities",
                readings.len(),
                expected.len()
            ));
        }
        for (r, (q, c)) in readings.iter().zip(expected) {
            if (r.quantity, r.channel) != (q, c) {
                return Err(format!(
                    "reading is {:?}/{}, declared {q:?}/{c}",
                    r.quantity, r.channel
                ));
            }
            if r.quality != Quality::Error
                || !matches!(r.error, Some(ErrorCode::Bus | ErrorCode::Timeout))
            {
                return Err(format!(
                    "{q:?}/{c}: {:?} {:?} {:?}",
                    r.quality, r.error, r.value
                ));
            }
        }
        Ok(())
    }));
    outcome.unwrap_or_else(|_| Err("panicked".to_string()))
}

macro_rules! check {
    ($failures:ident, $name:literal, $bus:expr, |$b:ident| $build:expr) => {
        if let Err(e) = unplugged($bus, |$b| $build) {
            $failures.push(format!("{}: {e}", $name));
        }
    };
}

fn ok<S>(s: S) -> Result<S, Infallible> {
    Ok(s)
}

#[test]
fn every_source_reports_an_unplugged_bus() {
    use accelerometer::*;
    use environmental::*;
    use gas::*;
    use gyroscope::*;
    use humidity::*;
    use imu::*;
    use light::*;
    use magnetometer::*;
    use power::*;
    use pressure::*;
    use temperature::*;
    use tof::*;
    const A: u8 = 0x40;
    let d = NoDelay;
    let c = clock;
    let b = Bus::new;
    let mut f: Vec<String> = Vec::new();

    check!(f, "AHT10", b().fill(0x08), |i| Aht10Source::new(i, A, d, c));
    check!(f, "AHT20", b().fill(0x18), |i| Aht20Source::new(i, A, d, c));
    check!(f, "AHT21", b().fill(0x18), |i| Aht21Source::new(i, A, d, c));
    check!(f, "AM2315", b(), |i| Am2315Source::new(i, A, d, c));
    check!(f, "AM2320", b(), |i| Am2320Source::new(i, A, d, c));
    check!(f, "BME280", b(), |i| Bme280Source::new(i, A, c));
    check!(f, "BME680", b(), |i| Bme680Source::new(i, A, c));
    check!(f, "BME688", b(), |i| Bme688Source::new(i, A, c));

    check!(f, "HDC1008", b(), |i| Hdc1008Source::new(i, A, d, c));
    check!(f, "HDC1080", b(), |i| Hdc1080Source::new(i, A, d, c));
    check!(f, "HS30xx", b(), |i| Hs30xxSource::new(i, A, d, c));
    check!(f, "HS40xx", b(), |i| Hs40xxSource::new(i, A, d, c));
    check!(f, "HTS221", b().fill(0xBC), |i| Hts221Source::new(
        i, A, d, c
    ));
    check!(f, "HTU21DF", b().fill(0x02), |i| Htu21dfSource::new(
        i, A, d, c
    ));
    check!(f, "HTU31D", b(), |i| Htu31dSource::new(i, A, d, c));
    check!(f, "SHT31", b(), |i| Sht31Source::new(i, A, d, c));
    check!(
        f,
        "SHTC3",
        b().reg(&[0xEF, 0xC8], &[0x08, 0x07, 0x21]),
        |i| Shtc3Source::new(i, A, d, c)
    );
    check!(f, "Si7021", b(), |i| Si7021Source::new(i, A, d, c));

    check!(f, "BMP085", b().fill(0x11), |i| Bmp085Source::new(i, A, c));
    check!(f, "BMP180", b().fill(0x11), |i| Bmp180Source::new(i, A, c));
    check!(f, "BMP280", b(), |i| Bmp280Source::new(i, A, c));
    check!(f, "BMP384", b(), |i| Bmp384Source::new(i, A, c));
    check!(f, "BMP581", b().fill(0x02), |i| Bmp581Source::new(i, A, c));
    check!(f, "LPS22DF", b().reg(&[0x0F], &[0xB4]), |i| {
        Lps22dfSource::new(i, A, c)
    });
    check!(f, "LPS22HB", b().reg(&[0x0F], &[0xB1]), |i| {
        Lps22hbSource::new(i, A, c)
    });
    check!(f, "LPS28DFW", b().reg(&[0x0F], &[0xB4]), |i| {
        Lps28dfwSource::new(i, A, c)
    });
    check!(f, "MPL115A2", b(), |i| Mpl115a2Source::new(i, A, d, c));
    check!(f, "MPL3115A2", b().reg(&[0x0C], &[0xC4]), |i| {
        Mpl3115a2Source::new(i, A, d, c)
    });
    check!(f, "MS5607", b(), |i| Ms5607Source::new(i, A, d, c));
    check!(f, "MS5611", b(), |i| Ms5611Source::new(i, A, d, c));
    check!(f, "SPL06", b().fill(0xC0).reg(&[0x0D], &[0x10]), |i| {
        Spl06Source::new(i, A, d, c)
    });

    check!(f, "LM75B", b(), |i| Lm75bSource::new(i, A, c));
    check!(
        f,
        "MCP9808",
        b().reg(&[6], &[0x00, 0x54]).reg(&[7], &[0x04, 0x00]),
        |i| Mcp9808Source::new(i, A, c)
    );
    check!(f, "STDS75", b(), |i| Stds75Source::new(i, A, c));
    check!(f, "TMP102", b(), |i| Tmp102Source::new(i, A, c));
    check!(f, "TMP117", b().reg(&[0x0F], &[0x01, 0x17]), |i| {
        Tmp117Source::new(i, A, c)
    });
    check!(f, "MLX90614", b(), |i| Mlx90614Source::new(i, A, c));
    check!(f, "MLX90632", b(), |i| Mlx90632Source::new(i, A, d, c));
    check!(f, "TMP007", b().reg(&[0x1F], &[0x00, 0x78]), |i| {
        Tmp007Source::new(i, A, d, c)
    });
    check!(f, "MLX90640", b(), |i| ok(Mlx90640Source::new(i, A, d, c)));

    check!(f, "APDS9930", b(), |i| Apds9930Source::new(
        i,
        A,
        &mut NoDelay,
        c
    ));
    check!(f, "MAX44009", b(), |i| Max44009Source::new(i, A, c));
    check!(f, "BH1750", b(), |i| Bh1750Source::new(i, A, d, c));
    check!(f, "TSL2591", b(), |i| Tsl2591Source::new(i, A, d, c));
    check!(f, "TSL2561", b(), |i| Tsl2561Source::new(i, A, c));
    check!(f, "VEML7700", b(), |i| Veml7700Source::new(i, A, d, c));
    check!(f, "VCNL4040", b(), |i| Vcnl4040Source::new(i, A, d, c));
    check!(f, "VCNL4200", b(), |i| Vcnl4200Source::new(i, A, d, c));
    check!(f, "VEML6070", b(), |i| Veml6070Source::new(i, 270.0, c));
    check!(f, "VEML6075", b(), |i| Veml6075Source::new(i, A, d, c));

    check!(f, "CCS811", b(), |i| Ccs811Source::new(i, A, d, c));
    check!(f, "ENS160", b().reg(&[0x00], &[0x60, 0x01]), |i| {
        Ens160Source::new(i, A, c)
    });
    check!(f, "SGP30", b(), |i| Sgp30Source::new(i, A, d, c));
    check!(f, "RRH46410", b(), |i| Rrh46410Source::new(i, A, d, c));
    check!(f, "RRH62000", b(), |i| Rrh62000Source::new(i, A, d, c));
    check!(f, "SCD30", b(), |i| Scd30Source::new(i, A, d, c));
    check!(f, "SCD40", b(), |i| Scd40Source::new(i, A, d, c));
    check!(f, "SCD41", b(), |i| Scd41Source::new(i, A, d, c));
    check!(f, "SPS30", b(), |i| Sps30Source::new(i, A, d, c));

    check!(f, "INA219", b(), |i| Ina219Source::new(i, A, 0.1, 2.0, c));
    check!(f, "INA226", b(), |i| Ina226Source::new(i, A, 0.1, 0.8, c));
    check!(f, "INA260", b(), |i| Ina260Source::new(i, A, c));
    check!(f, "LTC4151", b(), |i| Ltc4151Source::new(i, A, 0.02, c));
    check!(f, "INA3221", b(), |i| Ina3221Source::new(i, A, 0.1, c));
    check!(f, "ADE7953", b(), |i| Ade7953Source::new(
        i,
        A,
        1.0,
        1.0,
        &mut NoDelay,
        c
    ));
    check!(f, "LM25066", b(), |i| Lm25066Source::new(
        i, A, 5.0, false, c
    ));
    check!(f, "AXP2101", b(), |i| Axp2101Source::new(i, A, c));
    check!(f, "LC709203F", b(), |i| Lc709203fSource::new(
        i,
        A,
        1000,
        1,
        &mut NoDelay,
        c
    ));
    check!(f, "MAX17048", b(), |i| Max17048Source::new(i, A, 1, c));

    check!(f, "ADXL345", b().reg(&[0x00], &[0xE5]), |i| {
        Adxl345Source::new(i, A, c)
    });
    check!(f, "BMA150", b().reg(&[0x00], &[0x02]), |i| {
        Bma150Source::new(i, A, c)
    });
    check!(f, "BMA180", b().reg(&[0x00], &[0x03]), |i| {
        Bma180Source::new(i, A, c)
    });
    check!(f, "MMA8451Q", b().reg(&[0x0D], &[0x1A]), |i| {
        Mma8451qSource::new(i, A, c)
    });
    check!(
        f,
        "LIS3DH",
        b().reg(&[0x0F], &[0x33]).reg(&[0x8F], &[0x33]),
        |i| Lis3dhSource::new(i, A, d, c)
    );
    check!(f, "FXOS8700", b().reg(&[0x0D], &[0xC7]), |i| {
        Fxos8700Source::new(i, A, d, c)
    });
    check!(
        f,
        "LSM303",
        b().reg(&[0x0A], &[0x48, 0x34, 0x33])
            .reg(&[0x8A], &[0x48, 0x34, 0x33]),
        |i| Lsm303Source::new(i, c)
    );

    check!(f, "FXAS21002C", b().reg(&[0x0C], &[0xD7]), |i| {
        Fxas21002cSource::new(i, A, d, c)
    });
    check!(
        f,
        "L3GD20H",
        b().reg(&[0x0F], &[0xD7]).reg(&[0x8F], &[0xD7]),
        |i| L3gd20hSource::new(i, A, c)
    );
    check!(
        f,
        "L3G4200D",
        b().reg(&[0x0F], &[0xD3]).reg(&[0x8F], &[0xD3]),
        |i| L3g4200dSource::new(i, A, c)
    );
    check!(f, "ITG3200", b(), |i| Itg3200Source::new(i, A, d, c));

    check!(f, "AK8975", b(), |i| Ak8975Source::new(i, A, d, c));
    check!(f, "IST8310", b(), |i| Ist8310Source::new(i, A, d, c));
    check!(f, "MAG3110", b(), |i| Mag3110Source::new(i, A, d, c));
    check!(f, "HMC5883L", b(), |i| Hmc5883lSource::new(i, A, c));

    check!(f, "ICM20948", b().reg(&[0x00], &[0xEA]), |i| {
        Icm20948Source::new(i, A, &mut NoDelay, c)
    });
    check!(f, "LSM6DSL", b().reg(&[0x0F], &[0x6A]), |i| {
        Lsm6dslSource::new(i, A, &mut NoDelay, c)
    });
    check!(f, "MPU6050", b().reg(&[0x75], &[0x68]), |i| {
        Mpu6050Source::new(i, A, &mut NoDelay, c)
    });
    check!(f, "MPU9250", b().reg(&[0x75], &[0x71]), |i| {
        Mpu9250Source::new(i, A, &mut NoDelay, c)
    });
    check!(f, "MPU9255", b().reg(&[0x75], &[0x73]), |i| {
        Mpu9255Source::new(i, A, &mut NoDelay, c)
    });
    check!(f, "QMI8658A", b().reg(&[0x00], &[0x05]), |i| {
        Qmi8658aSource::new(i, A, &mut NoDelay, c)
    });
    check!(f, "BNO055", b().reg(&[0x00], &[0xA0]), |i| {
        Bno055Source::new(i, A, &mut NoDelay, c)
    });

    check!(f, "VL6180X", b(), |i| Vl6180xSource::new(i, A, d, c));
    check!(
        f,
        "VL53L0X",
        b().reg(&[0xC0], &[0xEE])
            .reg(&[0x83], &[0x01])
            .reg(&[0x13], &[0x07])
            .reg(&[0x01], &[0x80])
            .reg(&[0x70], &[0x04])
            .reg(&[0x71], &[0x02, 0xFF]),
        |i| Vl53l0xSource::new(i, A, d, c)
    );
    check!(
        f,
        "VL53L1X",
        b().reg(&[0x00, 0xE5], &[0x01])
            .reg(&[0x01, 0x0F], &[0xEA, 0xCC]),
        |i| Vl53l1xSource::new(i, A, d, c)
    );

    assert!(f.is_empty(), "\n{}", f.join("\n"));
}

#[test]
fn adxl362_reports_an_unplugged_bus() {
    let spi = Spi::default();
    let mut source = accelerometer::Adxl362Source::new(spi.clone(), clock).unwrap();
    spi.0.set(true);
    assert_eq!(source.read()[0].error, Some(ErrorCode::Bus));
}

#[test]
fn celsius_becomes_kelvin() {
    let bus = Bus::new().reg(&[0x00], &[0x19, 0x00]);
    let mut source = temperature::Lm75bSource::new(bus, 0x48, clock).unwrap();
    let r = source.read()[0];
    assert_eq!(
        (r.quantity, r.quality, r.t_ms),
        (Quantity::Temperature, Quality::Ok, 1000)
    );
    let Value::Scalar(k) = r.value else { panic!() };
    assert!((k - 298.15).abs() < 1e-3, "{k}");
}

#[test]
fn channels_of_ina3221() {
    let mut source = power::Ina3221Source::new(Bus::new(), 0x40, 0.1, clock).unwrap();
    let got: Vec<_> = source
        .read()
        .iter()
        .map(|r| (r.quantity, r.channel))
        .collect();
    let mut want = Vec::new();
    for ch in ["ch1", "ch2", "ch3"] {
        for q in [Quantity::Voltage, Quantity::Current, Quantity::Power] {
            want.push((q, ch));
        }
    }
    assert_eq!(got, want);
}

#[test]
fn reads_within_min_interval_come_from_the_cache() {
    let now = Cell::new(10_000u32);
    let bus = Bus::new();
    let mut source =
        environmental::Am2320Source::new(bus.clone(), 0x5C, NoDelay, || now.get()).unwrap();
    assert_eq!(source.min_interval(), 2.0);
    source.read();
    let first = bus.transactions();
    assert!(first > 0);
    now.set(11_999);
    assert_eq!(source.read()[0].t_ms, 10_000);
    assert_eq!(bus.transactions(), first);
    now.set(12_000);
    assert_eq!(source.read()[0].t_ms, 12_000);
    assert!(bus.transactions() > first);
}

#[test]
fn a_failure_is_cached_too() {
    let bus = Bus::new();
    bus.kill();
    let mut source = environmental::Am2320Source::new(bus.clone(), 0x5C, NoDelay, clock).unwrap();
    source.read();
    let first = bus.transactions();
    assert_eq!(source.read()[0].quality, Quality::Error);
    assert_eq!(bus.transactions(), first);
}

/// A chip whose measurement is given by the test, to exercise `ChipSource` itself.
struct Scripted;
impl Chip<Result<f32, ErrorCode>, (), 2> for Scripted {
    const QUANTITIES: [(Quantity, &'static str); 2] = [
        (Quantity::Temperature, "object"),
        (Quantity::Temperature, "die"),
    ];
    const MIN_INTERVAL_MS: u32 = 0;
    fn measure(driver: &mut Result<f32, ErrorCode>, _: &mut (), _: u32) -> Measured<2> {
        let v = (*driver)?;
        Ok((
            [Value::Scalar(v.into()), Value::Scalar(300.0)],
            Quality::Suspect,
        ))
    }
}

#[test]
fn nan_fails_only_its_own_reading() {
    let mut source =
        ChipSource::<Scripted, _, (), _, 2>::from_driver(Ok::<f32, ErrorCode>(f32::NAN), clock);
    let r = source.read();
    assert_eq!(
        (r[0].quality, r[0].error),
        (Quality::Error, Some(ErrorCode::Range))
    );
    assert_eq!((r[1].quality, r[1].error), (Quality::Suspect, None));
}

#[test]
fn a_measurement_error_fails_every_reading() {
    let mut source =
        ChipSource::<Scripted, _, (), _, 2>::from_driver(Err::<f32, _>(ErrorCode::NotReady), clock);
    assert!(source
        .read()
        .iter()
        .all(|r| r.error == Some(ErrorCode::NotReady)));
}
