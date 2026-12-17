package adapters_test

import (
	"errors"
	"fmt"
	"math"
	"testing"

	dg "github.com/tuhde/Periph/go/periph/chips/gas"
	ph "github.com/tuhde/Periph/go/periph/chips/humidity"
	dp "github.com/tuhde/Periph/go/periph/chips/pressure"
	pt "github.com/tuhde/Periph/go/periph/chips/temperature"
	dtof "github.com/tuhde/Periph/go/periph/chips/tof"
	"github.com/tuhde/Periph/go/periph/connection"
	sensors "github.com/tuhde/periph-sensors/go"
	"github.com/tuhde/periph-sensors/go/adapters/accelerometer"
	"github.com/tuhde/periph-sensors/go/adapters/environmental"
	"github.com/tuhde/periph-sensors/go/adapters/gas"
	"github.com/tuhde/periph-sensors/go/adapters/gyroscope"
	"github.com/tuhde/periph-sensors/go/adapters/humidity"
	"github.com/tuhde/periph-sensors/go/adapters/imu"
	"github.com/tuhde/periph-sensors/go/adapters/light"
	"github.com/tuhde/periph-sensors/go/adapters/magnetometer"
	"github.com/tuhde/periph-sensors/go/adapters/power"
	"github.com/tuhde/periph-sensors/go/adapters/pressure"
	"github.com/tuhde/periph-sensors/go/adapters/temperature"
	"github.com/tuhde/periph-sensors/go/adapters/tof"
)

// The stub drivers return fixed values, or err if it is set.

// th returns (a, b).
type th struct {
	a, b float32
	err  error
}

func (s *th) Read() (float32, float32, error) { return s.a, s.b, s.err }

// f32 implements every niladic float32 getter the adapters call, returning its field.
type f32 struct {
	t, h, p, lux, v, shunt, i, w, pct float32
	err                               error
}

func (s *f32) Temperature() (float32, error)           { return s.t, s.err }
func (s *f32) ReadTemperature() (float32, error)       { return s.t, s.err }
func (s *f32) ReadObjectTemperature() (float32, error) { return s.t, s.err }
func (s *f32) ObjectTemperature() (float32, error)     { return s.t, s.err }
func (s *f32) DieTemperature() (float32, error)        { return s.t + 1, s.err }
func (s *f32) Humidity() (float32, error)              { return s.h, s.err }
func (s *f32) Pressure() (float32, error)              { return s.p, s.err }
func (s *f32) ReadPressure() (float32, error)          { return s.p, s.err }
func (s *f32) Lux() (float32, error)                   { return s.lux, s.err }
func (s *f32) ReadLux() (float32, error)               { return s.lux, s.err }
func (s *f32) ReadUVAIrradiance() (float32, error)     { return s.lux, s.err }
func (s *f32) ReadUVBIrradiance() (float32, error)     { return s.lux + 1, s.err }
func (s *f32) Voltage() (float32, error)               { return s.v, s.err }
func (s *f32) ShuntVoltage() (float32, error)          { return s.shunt, s.err }
func (s *f32) Current() (float32, error)               { return s.i, s.err }
func (s *f32) Power() (float32, error)                 { return s.w, s.err }
func (s *f32) Percent() (float32, error)               { return s.pct, s.err }

// f64 is the same for the drivers that return float64.
type f64 struct {
	t, p, lux, v, vout, i, w, wh float64
	pct                          int
	err                          error
}

func (s *f64) Temperature() (float64, error)     { return s.t, s.err }
func (s *f64) ReadTemperature() (float64, error) { return s.t, s.err }
func (s *f64) Pressure() (float64, error)        { return s.p, s.err }
func (s *f64) ReadPressure() (float64, error)    { return s.p, s.err }
func (s *f64) Lux() (float64, error)             { return s.lux, s.err }
func (s *f64) Voltage() (float64, error)         { return s.v, s.err }
func (s *f64) VoltageIn() (float64, error)       { return s.v, s.err }
func (s *f64) VoltageOut() (float64, error)      { return s.vout, s.err }
func (s *f64) BatteryVoltage() (float64, error)  { return s.v, s.err }
func (s *f64) BatteryPercent() (int, error)      { return s.pct, s.err }
func (s *f64) Current() (float64, error)         { return s.i, s.err }
func (s *f64) Power() (float64, error)           { return s.w, s.err }
func (s *f64) ActivePower() (float64, error)     { return s.w, s.err }
func (s *f64) ActiveEnergy() (float64, error)    { return s.wh, s.err }

// vec implements the float32 vector getters; the second one of a chip returns b.
type vec struct {
	a, b, c [3]float32
	err     error
}

func (s *vec) get(v [3]float32) (float32, float32, float32, error) { return v[0], v[1], v[2], s.err }
func (s *vec) Read() (float32, float32, float32, error)            { return s.get(s.a) }
func (s *vec) ReadAccel() (float32, float32, float32, error)       { return s.get(s.a) }
func (s *vec) ReadMag() (float32, float32, float32, error)         { return s.get(s.b) }
func (s *vec) ReadAcceleration() (float32, float32, float32, error) {
	return s.get(s.a)
}
func (s *vec) ReadMagnetic() (float32, float32, float32, error)  { return s.get(s.b) }
func (s *vec) AngularRate() (float32, float32, float32, error)   { return s.get(s.a) }
func (s *vec) ReadGyro() (float32, float32, float32, error)      { return s.get(s.a) }
func (s *vec) Accel() (float32, float32, float32, error)         { return s.get(s.a) }
func (s *vec) Gyro() (float32, float32, float32, error)          { return s.get(s.b) }
func (s *vec) Mag() (float32, float32, float32, error)           { return s.get(s.c) }
func (s *vec) Acceleration() (float32, float32, float32, error)  { return s.get(s.a) }
func (s *vec) MagneticField() (float32, float32, float32, error) { return s.get(s.b) }

// gyroVec has Gyro as its primary value.
type gyroVec struct{ vec }

func (s *gyroVec) Gyro() (float32, float32, float32, error) { return s.get(s.a) }

type vec64 struct {
	a   [3]float64
	err error
}

func (s *vec64) Read() (float64, float64, float64, error)      { return s.a[0], s.a[1], s.a[2], s.err }
func (s *vec64) ReadField() (float64, float64, float64, error) { return s.a[0], s.a[1], s.a[2], s.err }
func (s *vec64) MagneticField() (float64, float64, float64, error) {
	return s.a[0], s.a[1], s.a[2], s.err
}

type scalar32 struct {
	v   float32
	err error
}

func (s *scalar32) Read() (float32, error) { return s.v, s.err }

type reader[T any] struct {
	v   T
	err error
}

func (s *reader[T]) Read() (T, error) { return s.v, s.err }

type ina3221 struct{ err error }

func (s *ina3221) Voltage(ch uint8) (float32, error) { return float32(ch), s.err }
func (s *ina3221) Current(ch uint8) (float32, error) { return float32(ch) + 10, s.err }
func (s *ina3221) Power(ch uint8) (float32, error)   { return float32(ch) + 20, s.err }

type veml6070 struct{ err error }

func (s *veml6070) ReadIrradiance(rset float32) (float32, error) { return rset / 100, s.err }

type ens160 struct {
	status  int
	readErr error
	err     error
}

func (s *ens160) Status() (int, error) { return s.status, s.err }
func (s *ens160) ReadAirQuality() (int, float32, float32, error) {
	return 1, 200, 450, s.readErr
}

type vl53 struct {
	valid bool
	err   error
}

func (s *vl53) Distance() (uint16, error) { return 1234, s.err }
func (s *vl53) RangeValid() bool          { return s.valid }

type vl6180 struct{ err error }

func (s *vl6180) ReadRange() (uint8, error) { return 87, s.err }

type mlx90640 struct{ err error }

func (s *mlx90640) ReadFrame() ([]float32, error) {
	f := make([]float32, 768)
	f[0] = float32(math.NaN())
	f[767] = 30
	return f, s.err
}
func (s *mlx90640) ReadAmbient() (float32, error) { return 25, s.err }

type want struct {
	q       sensors.Quantity
	channel string
	values  []float64 // one for a scalar, three for a vector
}

func s(q sensors.Quantity, channel string, v float64) want { return want{q, channel, []float64{v}} }
func v(q sensors.Quantity, x, y, z float64) want           { return want{q, "", []float64{x, y, z}} }

func near(got sensors.Float, want float64) bool {
	return math.Abs(float64(got)-want) <= 1e-6+1e-6*math.Abs(want)
}

func check(t *testing.T, name string, sensor sensors.Sensor, interval float64, wants ...want) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		if sensor.MinInterval() != interval {
			t.Errorf("MinInterval %v, want %v", sensor.MinInterval(), interval)
		}
		rs := sensor.ReadAll()
		if len(rs) != len(wants) || len(sensor.Quantities()) != len(wants) {
			t.Fatalf("%d readings, want %d", len(rs), len(wants))
		}
		for i, w := range wants {
			r := rs[i]
			if r.Quantity != w.q || r.Channel != w.channel || r.Quality != sensors.OK {
				t.Fatalf("reading %d: %+v, want %v %q OK", i, r, w.q, w.channel)
			}
			got := []sensors.Float{r.Value}
			if len(w.values) == 3 {
				got = r.Vector[:]
			}
			for j := range w.values {
				if !near(got[j], w.values[j]) {
					t.Errorf("reading %d (%v %q): got %v, want %v", i, w.q, w.channel, got, w.values)
					break
				}
			}
		}
	})
}

const (
	T   = sensors.Temperature
	H   = sensors.HumidityRel
	P   = sensors.Pressure
	L   = sensors.Illuminance
	E   = sensors.Irradiance
	A   = sensors.Acceleration
	W   = sensors.AngularRate
	M   = sensors.MagneticFlux
	D   = sensors.Distance
	U   = sensors.Voltage
	I   = sensors.Current
	PW  = sensors.Power
	EN  = sensors.Energy
	CO2 = sensors.CO2
	VOC = sensors.TVOC
	VM  = sensors.TVOCMass
	PM  = sensors.PMMass
	SOC = sensors.ChargeState
	eq  = "equivalent"
	g   = 9.80665
)

func TestHumidityAndEnvironmental(t *testing.T) {
	d := &th{a: 20, b: 50}
	ws := []want{s(T, "", 293.15), s(H, "", 0.5)}
	check(t, "DHT11", humidity.NewDht11SourceFromDriver(d), 2, ws...)
	check(t, "HDC1008", humidity.NewHdc1008SourceFromDriver(d), 0, ws...)
	check(t, "HDC1080", humidity.NewHdc1080SourceFromDriver(d), 0, ws...)
	check(t, "HS30xx", humidity.NewHs30xxSourceFromDriver(d), 0, ws...)
	check(t, "HS40xx", humidity.NewHs40xxSourceFromDriver(d), 0, ws...)
	check(t, "HTS221", humidity.NewHts221SourceFromDriver(d), 0, ws...)
	check(t, "HTU21DF", humidity.NewHtu21dfSourceFromDriver(d), 0, ws...)
	check(t, "HTU31D", humidity.NewHtu31dSourceFromDriver(d), 0, ws...)
	check(t, "SHT31", humidity.NewSht31SourceFromDriver(d), 0, ws...)
	check(t, "SHTC3", humidity.NewShtc3SourceFromDriver(d), 0, ws...)
	check(t, "Si7021", humidity.NewSi7021SourceFromDriver(d), 0, ws...)
	check(t, "AHT10", environmental.NewAht10SourceFromDriver(d), 1, ws...)
	check(t, "AHT20", environmental.NewAht20SourceFromDriver(d), 1, ws...)
	check(t, "AHT21", environmental.NewAht21SourceFromDriver(d), 1, ws...)
	check(t, "AM2315", environmental.NewAm2315SourceFromDriver(d), 2, ws...)
	check(t, "AM2320", environmental.NewAm2320SourceFromDriver(d), 2, ws...)
	b := &f32{t: 20, h: 50, p: 1013}
	bs := []want{s(T, "", 293.15), s(H, "", 0.5), s(P, "", 101300)}
	check(t, "BME280", environmental.NewBme280SourceFromDriver(b), 0, bs...)
	check(t, "BME680", environmental.NewBme680SourceFromDriver(b), 0, bs...)
	check(t, "BME688", environmental.NewBme688SourceFromDriver(b), 0, bs...)
}

func TestPressure(t *testing.T) {
	pa, hpa, d64 := &f32{t: 20, p: 101300}, &f32{t: 20, p: 1013}, &f64{t: 20, p: 101300}
	ws := []want{s(P, "", 101300), s(T, "", 293.15)}
	check(t, "BMP085", pressure.NewBmp085SourceFromDriver(d64), 0, ws...)
	check(t, "BMP180", pressure.NewBmp180SourceFromDriver(d64), 0, ws...)
	check(t, "BMP280", pressure.NewBmp280SourceFromDriver(hpa), 0, ws...)
	check(t, "BMP384", pressure.NewBmp384SourceFromDriver(hpa), 0, ws...)
	check(t, "BMP581", pressure.NewBmp581SourceFromDriver(pa), 0, ws...)
	check(t, "LPS22DF", pressure.NewLps22dfSourceFromDriver(pa), 0, ws...)
	check(t, "LPS22HB", pressure.NewLps22hbSourceFromDriver(pa), 0, ws...)
	check(t, "LPS28DFW", pressure.NewLps28dfwSourceFromDriver(hpa), 0, ws...)
	check(t, "LPS33HW", pressure.NewLps33hwSourceFromDriver(pa), 0, ws...)
	check(t, "MPL115A2", pressure.NewMpl115a2SourceFromDriver(d64), 0, ws...)
	check(t, "MPL3115A2", pressure.NewMpl3115a2SourceFromDriver(pa), 0, ws...)
	check(t, "MS5607", pressure.NewMs5607SourceFromDriver(&th{a: 20, b: 101300}), 0, ws...)
	check(t, "MS5611", pressure.NewMs5611SourceFromDriver(&th{a: 20, b: 101300}), 0, ws...)
	check(t, "SPL06", pressure.NewSpl06SourceFromDriver(&reader[dp.SPL06Measurement]{v: dp.SPL06Measurement{TemperatureC: 20, PressurePa: 101300}}), 0, ws...)
}

func TestTemperature(t *testing.T) {
	d := &f32{t: 20}
	one := s(T, "", 293.15)
	check(t, "LM75B", temperature.NewLm75bSourceFromDriver(d), 0, one)
	check(t, "MCP9808", temperature.NewMcp9808SourceFromDriver(d), 0, one)
	check(t, "STDS75", temperature.NewStds75SourceFromDriver(d), 0, one)
	check(t, "TMP102", temperature.NewTmp102SourceFromDriver(d), 0, one)
	check(t, "TMP117", temperature.NewTmp117SourceFromDriver(d), 0, one)
	check(t, "MLX90614", temperature.NewMlx90614SourceFromDriver(d), 0, s(T, "object", 293.15))
	check(t, "MLX90632", temperature.NewMlx90632SourceFromDriver(&th{a: 30, b: 20}), 0, s(T, "object", 303.15), s(T, "ambient", 293.15))
	check(t, "TMP007", temperature.NewTmp007SourceFromDriver(d), 0, s(T, "object", 293.15), s(T, "die", 294.15))
}

func TestMLX90640(t *testing.T) {
	stub := &mlx90640{}
	src := temperature.NewMlx90640SourceFromDriver(stub)
	img := src.Image()
	r := img.ReadImage()
	if img.Width() != 32 || img.Height() != 24 || len(r.Image) != 768 || r.Quality != sensors.OK {
		t.Fatalf("got %+v", r)
	}
	if r.Image[0] == r.Image[0] || !near(r.Image[767], 303.15) {
		t.Fatalf("pixels %v %v", r.Image[0], r.Image[767])
	}
	amb, err := src.Channel(T, "ambient")
	if err != nil || !near(amb.Read().Value, 298.15) {
		t.Fatalf("ambient: %v", err)
	}
	if _, err := src.Channel(T, "object"); err == nil {
		t.Fatal("image handed out as a scalar channel")
	}
	stub.err = pt.ErrMLX90640Timeout
	if r := img.ReadImage(); r.Err != sensors.Timeout || r.Image != nil {
		t.Fatalf("timeout: %+v", r)
	}
}

func TestLight(t *testing.T) {
	d, one := &f32{lux: 123}, s(L, "", 123)
	check(t, "APDS9930", light.NewApds9930SourceFromDriver(&f64{lux: 123}), 0, one)
	check(t, "BH1750", light.NewBh1750SourceFromDriver(&scalar32{v: 123}), 0, one)
	check(t, "MAX44009", light.NewMax44009SourceFromDriver(d), 0, one)
	check(t, "TSL2561", light.NewTsl2561SourceFromDriver(d), 0, one)
	check(t, "TSL2591", light.NewTsl2591SourceFromDriver(&scalar32{v: 123}), 0, one)
	check(t, "VCNL4040", light.NewVcnl4040SourceFromDriver(d), 0, one)
	check(t, "VCNL4200", light.NewVcnl4200SourceFromDriver(d), 0, one)
	check(t, "VEML7700", light.NewVeml7700SourceFromDriver(d), 0, one)
	check(t, "VEML6075", light.NewVeml6075SourceFromDriver(d), 0, s(E, "uva", 123), s(E, "uvb", 124))
	src, err := light.NewVeml6070SourceFromDriver(&veml6070{}, 300)
	if err != nil {
		t.Fatal(err)
	}
	check(t, "VEML6070", src, 0, s(E, "uva", 3))
	if _, err := light.NewVeml6070SourceFromDriver(&veml6070{}, 0); err == nil {
		t.Fatal("rset 0 accepted")
	}
}

func TestMotion(t *testing.T) {
	a := &vec{a: [3]float32{1, 2, 3}, b: [3]float32{4, 5, 6}}
	acc := v(A, g, 2*g, 3*g)
	mag := v(M, 4e-6, 5e-6, 6e-6)
	check(t, "ADXL345", accelerometer.NewAdxl345SourceFromDriver(a), 0, acc)
	check(t, "ADXL362", accelerometer.NewAdxl362SourceFromDriver(a), 0, acc)
	check(t, "BMA150", accelerometer.NewBma150SourceFromDriver(a), 0, acc)
	check(t, "BMA180", accelerometer.NewBma180SourceFromDriver(a), 0, acc)
	check(t, "LIS3DH", accelerometer.NewLis3dhSourceFromDriver(&vec64{a: [3]float64{1, 2, 3}}), 0, acc)
	check(t, "MMA8451Q", accelerometer.NewMma8451qSourceFromDriver(a), 0, acc)
	check(t, "FXOS8700", accelerometer.NewFxos8700SourceFromDriver(a), 0, acc, mag)
	check(t, "LSM303", accelerometer.NewLsm303SourceFromDriver(a), 0, acc, mag)

	k := math.Pi / 180
	check(t, "FXAS21002C", gyroscope.NewFxas21002cSourceFromDriver(&gyroVec{*a}), 0, v(W, 1, 2, 3))
	check(t, "L3GD20H", gyroscope.NewL3gd20hSourceFromDriver(a), 0, v(W, 1, 2, 3))
	check(t, "L3G4200D", gyroscope.NewL3g4200dSourceFromDriver(a), 0, v(W, 1, 2, 3))
	check(t, "ITG3200", gyroscope.NewItg3200SourceFromDriver(a), 0, v(W, k, 2*k, 3*k))

	m := &vec64{a: [3]float64{10, 20, 30}}
	check(t, "AK8975", magnetometer.NewAk8975SourceFromDriver(m), 0, v(M, 10e-6, 20e-6, 30e-6))
	check(t, "IST8310", magnetometer.NewIst8310SourceFromDriver(m), 0, v(M, 10e-6, 20e-6, 30e-6))
	check(t, "MAG3110", magnetometer.NewMag3110SourceFromDriver(m), 0, v(M, 10e-6, 20e-6, 30e-6))
	check(t, "HMC5883L", magnetometer.NewHmc5883lSourceFromDriver(&vec64{a: [3]float64{1e-5, 2e-5, 3e-5}}), 0, v(M, 1e-5, 2e-5, 3e-5))
	over := magnetometer.NewHmc5883lSourceFromDriver(&vec64{a: [3]float64{1e-5, -1, 3e-5}})
	if r := over.ReadAll()[0]; r.Err != sensors.Range {
		t.Errorf("HMC5883L overflow: %+v", r)
	}

	c := &vec{a: [3]float32{1, 2, 3}, b: [3]float32{4, 5, 6}, c: [3]float32{7, 8, 9}}
	ag := []want{v(A, 1, 2, 3), v(W, 4, 5, 6)}
	check(t, "ICM20948", imu.NewIcm20948SourceFromDriver(c), 0, ag...)
	check(t, "LSM6DSL", imu.NewLsm6dslSourceFromDriver(c), 0, ag...)
	check(t, "MPU6050", imu.NewMpu6050SourceFromDriver(c), 0, ag...)
	check(t, "MPU9250", imu.NewMpu9250SourceFromDriver(c), 0, ag...)
	check(t, "MPU9255", imu.NewMpu9255SourceFromDriver(c), 0, ag...)
	check(t, "QMI8658A", imu.NewQmi8658aSourceFromDriver(c), 0, ag...)
	check(t, "BNO055", imu.NewBno055SourceFromDriver(c), 0, v(A, 1, 2, 3), mag)
	agm := append(ag, v(M, 7e-6, 8e-6, 9e-6))
	check(t, "ICM20948Mag", imu.NewIcm20948MagSourceFromDriver(c), 0, agm...)
	check(t, "MPU9250Mag", imu.NewMpu9250MagSourceFromDriver(c), 0, agm...)
	check(t, "MPU9255Mag", imu.NewMpu9255MagSourceFromDriver(c), 0, agm...)
}

func TestPower(t *testing.T) {
	d := &f32{t: 20, v: 12, shunt: 0.01, i: 2, w: 24, pct: 75}
	vip := []want{s(U, "", 12), s(I, "", 2), s(PW, "", 24)}
	shunt := []want{s(U, "", 12), s(U, "shunt", 0.01), s(I, "", 2), s(PW, "", 24)}
	check(t, "INA219", power.NewIna219SourceFromDriver(d), 0, shunt...)
	check(t, "INA226", power.NewIna226SourceFromDriver(d), 0, shunt...)
	check(t, "INA260", power.NewIna260SourceFromDriver(d), 0, vip...)
	check(t, "LTC4151", power.NewLtc4151SourceFromDriver(d), 0, vip...)
	check(t, "LM25066", power.NewLm25066SourceFromDriver(&f64{t: 20, v: 12, vout: 11.5, i: 2, w: 24}), 0,
		s(U, "", 12), s(U, "out", 11.5), s(I, "", 2), s(PW, "", 24), s(T, "internal", 293.15))
	check(t, "LC709203F", power.NewLc709203fSourceFromDriver(d), 0, s(U, "", 12), s(SOC, "", 0.75), s(T, "cell", 293.15))
	check(t, "MAX17048", power.NewMax17048SourceFromDriver(d), 0, s(U, "", 12), s(SOC, "", 0.75))
	check(t, "AXP2101", power.NewAxp2101SourceFromDriver(&f64{v: 3.9, pct: 75}), 0, s(U, "", 3.9), s(SOC, "", 0.75))
	var ws []want
	for n := 1; n <= 3; n++ {
		ch := fmt.Sprintf("ch%d", n)
		ws = append(ws, s(U, ch, float64(n)), s(I, ch, float64(n+10)), s(PW, ch, float64(n+20)))
	}
	check(t, "INA3221", power.NewIna3221SourceFromDriver(&ina3221{}), 0, ws...)

	e := &f64{v: 230, i: 2, w: 460, wh: 0.5}
	ade := power.NewAde7953SourceFromDriver(e)
	check(t, "ADE7953", ade, 0, s(U, "", 230), s(I, "", 2), s(PW, "", 460), s(EN, "", 1800))
	if r := ade.ReadAll()[3]; !near(r.Value, 3600) {
		t.Errorf("energy does not accumulate: %+v", r)
	}
}

func TestGas(t *testing.T) {
	co2 := func(ppm float64) want { return s(CO2, eq, ppm*1e-6) }
	check(t, "CCS811", gas.NewCcs811SourceFromDriver(&reader[dg.CCS811Measurement]{v: dg.CCS811Measurement{ECO2ppm: 450, TVOCppb: 200}}), 1, co2(450), s(VOC, "", 200e-9))
	check(t, "ENS160", gas.NewEns160SourceFromDriver(&ens160{}), 1, co2(450), s(VOC, "", 200e-9))
	check(t, "RRH46410", gas.NewRrh46410SourceFromDriver(&reader[dg.RRH46410Result]{v: dg.RRH46410Result{ECO2PPM: 450, TVOCMgM3: 0.3, WarmedUp: true}}), 3, co2(450), s(VM, "", 0.3e-6))
	check(t, "RRH62000", gas.NewRrh62000SourceFromDriver(&reader[dg.RRH62000Measurement]{v: dg.RRH62000Measurement{PM1UgM3: 1, PM2_5UgM3: 2.5, PM10UgM3: 10, TVOC: 300, ECO2Ppm: 450, TemperatureC: 20, HumidityRH: 50}}), 1,
		s(PM, "pm1", 1e-9), s(PM, "pm2_5", 2.5e-9), s(PM, "pm10", 10e-9), s(VM, "", 300e-9), co2(450), s(T, "", 293.15), s(H, "", 0.5))
	scd := []want{s(CO2, "", 600e-6), s(T, "", 293.15), s(H, "", 0.5)}
	check(t, "SCD30", gas.NewScd30SourceFromDriver(&reader[dg.SCD30Measurement]{v: dg.SCD30Measurement{CO2Ppm: 600, TemperatureC: 20, HumidityRH: 50}}), 2, scd...)
	check(t, "SCD40", gas.NewScd40SourceFromDriver(&reader[dg.SCD40Measurement]{v: dg.SCD40Measurement{CO2Ppm: 600, TemperatureC: 20, HumidityRH: 50}}), 5, scd...)
	check(t, "SCD41", gas.NewScd41SourceFromDriver(&reader[dg.SCD41Measurement]{v: dg.SCD41Measurement{CO2Ppm: 600, TemperatureC: 20, HumidityRH: 50}}), 5, scd...)
	check(t, "SPS30", gas.NewSps30SourceFromDriver(&reader[dg.SPS30Mass]{v: dg.SPS30Mass{PM1_0: 1, PM2_5: 2.5, PM4_0: 4, PM10: 10}}), 1,
		s(PM, "pm1", 1e-9), s(PM, "pm2_5", 2.5e-9), s(PM, "pm4", 4e-9), s(PM, "pm10", 10e-9))
}

func TestENS160Validity(t *testing.T) {
	for _, c := range []struct {
		stub    ens160
		quality sensors.Quality
		code    sensors.ErrorCode
	}{
		{ens160{status: 0}, sensors.OK, sensors.NoError},
		{ens160{status: 1}, sensors.Suspect, sensors.NoError},
		{ens160{status: 2}, sensors.Suspect, sensors.NoError},
		{ens160{status: 3}, sensors.Error, sensors.NotReady},
		{ens160{status: 1, readErr: errors.New("not valid")}, sensors.Error, sensors.NotReady},
		{ens160{status: 0, readErr: errors.New("nack")}, sensors.Error, sensors.Bus},
		{ens160{err: errors.New("nack")}, sensors.Error, sensors.Bus},
	} {
		stub := c.stub
		for _, r := range gas.NewEns160SourceFromDriver(&stub).ReadAll() {
			if r.Quality != c.quality || r.Err != c.code {
				t.Errorf("%+v: got %v/%v", c.stub, r.Quality, r.Err)
			}
		}
	}
}

func TestRRH46410WarmUp(t *testing.T) {
	src := gas.NewRrh46410SourceFromDriver(&reader[dg.RRH46410Result]{})
	for _, r := range src.ReadAll() {
		if r.Quality != sensors.Suspect {
			t.Errorf("got %+v", r)
		}
	}
}

func TestSGP30WarmUp(t *testing.T) {
	var now int64
	src := gas.NewSgp30SourceFromDriver(&reader[dg.SGP30Measurement]{v: dg.SGP30Measurement{CO2eqPpm: 400}})
	src.SetClock(func() int64 { return now })
	for _, step := range []struct {
		at int64
		q  sensors.Quality
	}{{0, sensors.Suspect}, {14999, sensors.Suspect}, {16000, sensors.OK}} {
		now = step.at
		if r := src.ReadAll()[0]; r.Quality != step.q {
			t.Fatalf("at %d: got %+v", now, r)
		}
	}
}

func TestToF(t *testing.T) {
	ok := &vl53{valid: true}
	check(t, "VL53L0X", tof.NewVl53l0xSourceFromDriver(ok), 0, s(D, "", 1.234))
	check(t, "VL53L1X", tof.NewVl53l1xSourceFromDriver(ok), 0, s(D, "", 1.234))
	check(t, "VL6180X", tof.NewVl6180xSourceFromDriver(&vl6180{}), 0, s(D, "", 0.087))
	if r := tof.NewVl53l0xSourceFromDriver(&vl53{}).ReadAll()[0]; r.Err != sensors.Range {
		t.Errorf("invalid range: %+v", r)
	}
	if r := tof.NewVl6180xSourceFromDriver(&vl6180{dtof.ErrVL6180XRange}).ReadAll()[0]; r.Err != sensors.Range {
		t.Errorf("VL6180X range error: %+v", r)
	}
}

func TestErrors(t *testing.T) {
	nack := errors.New("nack")
	for _, c := range []struct {
		name   string
		sensor sensors.Sensor
		code   sensors.ErrorCode
	}{
		{"bus", humidity.NewSht31SourceFromDriver(&th{err: nack}), sensors.Bus},
		{"sentinel", humidity.NewSht31SourceFromDriver(&th{err: ph.ErrSHT31Timeout}), sensors.Timeout},
		{"wrapped sentinel", humidity.NewSht31SourceFromDriver(&th{err: fmt.Errorf("x: %w", ph.ErrSHT31Timeout)}), sensors.Timeout},
		{"unsupported", environmental.NewBme280SourceFromDriver(&f32{err: errors.ErrUnsupported}), sensors.NotSupported},
		{"vector", accelerometer.NewLsm303SourceFromDriver(&vec{err: nack}), sensors.Bus},
		{"multi-channel", power.NewIna3221SourceFromDriver(&ina3221{nack}), sensors.Bus},
	} {
		for _, r := range c.sensor.ReadAll() {
			if r.Quality != sensors.Error || r.Err != c.code {
				t.Errorf("%s: got %+v", c.name, r)
			}
		}
	}
}

// End to end through real periph drivers on periph's mock connection.
func TestRealDrivers(t *testing.T) {
	conn := connection.NewMockConnection()
	conn.SetRegister(0x00, 0x19) // 25 °C
	conn.SetRegister(0x01, 0x00)
	src, err := temperature.NewLm75bSource(conn)
	if err != nil {
		t.Fatal(err)
	}
	if r := src.ReadAll()[0]; r.Quality != sensors.OK || !near(r.Value, 298.15) {
		t.Fatalf("LM75B: %+v", r)
	}
	conn.FailNextWrites(10, 0)
	if r := src.ReadAll()[0]; r.Quality != sensors.Error || r.Err != sensors.Bus {
		t.Fatalf("LM75B on a failing bus: %+v", r)
	}

	sht := connection.NewMockConnection()
	h, err := humidity.NewSht31Source(sht)
	if err != nil {
		t.Fatal(err)
	}
	frame := func(a, b uint16) []byte {
		x, y := []byte{byte(a >> 8), byte(a)}, []byte{byte(b >> 8), byte(b)}
		return append(append(x, ph.SHT31CRC8(x)), append(y, ph.SHT31CRC8(y))...)
	}
	sht.QueueRead(frame(0x6666, 0x8000)...)
	rs := h.ReadAll()
	if rs[0].Quality != sensors.OK || math.Abs(float64(rs[0].Value)-298.15) > 0.01 || math.Abs(float64(rs[1].Value)-0.5) > 0.001 {
		t.Fatalf("SHT31: %+v", rs)
	}
}
