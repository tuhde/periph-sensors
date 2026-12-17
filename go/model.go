// Package sensors is the Minimal stage of periph-sensors: quantities and readings, the
// source interfaces, a mock source, the Ema and Median filters and the pollers.
//
// The Full stage is in the subpackage full, and the sources for the periph chip drivers
// are in the subpackages of adapters. This package does not import periph.
package sensors

import (
	"math"
	"time"
)

// Quantity is a physical quantity. Values are always in the SI unit given here.
type Quantity uint8

// The quantities and their units. Acceleration, AngularRate and MagneticFlux are vectors.
const (
	Temperature  Quantity = iota // K
	HumidityRel                  // ratio 0..1
	Pressure                     // Pa
	Illuminance                  // lx
	Irradiance                   // W/m²
	Acceleration                 // m/s², vector
	AngularRate                  // rad/s, vector
	MagneticFlux                 // T, vector
	Distance                     // m
	Voltage                      // V
	Current                      // A
	Power                        // W
	Energy                       // J
	CO2                          // mol/mol
	TVOC                         // mol/mol
	TVOCMass                     // kg/m³
	PMMass                       // kg/m³
	ChargeState                  // ratio 0..1
)

// String returns the name of the quantity as written in the specification.
func (q Quantity) String() string {
	switch q {
	case Temperature:
		return "TEMPERATURE"
	case HumidityRel:
		return "HUMIDITY_REL"
	case Pressure:
		return "PRESSURE"
	case Illuminance:
		return "ILLUMINANCE"
	case Irradiance:
		return "IRRADIANCE"
	case Acceleration:
		return "ACCELERATION"
	case AngularRate:
		return "ANGULAR_RATE"
	case MagneticFlux:
		return "MAGNETIC_FLUX"
	case Distance:
		return "DISTANCE"
	case Voltage:
		return "VOLTAGE"
	case Current:
		return "CURRENT"
	case Power:
		return "POWER"
	case Energy:
		return "ENERGY"
	case CO2:
		return "CO2"
	case TVOC:
		return "TVOC"
	case TVOCMass:
		return "TVOC_MASS"
	case PMMass:
		return "PM_MASS"
	case ChargeState:
		return "CHARGE_STATE"
	}
	return "UNKNOWN"
}

// IsVector reports whether values of the quantity are 3-vectors.
func (q Quantity) IsVector() bool {
	return q == Acceleration || q == AngularRate || q == MagneticFlux
}

// Quality of a reading, ordered from best to worst, so max is "worst of".
type Quality uint8

// The qualities, best first.
const (
	OK Quality = iota
	Suspect
	Stale
	Error
)

// String returns the name of the quality as written in the specification.
func (q Quality) String() string {
	switch q {
	case OK:
		return "OK"
	case Suspect:
		return "SUSPECT"
	case Stale:
		return "STALE"
	case Error:
		return "ERROR"
	}
	return "UNKNOWN"
}

// Key is one (quantity, channel) pair that a source delivers. The primary value of a
// quantity has the empty channel.
type Key struct {
	Quantity Quantity
	Channel  string
}

// Reading is one measurement. Which of Value, Vector and Image holds the result follows
// from the source: scalar sources set Value, vector sources Vector, image sources Image.
// All of them are NaN (Image: nil) when Quality is Error.
type Reading struct {
	Value    Float
	Vector   [3]Float // x, y, z
	Image    []Float  // row-major; owned by the source and valid until its next read
	Quantity Quantity
	Channel  string
	TMs      int64 // monotonic milliseconds at acquisition
	Quality  Quality
	Err      ErrorCode // set when Quality is Error

	TWall          float64 // Unix time in seconds, valid if HasTWall
	HasTWall       bool
	Uncertainty    Float // 1 sigma in the unit of the value, valid if HasUncertainty
	HasUncertainty bool
}

// NaN returns a not-a-number Float.
func NaN() Float { return Float(math.NaN()) }

// ErrorReading returns a reading of quality Error for key, with NaN values.
func ErrorReading(key Key, tMs int64, code ErrorCode) Reading {
	n := NaN()
	return Reading{Value: n, Vector: [3]Float{n, n, n}, Quantity: key.Quantity,
		Channel: key.Channel, TMs: tMs, Quality: Error, Err: code}
}

var epoch = time.Now()

// TicksMs returns the current monotonic time in milliseconds. In Go it does not wrap
// within the lifetime of a program.
func TicksMs() int64 { return time.Since(epoch).Milliseconds() }

// TicksAdd returns t shifted by ms.
func TicksAdd(t, ms int64) int64 { return t + ms }

// TicksDiff returns the signed difference a - b.
func TicksDiff(a, b int64) int64 { return a - b }

// SleepMs blocks for ms milliseconds.
func SleepMs(ms int64) { time.Sleep(time.Duration(ms) * time.Millisecond) }

// Celsius converts kelvin to degrees Celsius, for display.
func Celsius(k Float) Float { return k - 273.15 }

// Kelvin converts degrees Celsius to kelvin.
func Kelvin(c Float) Float { return c + 273.15 }

// Percent converts a ratio to percent, for display.
func Percent(ratio Float) Float { return ratio * 100 }

// Hectopascal converts pascal to hectopascal, for display.
func Hectopascal(pa Float) Float { return pa / 100 }

// PPM converts a ratio to parts per million, for display.
func PPM(ratio Float) Float { return ratio * 1e6 }

// PPB converts a ratio to parts per billion, for display.
func PPB(ratio Float) Float { return ratio * 1e9 }

// UgPerM3 converts kg/m³ to µg/m³, for display.
func UgPerM3(kgM3 Float) Float { return kgM3 * 1e9 }
