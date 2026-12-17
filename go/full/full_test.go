package full

import (
	"testing"

	sensors "github.com/tuhde/periph-sensors/go"
)

var key = sensors.Key{Quantity: sensors.Temperature}

// fake is a ScalarSource whose next reading is set by the test.
type fake struct {
	r        sensors.Reading
	interval float64
	reads    int
}

func (f *fake) Quantities() []sensors.Key { return []sensors.Key{key} }
func (f *fake) Trigger()                  {}
func (f *fake) IsReady() bool             { return true }
func (f *fake) MinInterval() float64      { return f.interval }
func (f *fake) Close()                    {}
func (f *fake) Read() sensors.Reading     { f.reads++; return f.r }
func (f *fake) set(v Float, t int64)      { f.r = sensors.Reading{Value: v, TMs: t} }
func (f *fake) fail(t int64)              { f.r = sensors.ErrorReading(key, t, sensors.Bus) }

func mock(t *testing.T, values ...any) *sensors.MockSource {
	t.Helper()
	m, err := sensors.NewMockSource(sensors.Temperature, "", values...)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestInvalidParameters(t *testing.T) {
	nan := sensors.NaN()
	errs := map[string]error{}
	_, errs["mean"] = NewMean(0)
	_, errs["trimmed n"] = NewTrimmedMean(0, 0)
	_, errs["trimmed k"] = NewTrimmedMean(3, -1)
	_, errs["hampel"] = NewHampelWith(3, -1, 0)
	_, errs["rate"] = NewRateLimiter(nan)
	_, errs["deadband"] = NewDeadband(-1)
	_, errs["hysteresis"] = NewHysteresis(2, 1)
	_, errs["trend"] = NewTrend(0)
	_, errs["decimate"] = NewDecimate(0)
	_, errs["resample"] = NewResample(0)
	_, errs["ema fixed"] = NewEmaFixed(32769)
	_, errs["mean fixed"] = NewMeanFixed(0)
	_, errs["median fixed"] = NewMedianFixed(0)
	_, errs["rate fixed"] = NewRateLimiterFixed(-1)
	_, errs["deadband fixed"] = NewDeadbandFixed(-1)
	_, errs["stuck n"] = NewStuckDetector(1, 0)
	_, errs["stuck epsilon"] = NewStuckDetector(2, -1)
	_, errs["scheduler"] = NewScheduler(0, nil, nil)
	_, errs["derived"] = NewDerivedSensor(nil, nil, sensors.Temperature, "")
	for name, err := range errs {
		if err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestNaNLeavesStateUntouched(t *testing.T) {
	mean, _ := NewMean(3)
	trimmed, _ := NewTrimmedMean(3, 1)
	hampel, _ := NewHampel(3)
	rate, _ := NewRateLimiter(1)
	dead, _ := NewDeadband(1)
	trend, _ := NewTrend(3)
	stats := NewStats()
	for _, f := range []sensors.Filter{mean, trimmed, hampel, rate, dead, trend, stats} {
		f.Update(5, 0)
		if y := f.Update(sensors.NaN(), 1000); y == y {
			t.Errorf("%T: NaN gave %v", f, y)
		}
	}
	if stats.Count() != 1 {
		t.Error("NaN was counted")
	}
}

func TestReset(t *testing.T) {
	f, _ := NewMean(3)
	f.Update(10, 0)
	f.Reset()
	if y := f.Update(2, 0); y != 2 {
		t.Errorf("got %v", y)
	}
}

func TestWrappedHampelMarksSuspect(t *testing.T) {
	f, _ := NewHampelWith(5, 3, 0.1)
	src := f.Filter(mock(t, 20.0, 20.0, 20.0, 99.0))
	for i := 0; i < 3; i++ {
		if r := src.Read(); r.Quality != sensors.OK {
			t.Fatalf("read %d: %v", i, r)
		}
	}
	if r := src.Read(); r.Quality != sensors.Suspect || r.Value != 20 {
		t.Fatalf("outlier: %+v", r)
	}
}

func TestRepeatedReadingIsNotASample(t *testing.T) {
	src := &fake{interval: 1}
	f, _ := NewMean(4)
	w := f.Filter(src)
	src.set(10, 0)
	w.Read()
	src.set(99, 0)
	if r := w.Read(); r.Value != 10 {
		t.Fatalf("repeated reading was consumed: %v", r.Value)
	}
	src.set(20, 1000)
	if r := w.Read(); r.Value != 15 {
		t.Fatalf("got %v", r.Value)
	}
}

func TestWrappedDecimate(t *testing.T) {
	src := &fake{}
	f, _ := NewDecimate(2)
	w := f.Filter(src)
	src.set(10, 0)
	src.r.Quality = sensors.Suspect
	if r := w.Read(); r.Quality != sensors.Error || r.Err != sensors.NotReady || r.TMs != 0 {
		t.Fatalf("first: %+v", r)
	}
	src.fail(5)
	if r := w.Read(); r.Err != sensors.Bus {
		t.Fatalf("error input: %+v", r)
	}
	src.set(20, 10)
	if r := w.Read(); r.Value != 15 || r.TMs != 10 || r.Quality != sensors.Suspect {
		t.Fatalf("emitted: %+v", r)
	}
}

func TestWrappedResampleDrainsBeforeReading(t *testing.T) {
	src := &fake{}
	f, _ := NewResample(10)
	w := f.Filter(src)
	src.set(0, 0)
	if r := w.Read(); r.Value != 0 || r.TMs != 0 {
		t.Fatalf("first: %+v", r)
	}
	src.set(3, 30)
	for i := int64(1); i <= 3; i++ {
		if r := w.Read(); r.TMs != i*10 || r.Value != Float(i) {
			t.Fatalf("output %d: %+v", i, r)
		}
		if src.reads != 2 {
			t.Fatalf("source read %d times", src.reads)
		}
	}
}

func redundant(t *testing.T, n int, opt RedundantOptions) (*RedundantSensor, []*fake) {
	t.Helper()
	fakes := make([]*fake, n)
	sources := make([]sensors.ScalarSource, n)
	for i := range fakes {
		fakes[i] = &fake{}
		sources[i] = fakes[i]
	}
	if opt.Clock == nil {
		opt.Clock = func() int64 { return 1000 }
	}
	r, err := NewRedundantSensor(sources, opt)
	if err != nil {
		t.Fatal(err)
	}
	return r, fakes
}

func TestRedundantStrategies(t *testing.T) {
	for _, c := range []struct {
		opt  RedundantOptions
		want Float
	}{
		{RedundantOptions{}, 2},
		{RedundantOptions{Strategy: MeanValue}, 3},
		{RedundantOptions{Strategy: Weighted, Weights: []Float{2, 1, 1}}, 2.5},
	} {
		r, f := redundant(t, 3, c.opt)
		f[0].set(1, 1000)
		f[1].set(2, 900)
		f[2].set(6, 800)
		if got := r.Read(); got.Value != c.want || got.TMs != 800 || got.Quality != sensors.OK {
			t.Errorf("%+v: got %+v", c.opt, got)
		}
	}
}

func TestRedundantOptionsValidated(t *testing.T) {
	one := []sensors.ScalarSource{&fake{}}
	bad := []RedundantOptions{
		{Strategy: Weighted}, {Strategy: 9}, {MaxDeviation: Some(Float(-1))},
		{FailAfter: -1}, {RecoverAfter: -1}, {StaleAfter: Some(-1.0)},
	}
	for _, opt := range bad {
		if _, err := NewRedundantSensor(one, opt); err == nil {
			t.Errorf("%+v accepted", opt)
		}
	}
	if _, err := NewRedundantSensor(nil, RedundantOptions{}); err == nil {
		t.Error("no sources accepted")
	}
	h, _ := sensors.NewMockSource(sensors.HumidityRel, "")
	if _, err := NewRedundantSensor([]sensors.ScalarSource{&fake{}, h}, RedundantOptions{}); err == nil {
		t.Error("mixed quantities accepted")
	}
	a, _ := sensors.NewMockSource(sensors.CO2, "")
	b, _ := sensors.NewMockSource(sensors.CO2, "equivalent")
	if _, err := NewRedundantSensor([]sensors.ScalarSource{a, b}, RedundantOptions{}); err == nil {
		t.Error("mixed CO2 channels accepted")
	}
}

func TestRedundantExcludesAndReadmits(t *testing.T) {
	r, f := redundant(t, 3, RedundantOptions{MaxDeviation: Some(Float(1)), FailAfter: 2, RecoverAfter: 2})
	set := func(a, b, c Float) sensors.Reading {
		f[0].set(a, 1000)
		f[1].set(b, 1000)
		f[2].set(c, 1000)
		return r.Read()
	}
	set(20, 20, 50)
	if h := r.Health(2); h.State != StateSuspect || h.Bad != 1 {
		t.Fatalf("after one outlier: %+v", h)
	}
	set(20, 20, 50)
	if h := r.Health(2); h.State != StateExcluded {
		t.Fatalf("after two outliers: %+v", h)
	}
	set(20, 20, 20)
	set(20, 20, 20)
	if h := r.Health(2); h.State != StateOK {
		t.Fatalf("after recovery: %+v", h)
	}
}

func TestRedundantTwoDisagreeing(t *testing.T) {
	r, f := redundant(t, 2, RedundantOptions{MaxDeviation: Some(Float(1))})
	f[0].set(20, 0)
	f[1].set(30, 0)
	if got := r.Read(); got.Quality != sensors.Suspect {
		t.Fatalf("got %+v", got)
	}
	r, f = redundant(t, 2, RedundantOptions{})
	f[0].set(20, 0)
	f[1].set(30, 0)
	if got := r.Read(); got.Quality != sensors.OK {
		t.Fatalf("without MaxDeviation: %+v", got)
	}
}

func TestRedundantStaleAndNonFinite(t *testing.T) {
	r, f := redundant(t, 2, RedundantOptions{StaleAfter: Some(0.5)})
	f[0].set(20, 499)
	f[1].set(30, 500)
	if got := r.Read(); got.Value != 30 {
		t.Fatalf("got %+v", got)
	}
	f[1].set(sensors.NaN(), 1000)
	if got := r.Read(); got.Quality != sensors.Error || got.Err != sensors.NotReady {
		t.Fatalf("got %+v", got)
	}
}

func TestRedundantRecoversOneByOne(t *testing.T) {
	r, f := redundant(t, 3, RedundantOptions{MaxDeviation: Some(Float(1)), FailAfter: 1, RecoverAfter: 2})
	for _, s := range f {
		s.fail(0)
	}
	r.Read()
	for i := range f {
		if h := r.Health(i); h.State != StateExcluded || h.LastError != sensors.Bus {
			t.Fatalf("source %d: %+v", i, h)
		}
	}
	f[0].set(20, 1000)
	r.Read()
	r.Read()
	if h := r.Health(0); h.State != StateOK {
		t.Fatalf("lone returning source: %+v", h)
	}
}

func TestRedundantDisagreeingLoneSourceStaysOut(t *testing.T) {
	r, f := redundant(t, 3, RedundantOptions{MaxDeviation: Some(Float(1)), FailAfter: 1, RecoverAfter: 1})
	f[0].set(20, 1000)
	f[1].set(20, 1000)
	f[2].set(50, 1000)
	r.Read()
	f[0].fail(1000)
	f[1].fail(1000)
	r.Read() // 2 is excluded and nothing is fused: all sources are now excluded
	for i := 0; i < 5; i++ {
		if got := r.Read(); got.Quality != sensors.Error {
			t.Fatalf("read %d: %+v", i, got)
		}
	}
	if h := r.Health(2); h.State != StateExcluded {
		t.Fatalf("disagreeing source was readmitted: %+v", h)
	}
	f[0].set(20, 1000)
	f[1].set(20, 1000)
	r.Read()
	if r.Health(0).State != StateOK || r.Health(1).State != StateOK || r.Health(2).State != StateExcluded {
		t.Fatalf("got %+v %+v %+v", r.Health(0), r.Health(1), r.Health(2))
	}
}

func TestRedundantMajorityOfDisagreedReturns(t *testing.T) {
	r, f := redundant(t, 3, RedundantOptions{MaxDeviation: Some(Float(1)), FailAfter: 1, RecoverAfter: 1})
	for i := range r.members {
		r.members[i].excluded, r.members[i].disagreed = true, true
	}
	f[0].set(20, 1000)
	f[1].set(20.5, 1000)
	f[2].fail(1000)
	r.Read()
	if r.Health(0).State != StateOK || r.Health(1).State != StateOK {
		t.Fatalf("got %+v %+v", r.Health(0), r.Health(1))
	}
}

func TestDerived(t *testing.T) {
	a, b := &fake{}, &fake{}
	d, err := NewDerivedSensor(func(v []Float) Float {
		if v[1] == 0 {
			panic("division by zero")
		}
		return v[0] / v[1]
	}, []sensors.ScalarSource{a, b}, sensors.Temperature, "ratio")
	if err != nil {
		t.Fatal(err)
	}
	a.set(10, 5)
	b.set(2, 3)
	b.r.Quality = sensors.Suspect
	if r := d.Read(); r.Value != 5 || r.TMs != 3 || r.Quality != sensors.Suspect || r.Channel != "ratio" {
		t.Fatalf("got %+v", r)
	}
	b.set(0, 3)
	if r := d.Read(); r.Err != sensors.Range {
		t.Fatalf("panic: %+v", r)
	}
	b.set(sensors.NaN(), 3)
	if r := d.Read(); r.Err != sensors.Range {
		t.Fatalf("NaN: %+v", r)
	}
	b.fail(3)
	if r := d.Read(); r.Err != sensors.Bus {
		t.Fatalf("error input: %+v", r)
	}
}

func TestStuckDetector(t *testing.T) {
	d, _ := NewStuckDetector(3, 0.1)
	src := d.Filter(mock(t, 20.0, sensors.Bus, 20.05, 20.0, 25.0))
	want := []sensors.Quality{sensors.OK, sensors.Error, sensors.OK, sensors.Suspect, sensors.OK}
	for i, q := range want {
		if r := src.Read(); r.Quality != q {
			t.Fatalf("read %d: got %v, want %v", i, r.Quality, q)
		}
	}
}

func TestScheduler(t *testing.T) {
	var now int64
	s, err := NewScheduler(2, func() int64 { return now }, func(int64) {})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunOnce(); err == nil {
		t.Fatal("empty scheduler ran")
	}
	var fast, slow []int64
	src := &fake{}
	if err := s.Add(src, 1, func(sensors.Reading) { fast = append(fast, now) }); err != nil {
		t.Fatal(err)
	}
	sensor := sensors.NewSensor([]sensors.Key{key}, 2.5, func() int64 { return now },
		func(int64, []sensors.Reading) error { return nil })
	if err := s.AddSensor(sensor, 1, func(sensors.Reading) { slow = append(slow, now) }); err != nil {
		t.Fatal(err)
	}
	if err := s.Add(src, 1, func(sensors.Reading) {}); err == nil {
		t.Fatal("capacity not enforced")
	}
	for _, step := range []struct {
		at   int64
		wait float64
	}{{0, 1}, {999, 0.001}, {1000, 1}, {2500, 0.5}, {3400, 0.6}} {
		now = step.at
		wait, err := s.RunOnce()
		if err != nil || wait != step.wait {
			t.Fatalf("at %d: wait %v (%v), want %v", now, wait, err, step.wait)
		}
	}
	if len(fast) != 4 || len(slow) != 2 || slow[1] != 2500 {
		t.Fatalf("fast %v, slow %v", fast, slow)
	}
}

func TestReadsDoNotAllocate(t *testing.T) {
	a, b, c := &fake{}, &fake{}, &fake{}
	a.set(20, 0)
	b.set(20.1, 0)
	c.set(19.9, 0)
	h, _ := NewHampel(7)
	tm, _ := NewTrimmedMean(5, 1)
	sd, _ := NewStuckDetector(10, 0)
	r, err := NewRedundantSensor([]sensors.ScalarSource{h.Filter(a), tm.Filter(b), sd.Filter(c)},
		RedundantOptions{MaxDeviation: Some(Float(1)), StaleAfter: Some(10.0), Clock: func() int64 { return 0 }})
	if err != nil {
		t.Fatal(err)
	}
	if n := testing.AllocsPerRun(100, func() { r.Read() }); n != 0 {
		t.Fatalf("%v allocations per read", n)
	}
}
