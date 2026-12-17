// Package full is the Full stage of periph-sensors: the remaining filters, the fixed-point
// filters, RedundantSensor, DerivedSensor, Scheduler and StuckDetector.
//
// Window sizes are fixed at construction, where all buffers are allocated. Reading a
// source or updating a filter does not allocate.
package full

import (
	"errors"
	"math"

	sensors "github.com/tuhde/periph-sensors/go"
)

// Float is sensors.Float.
type Float = sensors.Float

func abs(x Float) Float { return Float(math.Abs(float64(x))) }

// window is a ring buffer of the last n samples.
type window struct {
	ring, scratch []Float
	pos, count    int
}

func newWindow(n int) (window, error) {
	if n < 1 {
		return window{}, errors.New("periph-sensors: n must be >= 1")
	}
	return window{ring: make([]Float, n), scratch: make([]Float, n)}, nil
}

func (w *window) push(x Float) {
	w.ring[w.pos] = x
	w.pos = (w.pos + 1) % len(w.ring)
	if w.count < len(w.ring) {
		w.count++
	}
}

func (w *window) reset() { w.pos, w.count = 0, 0 }

func (w *window) copied() []Float {
	s := w.scratch[:w.count]
	copy(s, w.ring)
	return s
}

// Mean is the arithmetic mean of the last n samples.
type Mean struct{ w window }

// NewMean returns a Mean over a window of n >= 1 samples.
func NewMean(n int) (*Mean, error) {
	w, err := newWindow(n)
	if err != nil {
		return nil, err
	}
	return &Mean{w}, nil
}

// Update implements sensors.Filter.
func (f *Mean) Update(x Float, _ int64) Float {
	if x != x {
		return x
	}
	f.w.push(x)
	var sum Float
	for _, v := range f.w.ring[:f.w.count] {
		sum += v
	}
	return sum / Float(f.w.count)
}

// Reset implements sensors.Filter.
func (f *Mean) Reset() { f.w.reset() }

// Suspect implements sensors.Filter.
func (f *Mean) Suspect() bool { return false }

// Filter wraps src; see sensors.Wrap.
func (f *Mean) Filter(src sensors.ScalarSource) sensors.ScalarSource { return sensors.Wrap(f, src) }

// TrimmedMean is the mean of the last n samples without the k lowest and k highest. While
// the window holds 2k samples or fewer, the output is the median.
type TrimmedMean struct {
	w window
	k int
}

// NewTrimmedMean returns a TrimmedMean with n >= 1 and k >= 0.
func NewTrimmedMean(n, k int) (*TrimmedMean, error) {
	if k < 0 {
		return nil, errors.New("periph-sensors: k must be >= 0")
	}
	w, err := newWindow(n)
	if err != nil {
		return nil, err
	}
	return &TrimmedMean{w, k}, nil
}

// Update implements sensors.Filter.
func (f *TrimmedMean) Update(x Float, _ int64) Float {
	if x != x {
		return x
	}
	f.w.push(x)
	s := f.w.copied()
	c := f.w.count
	if f.k >= (c+1)/2 {
		return sensors.MedianOf(s)
	}
	sensors.SortValues(s)
	var sum Float
	for _, v := range s[f.k : c-f.k] {
		sum += v
	}
	return sum / Float(c-2*f.k)
}

// Reset implements sensors.Filter.
func (f *TrimmedMean) Reset() { f.w.reset() }

// Suspect implements sensors.Filter.
func (f *TrimmedMean) Suspect() bool { return false }

// Filter wraps src; see sensors.Wrap.
func (f *TrimmedMean) Filter(src sensors.ScalarSource) sensors.ScalarSource {
	return sensors.Wrap(f, src)
}

// Hampel replaces outliers by the window median and marks them Suspect.
type Hampel struct {
	w                window
	nSigma, minSigma Float
	suspect          bool
}

// NewHampel returns a Hampel filter with the default threshold of 3 sigma and no lower
// bound of the sigma estimate.
func NewHampel(n int) (*Hampel, error) { return NewHampelWith(n, 3, 0) }

// NewHampelWith returns a Hampel filter. nSigma is the threshold in estimated standard
// deviations; minSigma is the lower bound of the estimate, about one step for quantised
// sensors. Both must be >= 0.
func NewHampelWith(n int, nSigma, minSigma Float) (*Hampel, error) {
	if !(nSigma >= 0 && minSigma >= 0) {
		return nil, errors.New("periph-sensors: nSigma and minSigma must be >= 0")
	}
	w, err := newWindow(n)
	if err != nil {
		return nil, err
	}
	return &Hampel{w: w, nSigma: nSigma, minSigma: minSigma}, nil
}

// Update implements sensors.Filter.
func (f *Hampel) Update(x Float, _ int64) Float {
	if x != x {
		return x
	}
	f.w.push(x)
	s := f.w.copied()
	m := sensors.MedianOf(s)
	for i, v := range s {
		s[i] = abs(v - m)
	}
	sigma := max(1.4826*sensors.MedianOf(s), f.minSigma)
	f.suspect = f.w.count >= 3 && abs(x-m) > f.nSigma*sigma
	if f.suspect {
		return m
	}
	return x
}

// Reset implements sensors.Filter.
func (f *Hampel) Reset() { f.w.reset(); f.suspect = false }

// Suspect implements sensors.Filter.
func (f *Hampel) Suspect() bool { return f.suspect }

// Filter wraps src; see sensors.Wrap.
func (f *Hampel) Filter(src sensors.ScalarSource) sensors.ScalarSource { return sensors.Wrap(f, src) }

// RateLimiter limits how fast the output follows the input.
type RateLimiter struct {
	rate, y Float
	t       int64
	has     bool
}

// NewRateLimiter returns a RateLimiter; maxRate is the largest change of the output per
// second, >= 0.
func NewRateLimiter(maxRate Float) (*RateLimiter, error) {
	if !(maxRate >= 0) {
		return nil, errors.New("periph-sensors: maxRate must be >= 0")
	}
	return &RateLimiter{rate: maxRate}, nil
}

// Update implements sensors.Filter.
func (f *RateLimiter) Update(x Float, tMs int64) Float {
	if x != x {
		return x
	}
	if !f.has {
		f.y, f.has = x, true
	} else {
		limit := f.rate * Float(max(0, sensors.TicksDiff(tMs, f.t))) / 1000
		f.y += max(-limit, min(limit, x-f.y))
	}
	f.t = tMs
	return f.y
}

// Reset implements sensors.Filter.
func (f *RateLimiter) Reset() { f.has = false }

// Suspect implements sensors.Filter.
func (f *RateLimiter) Suspect() bool { return false }

// Filter wraps src; see sensors.Wrap.
func (f *RateLimiter) Filter(src sensors.ScalarSource) sensors.ScalarSource {
	return sensors.Wrap(f, src)
}

// Deadband holds the output until the input differs from it by more than the width.
type Deadband struct {
	width, y Float
	has      bool
}

// NewDeadband returns a Deadband of the given width, >= 0.
func NewDeadband(width Float) (*Deadband, error) {
	if !(width >= 0) {
		return nil, errors.New("periph-sensors: width must be >= 0")
	}
	return &Deadband{width: width}, nil
}

// Update implements sensors.Filter.
func (f *Deadband) Update(x Float, _ int64) Float {
	if x != x {
		return x
	}
	if !f.has || abs(x-f.y) > f.width {
		f.y, f.has = x, true
	}
	return f.y
}

// Reset implements sensors.Filter.
func (f *Deadband) Reset() { f.has = false }

// Suspect implements sensors.Filter.
func (f *Deadband) Suspect() bool { return false }

// Filter wraps src; see sensors.Wrap.
func (f *Deadband) Filter(src sensors.ScalarSource) sensors.ScalarSource { return sensors.Wrap(f, src) }

// Hysteresis is a two-level switch: 1 at or above high, 0 at or below low, unchanged in
// between.
type Hysteresis struct {
	low, high, state Float
}

// NewHysteresis returns a Hysteresis with low <= high.
func NewHysteresis(low, high Float) (*Hysteresis, error) {
	if !(low <= high) {
		return nil, errors.New("periph-sensors: low must be <= high")
	}
	return &Hysteresis{low: low, high: high}, nil
}

// Update implements sensors.Filter.
func (f *Hysteresis) Update(x Float, _ int64) Float {
	if x != x {
		return x
	}
	if x >= f.high {
		f.state = 1
	} else if x <= f.low {
		f.state = 0
	}
	return f.state
}

// Reset implements sensors.Filter.
func (f *Hysteresis) Reset() { f.state = 0 }

// Suspect implements sensors.Filter.
func (f *Hysteresis) Suspect() bool { return false }

// Filter wraps src; see sensors.Wrap.
func (f *Hysteresis) Filter(src sensors.ScalarSource) sensors.ScalarSource {
	return sensors.Wrap(f, src)
}

// Stats keeps running statistics (Welford). The output is the input.
type Stats struct {
	count uint64
	// mean is relative to origin, the first sample: in float32 the variance of values
	// with a large offset (pressure in Pa) would otherwise drown in rounding.
	origin, mean, m2, min, max Float
}

// NewStats returns empty statistics.
func NewStats() *Stats { s := &Stats{}; s.Reset(); return s }

// Update implements sensors.Filter.
func (f *Stats) Update(x Float, _ int64) Float {
	if x != x {
		return x
	}
	if f.count == 0 {
		f.origin = x
	}
	f.count++
	v := x - f.origin
	d := v - f.mean
	f.mean += d / Float(f.count)
	f.m2 += d * (v - f.mean)
	if f.count == 1 {
		f.min, f.max = x, x
	} else {
		f.min, f.max = min(f.min, x), max(f.max, x)
	}
	return x
}

// Count is the number of samples.
func (f *Stats) Count() uint64 { return f.count }

// Mean is the arithmetic mean of the samples, 0 without samples.
func (f *Stats) Mean() Float { return f.origin + f.mean }

// Variance is the sample variance, 0 for fewer than two samples.
func (f *Stats) Variance() Float {
	if f.count < 2 {
		return 0
	}
	return f.m2 / Float(f.count-1)
}

// Min is the smallest sample, NaN without samples.
func (f *Stats) Min() Float { return f.min }

// Max is the largest sample, NaN without samples.
func (f *Stats) Max() Float { return f.max }

// Reset implements sensors.Filter.
func (f *Stats) Reset() { *f = Stats{min: sensors.NaN(), max: sensors.NaN()} }

// Suspect implements sensors.Filter.
func (f *Stats) Suspect() bool { return false }

// Filter wraps src; see sensors.Wrap.
func (f *Stats) Filter(src sensors.ScalarSource) sensors.ScalarSource { return sensors.Wrap(f, src) }

// Trend is the least-squares slope, per second, of the last n samples.
type Trend struct {
	w     window
	times []int64
}

// NewTrend returns a Trend over a window of n >= 1 samples.
func NewTrend(n int) (*Trend, error) {
	w, err := newWindow(n)
	if err != nil {
		return nil, err
	}
	return &Trend{w: w, times: make([]int64, n)}, nil
}

// Update implements sensors.Filter.
func (f *Trend) Update(x Float, tMs int64) Float {
	if x != x {
		return x
	}
	f.times[f.w.pos] = tMs
	f.w.push(x)
	c := f.w.count
	if c < 2 {
		return 0
	}
	oldest := f.times[0]
	if c == len(f.times) {
		oldest = f.times[f.w.pos]
	}
	var mt, mx Float
	for i := 0; i < c; i++ {
		mt += Float(sensors.TicksDiff(f.times[i], oldest)) / 1000
		mx += f.w.ring[i]
	}
	mt /= Float(c)
	mx /= Float(c)
	var num, den Float
	for i := 0; i < c; i++ {
		dt := Float(sensors.TicksDiff(f.times[i], oldest))/1000 - mt
		num += dt * (f.w.ring[i] - mx)
		den += dt * dt
	}
	if den == 0 {
		return 0
	}
	return num / den
}

// Reset implements sensors.Filter.
func (f *Trend) Reset() { f.w.reset() }

// Suspect implements sensors.Filter.
func (f *Trend) Suspect() bool { return false }

// Filter wraps src; see sensors.Wrap.
func (f *Trend) Filter(src sensors.ScalarSource) sensors.ScalarSource { return sensors.Wrap(f, src) }
