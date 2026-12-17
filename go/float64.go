//go:build !periph_sensors_float32

package sensors

// Float is the type of all measured values: float64, or float32 with the build tag
// periph_sensors_float32.
type Float = float64
