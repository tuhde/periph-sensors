package full

import (
	"errors"

	sensors "github.com/tuhde/periph-sensors/go"
)

// StuckDetector marks readings Suspect while the last n non-error values all lie within
// epsilon of each other.
type StuckDetector struct {
	n       int
	epsilon Float
}

// NewStuckDetector returns a detector over n >= 2 values with epsilon >= 0.
func NewStuckDetector(n int, epsilon Float) (*StuckDetector, error) {
	if n < 2 {
		return nil, errors.New("periph-sensors: n must be >= 2")
	}
	if !(epsilon >= 0) {
		return nil, errors.New("periph-sensors: epsilon must be >= 0")
	}
	return &StuckDetector{n, epsilon}, nil
}

// Filter wraps src. Each wrapped source has its own history.
func (d *StuckDetector) Filter(src sensors.ScalarSource) sensors.ScalarSource {
	return &watched{ScalarSource: src, epsilon: d.epsilon, ring: make([]Float, d.n)}
}

type watched struct {
	sensors.ScalarSource
	epsilon    Float
	ring       []Float
	pos, count int
	out        sensors.Reading
	t          int64
	has        bool
}

func (w *watched) Read() sensors.Reading {
	r := w.ScalarSource.Read()
	if w.has && r.TMs == w.t && w.MinInterval() > 0 {
		return w.out
	}
	w.t, w.has = r.TMs, true
	if r.Quality != sensors.Error && r.Value == r.Value {
		w.ring[w.pos] = r.Value
		w.pos = (w.pos + 1) % len(w.ring)
		if w.count < len(w.ring) {
			w.count++
		}
		if w.count == len(w.ring) {
			lo, hi := w.ring[0], w.ring[0]
			for _, v := range w.ring[1:] {
				lo, hi = min(lo, v), max(hi, v)
			}
			if hi-lo <= w.epsilon {
				r.Quality = max(r.Quality, sensors.Suspect)
			}
		}
	}
	w.out = r
	return r
}
