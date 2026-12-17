package full

import (
	"errors"

	sensors "github.com/tuhde/periph-sensors/go"
)

// Sample is one output of a rate changer.
type Sample struct {
	TMs     int64
	X       Float
	Quality sensors.Quality
}

// RateChanger is a filter that emits zero or more samples per input. Outputs are produced
// on demand, so a long gap between two samples needs no buffer.
type RateChanger interface {
	// Feed consumes one sample. NaN is ignored. All pending outputs must have been taken
	// with Next before the next call.
	Feed(x Float, tMs int64, q sensors.Quality)
	// Next returns the oldest pending output, or false if there is none.
	Next() (Sample, bool)
	// Reset returns the filter to its initial state.
	Reset()
}

// WrapRate applies f to src. The result is again a ScalarSource: each Read returns one
// reading, Error / NotReady while the filter has nothing to emit.
func WrapRate(f RateChanger, src sensors.ScalarSource) sensors.ScalarSource {
	return &rateChanged{ScalarSource: src, f: f}
}

type rateChanged struct {
	sensors.ScalarSource
	f   RateChanger
	out sensors.Reading
	t   int64
	has bool
}

func (w *rateChanged) Read() sensors.Reading {
	s, ok := w.f.Next()
	if !ok {
		r := w.ScalarSource.Read()
		if w.has && r.TMs == w.t && w.MinInterval() > 0 {
			return w.out
		}
		w.t, w.has = r.TMs, true
		if r.Quality == sensors.Error {
			w.out = r
			return r
		}
		w.f.Feed(r.Value, r.TMs, r.Quality)
		if s, ok = w.f.Next(); !ok {
			w.out = sensors.ErrorReading(w.Quantities()[0], r.TMs, sensors.NotReady)
			return w.out
		}
	}
	k := w.Quantities()[0]
	w.out = sensors.Reading{Value: s.X, Quantity: k.Quantity, Channel: k.Channel,
		TMs: s.TMs, Quality: s.Quality}
	return w.out
}

// Decimate emits the mean of every m samples, stamped with the time of the newest.
type Decimate struct {
	m, count int
	sum      Float
	q        sensors.Quality
	ready    Sample
	has      bool
}

// NewDecimate returns a Decimate with m >= 1.
func NewDecimate(m int) (*Decimate, error) {
	if m < 1 {
		return nil, errors.New("periph-sensors: m must be >= 1")
	}
	return &Decimate{m: m}, nil
}

// Feed implements RateChanger.
func (f *Decimate) Feed(x Float, tMs int64, q sensors.Quality) {
	if x != x {
		return
	}
	f.sum += x
	f.count++
	f.q = max(f.q, q)
	if f.count == f.m {
		f.ready, f.has = Sample{tMs, f.sum / Float(f.m), f.q}, true
		f.sum, f.count, f.q = 0, 0, sensors.OK
	}
}

// Next implements RateChanger.
func (f *Decimate) Next() (Sample, bool) {
	if !f.has {
		return Sample{}, false
	}
	f.has = false
	return f.ready, true
}

// Reset implements RateChanger.
func (f *Decimate) Reset() { *f = Decimate{m: f.m} }

// Filter wraps src; see WrapRate.
func (f *Decimate) Filter(src sensors.ScalarSource) sensors.ScalarSource { return WrapRate(f, src) }

// Resample interpolates linearly onto a fixed grid that starts at the first sample.
type Resample struct {
	period, due int64
	prev, cur   Sample
	n           int // samples seen, capped at 2
	first       bool
}

// NewResample returns a Resample with a grid spacing of periodMs >= 1.
func NewResample(periodMs int64) (*Resample, error) {
	if periodMs < 1 {
		return nil, errors.New("periph-sensors: periodMs must be >= 1")
	}
	return &Resample{period: periodMs}, nil
}

// Feed implements RateChanger.
func (f *Resample) Feed(x Float, tMs int64, q sensors.Quality) {
	if x != x {
		return
	}
	if f.n == 0 {
		f.first = true
		f.due = sensors.TicksAdd(tMs, f.period)
	}
	f.prev = f.cur
	f.cur = Sample{tMs, x, q}
	f.n = min(f.n+1, 2)
}

// Next implements RateChanger.
func (f *Resample) Next() (Sample, bool) {
	if f.first {
		f.first = false
		return f.cur, true
	}
	if f.n < 2 || sensors.TicksDiff(f.due, f.cur.TMs) > 0 {
		return Sample{}, false
	}
	t := f.due
	y := f.cur.X
	if span := sensors.TicksDiff(f.cur.TMs, f.prev.TMs); span != 0 {
		y = f.prev.X + (f.cur.X-f.prev.X)*Float(sensors.TicksDiff(t, f.prev.TMs))/Float(span)
	}
	f.due = sensors.TicksAdd(t, f.period)
	return Sample{t, y, max(f.prev.Quality, f.cur.Quality)}, true
}

// Reset implements RateChanger.
func (f *Resample) Reset() { *f = Resample{period: f.period} }

// Filter wraps src; see WrapRate.
func (f *Resample) Filter(src sensors.ScalarSource) sensors.ScalarSource { return WrapRate(f, src) }
