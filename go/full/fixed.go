package full

import (
	"errors"

	sensors "github.com/tuhde/periph-sensors/go"
)

// FixedFilter is a filter on int32 samples in a unit of the caller's choice (for example
// mK), for MCUs without an FPU.
type FixedFilter interface {
	Update(x int32, tMs int64) int32
	Reset()
}

// EmaFixed is an integer exponential moving average.
type EmaFixed struct {
	alpha, s int64
	has      bool
}

// NewEmaFixed returns an EmaFixed; alphaQ15 is alpha in Q15, 1..32768.
func NewEmaFixed(alphaQ15 int32) (*EmaFixed, error) {
	if alphaQ15 < 1 || alphaQ15 > 32768 {
		return nil, errors.New("periph-sensors: alphaQ15 must be in 1..32768")
	}
	return &EmaFixed{alpha: int64(alphaQ15)}, nil
}

// Update implements FixedFilter.
func (f *EmaFixed) Update(x int32, _ int64) int32 {
	if !f.has {
		f.s, f.has = int64(x)<<15, true
	} else {
		f.s += (f.alpha * (int64(x)<<15 - f.s)) >> 15
	}
	return int32((f.s + 16384) >> 15)
}

// Reset implements FixedFilter.
func (f *EmaFixed) Reset() { f.has = false }

type fixedWindow struct {
	ring, scratch []int32
	pos, count    int
}

func newFixedWindow(n int) (fixedWindow, error) {
	if n < 1 {
		return fixedWindow{}, errors.New("periph-sensors: n must be >= 1")
	}
	return fixedWindow{ring: make([]int32, n), scratch: make([]int32, n)}, nil
}

func (w *fixedWindow) push(x int32) {
	w.ring[w.pos] = x
	w.pos = (w.pos + 1) % len(w.ring)
	if w.count < len(w.ring) {
		w.count++
	}
}

// MeanFixed is the integer mean of the last n samples, halves rounded up.
type MeanFixed struct{ w fixedWindow }

// NewMeanFixed returns a MeanFixed over a window of n >= 1 samples.
func NewMeanFixed(n int) (*MeanFixed, error) {
	w, err := newFixedWindow(n)
	if err != nil {
		return nil, err
	}
	return &MeanFixed{w}, nil
}

// Update implements FixedFilter.
func (f *MeanFixed) Update(x int32, _ int64) int32 {
	f.w.push(x)
	var sum int64
	for _, v := range f.w.ring[:f.w.count] {
		sum += int64(v)
	}
	c := int64(f.w.count)
	return int32(floorDiv(2*sum+c, 2*c))
}

// Reset implements FixedFilter.
func (f *MeanFixed) Reset() { f.w.pos, f.w.count = 0, 0 }

// floorDiv divides by b > 0, rounding down.
func floorDiv(a, b int64) int64 {
	q := a / b
	if a%b != 0 && a < 0 {
		q--
	}
	return q
}

// MedianFixed is the integer median of the last n samples; an even count rounds the mean
// of the two middle values half up.
type MedianFixed struct{ w fixedWindow }

// NewMedianFixed returns a MedianFixed over a window of n >= 1 samples.
func NewMedianFixed(n int) (*MedianFixed, error) {
	w, err := newFixedWindow(n)
	if err != nil {
		return nil, err
	}
	return &MedianFixed{w}, nil
}

// Update implements FixedFilter.
func (f *MedianFixed) Update(x int32, _ int64) int32 {
	f.w.push(x)
	s := f.w.scratch[:f.w.count]
	copy(s, f.w.ring)
	for i := 1; i < len(s); i++ {
		v := s[i]
		j := i
		for j > 0 && s[j-1] > v {
			s[j] = s[j-1]
			j--
		}
		s[j] = v
	}
	mid := len(s) / 2
	if len(s)%2 == 1 {
		return s[mid]
	}
	return int32(floorDiv(int64(s[mid-1])+int64(s[mid])+1, 2))
}

// Reset implements FixedFilter.
func (f *MedianFixed) Reset() { f.w.pos, f.w.count = 0, 0 }

// RateLimiterFixed is the integer rate limiter.
type RateLimiterFixed struct {
	rate, y, t int64
	has        bool
}

// NewRateLimiterFixed returns a RateLimiterFixed; maxRate is in sample units per second, >= 0.
func NewRateLimiterFixed(maxRate int32) (*RateLimiterFixed, error) {
	if maxRate < 0 {
		return nil, errors.New("periph-sensors: maxRate must be >= 0")
	}
	return &RateLimiterFixed{rate: int64(maxRate)}, nil
}

// Update implements FixedFilter.
func (f *RateLimiterFixed) Update(x int32, tMs int64) int32 {
	if !f.has {
		f.y, f.has = int64(x), true
	} else {
		diff := int64(x) - f.y
		dt := max(0, sensors.TicksDiff(tMs, f.t))
		// No int32 step exceeds 2^32; capping dt first keeps rate*dt inside int64.
		if f.rate > 0 {
			dt = min(dt, (int64(1)<<32)*1000/f.rate+1)
		}
		step := f.rate * dt / 1000
		f.y += max(-step, min(step, diff))
	}
	f.t = tMs
	return int32(f.y)
}

// Reset implements FixedFilter.
func (f *RateLimiterFixed) Reset() { f.has = false }

// DeadbandFixed is the integer deadband.
type DeadbandFixed struct {
	width, y int64
	has      bool
}

// NewDeadbandFixed returns a DeadbandFixed of the given width, >= 0.
func NewDeadbandFixed(width int32) (*DeadbandFixed, error) {
	if width < 0 {
		return nil, errors.New("periph-sensors: width must be >= 0")
	}
	return &DeadbandFixed{width: int64(width)}, nil
}

// Update implements FixedFilter.
func (f *DeadbandFixed) Update(x int32, _ int64) int32 {
	d := int64(x) - f.y
	if d < 0 {
		d = -d
	}
	if !f.has || d > f.width {
		f.y, f.has = int64(x), true
	}
	return int32(f.y)
}

// Reset implements FixedFilter.
func (f *DeadbandFixed) Reset() { f.has = false }
