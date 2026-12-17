package sensors

import "errors"

// Filter is a single-output filter without I/O.
type Filter interface {
	// Update consumes one sample and returns the output. NaN returns NaN and leaves the
	// state untouched.
	Update(x Float, tMs int64) Float
	// Reset returns the filter to its initial state.
	Reset()
	// Suspect reports whether the output of the last Update must be marked Suspect.
	Suspect() bool
}

// Wrap applies f to src. The result is again a ScalarSource. Error readings pass through
// without touching the filter, and a reading repeated by a rate-limited source is not a
// new sample.
func Wrap(f Filter, src ScalarSource) ScalarSource {
	return &filtered{ScalarSource: src, f: f}
}

type filtered struct {
	ScalarSource
	f   Filter
	out Reading
	t   int64
	has bool
}

func (w *filtered) Read() Reading {
	r := w.ScalarSource.Read()
	if w.has && r.TMs == w.t && w.MinInterval() > 0 {
		return w.out
	}
	out := r
	if r.Quality != Error {
		out.Value = w.f.Update(r.Value, r.TMs)
		if w.f.Suspect() && out.Value == out.Value && out.Quality < Suspect {
			out.Quality = Suspect
		}
	}
	w.t, w.out, w.has = r.TMs, out, true
	return out
}

// Ema is an exponential moving average: y0 = x0, then y = y + alpha*(x - y).
type Ema struct {
	alpha, y Float
	has      bool
}

// NewEma returns an Ema with a smoothing factor 0 < alpha <= 1.
func NewEma(alpha Float) (*Ema, error) {
	if !(alpha > 0 && alpha <= 1) {
		return nil, errors.New("periph-sensors: alpha must be in (0, 1]")
	}
	return &Ema{alpha: alpha}, nil
}

// Update implements Filter.
func (f *Ema) Update(x Float, _ int64) Float {
	if x != x {
		return x
	}
	if !f.has {
		f.y, f.has = x, true
	} else {
		f.y += f.alpha * (x - f.y)
	}
	return f.y
}

// Reset implements Filter.
func (f *Ema) Reset() { f.has = false }

// Suspect implements Filter.
func (f *Ema) Suspect() bool { return false }

// Filter wraps src; see Wrap.
func (f *Ema) Filter(src ScalarSource) ScalarSource { return Wrap(f, src) }

// Median is the median of the last n samples.
type Median struct {
	ring, sorted []Float
	pos, count   int
}

// NewMedian returns a Median over a window of n >= 1 samples. An even count gives the
// mean of the two middle values. The buffers are allocated here.
func NewMedian(n int) (*Median, error) {
	if n < 1 {
		return nil, errors.New("periph-sensors: n must be >= 1")
	}
	return &Median{ring: make([]Float, n), sorted: make([]Float, n)}, nil
}

// Update implements Filter.
func (f *Median) Update(x Float, _ int64) Float {
	if x != x {
		return x
	}
	f.ring[f.pos] = x
	f.pos = (f.pos + 1) % len(f.ring)
	if f.count < len(f.ring) {
		f.count++
	}
	w := f.sorted[:f.count]
	copy(w, f.ring)
	return MedianOf(w)
}

// Reset implements Filter.
func (f *Median) Reset() { f.pos, f.count = 0, 0 }

// Suspect implements Filter.
func (f *Median) Suspect() bool { return false }

// Filter wraps src; see Wrap.
func (f *Median) Filter(src ScalarSource) ScalarSource { return Wrap(f, src) }

// SortValues sorts w in place without allocating. It is meant for short windows.
func SortValues(w []Float) {
	for i := 1; i < len(w); i++ {
		v := w[i]
		j := i
		for j > 0 && w[j-1] > v {
			w[j] = w[j-1]
			j--
		}
		w[j] = v
	}
}

// MedianOf returns the median of the non-empty slice w, which it sorts in place. An even
// count gives the mean of the two middle values.
func MedianOf(w []Float) Float {
	SortValues(w)
	mid := len(w) / 2
	if len(w)%2 == 1 {
		return w[mid]
	}
	return (w[mid-1] + w[mid]) / 2
}
