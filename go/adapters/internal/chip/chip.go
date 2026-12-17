// Package chip is the shared implementation of the periph chip sources.
package chip

import (
	"errors"
	"math"

	sensors "github.com/tuhde/periph-sensors/go"
)

// Conv converts a driver value to SI as raw*Scale + Offset.
type Conv struct{ Scale, Offset float64 }

// The conversions of specs/adapters.md.
var (
	SI   = Conv{1, 0}
	C    = Conv{1, 273.15}
	Pct  = Conv{0.01, 0}
	HPa  = Conv{100, 0}
	G    = Conv{9.80665, 0}
	DPS  = Conv{math.Pi / 180, 0}
	UT   = Conv{1e-6, 0}
	MM   = Conv{0.001, 0}
	Wh   = Conv{3600, 0}
	PPM  = Conv{1e-6, 0}
	PPB  = Conv{1e-9, 0}
	UgM3 = Conv{1e-9, 0}
	MgM3 = Conv{1e-6, 0}
)

// Number is what the periph drivers return.
type Number interface {
	~float32 | ~float64 | ~int | ~uint8 | ~uint16
}

func fail(r *sensors.Reading, code sensors.ErrorCode) {
	*r = sensors.ErrorReading(sensors.Key{Quantity: r.Quantity, Channel: r.Channel}, r.TMs, code)
}

// Scalar stores raw, converted to SI. NaN becomes Error / Range.
func Scalar[T Number](r *sensors.Reading, raw T, c Conv) {
	v := float64(raw)
	if math.IsNaN(v) {
		fail(r, sensors.Range)
		return
	}
	r.Value = sensors.Float(v*c.Scale + c.Offset)
}

// Vector stores three axes, converted to SI. A NaN axis makes the reading Error / Range.
func Vector[T Number](r *sensors.Reading, x, y, z T, c Conv) {
	for i, raw := range [3]T{x, y, z} {
		v := float64(raw)
		if math.IsNaN(v) {
			fail(r, sensors.Range)
			return
		}
		r.Vector[i] = sensors.Float(v*c.Scale + c.Offset)
	}
}

// MarkSuspect lowers every OK reading to Suspect.
func MarkSuspect(out []sensors.Reading) {
	for i := range out {
		if out[i].Quality == sensors.OK {
			out[i].Quality = sensors.Suspect
		}
	}
}

// FailAll makes every reading an Error with the given code.
func FailAll(out []sensors.Reading, code sensors.ErrorCode) {
	for i := range out {
		fail(&out[i], code)
	}
}

// Source is embedded by every chip source.
type Source struct{ sensors.BaseSensor }

// Setup initialises the source. timeouts are the sentinel errors of the chip's driver
// that mean the device did not answer in time.
func (s *Source) Setup(keys []sensors.Key, minInterval float64, measure sensors.Measure, timeouts ...error) {
	if len(timeouts) > 0 {
		inner := measure
		measure = func(t int64, out []sensors.Reading) error {
			err := inner(t, out)
			if err == nil {
				return nil
			}
			for _, sentinel := range timeouts {
				if errors.Is(err, sentinel) {
					return sensors.Timeout
				}
			}
			return err
		}
	}
	s.Init(keys, minInterval, nil, measure)
}

// K is shorthand for a key on the primary channel.
func K(q sensors.Quantity) sensors.Key { return sensors.Key{Quantity: q} }

// KC is shorthand for a key on a named channel.
func KC(q sensors.Quantity, channel string) sensors.Key {
	return sensors.Key{Quantity: q, Channel: channel}
}
