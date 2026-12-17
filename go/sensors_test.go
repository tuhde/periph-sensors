package sensors

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"testing"
)

func TestMockSource(t *testing.T) {
	m, err := NewMockSource(Temperature, "x", 1.5, Timeout, 3)
	if err != nil {
		t.Fatal(err)
	}
	if r := m.Read(); r.Value != 1.5 || r.Channel != "x" || r.TMs != 0 || r.Quality != OK {
		t.Fatalf("got %+v", r)
	}
	if err := m.Advance(250); err != nil {
		t.Fatal(err)
	}
	if r := m.Read(); r.Quality != Error || r.Err != Timeout || r.Value == r.Value || r.TMs != 250 {
		t.Fatalf("got %+v", r)
	}
	if r := m.Read(); r.Value != 3 {
		t.Fatalf("got %+v", r)
	}
	for i := 0; i < 2; i++ {
		if r := m.Read(); r.Err != NotReady {
			t.Fatalf("exhausted: %+v", r)
		}
	}
	if m.Advance(-1) == nil {
		t.Error("negative advance accepted")
	}
	if _, err := NewMockSource(Temperature, "", "text"); err == nil {
		t.Error("string value accepted")
	}
	if _, err := NewMockSource(Temperature, "", NoError); err == nil {
		t.Error("NoError accepted")
	}
}

type timeoutErr struct{}

func (timeoutErr) Error() string { return "slow" }
func (timeoutErr) Timeout() bool { return true }

func TestFromError(t *testing.T) {
	for err, want := range map[error]ErrorCode{
		os.ErrDeadlineExceeded:                  Timeout,
		context.DeadlineExceeded:                Timeout,
		timeoutErr{}:                            Timeout,
		errors.ErrUnsupported:                   NotSupported,
		errors.New("crc"):                       Bus,
		fmt.Errorf("wrapped: %w", Range):        Range,
		fmt.Errorf("wrapped: %w", timeoutErr{}): Timeout,
	} {
		if got := FromError(err); got != want {
			t.Errorf("%v: got %v, want %v", err, got, want)
		}
	}
	if FromError(nil) != NoError {
		t.Error("nil")
	}
}

func TestIsStale(t *testing.T) {
	r := Reading{TMs: 1000}
	if IsStale(r, 3000, 2) || !IsStale(r, 3001, 2) {
		t.Error("boundary")
	}
}

func TestUnits(t *testing.T) {
	near := func(a, b Float) bool { return a-b < 1e-2 && b-a < 1e-2 }
	if !near(Celsius(Kelvin(21)), 21) || !near(Percent(0.5), 50) || !near(Hectopascal(101300), 1013) ||
		!near(PPM(4e-4), 400) || !near(PPB(2e-7), 200) || !near(UgPerM3(1.2e-8), 12) {
		t.Error("unit helpers")
	}
}

func TestQuantityNames(t *testing.T) {
	for q := Temperature; q <= ChargeState; q++ {
		if q.String() == "UNKNOWN" {
			t.Errorf("quantity %d has no name", q)
		}
	}
}

func testSensor(now *int64, calls *int, fail *error) *BaseSensor {
	keys := []Key{{Temperature, ""}, {HumidityRel, ""}, {Acceleration, ""}}
	return NewSensor(keys, 1, func() int64 { return *now }, func(_ int64, out []Reading) error {
		*calls++
		if *fail != nil {
			return *fail
		}
		out[0].Value = Float(*calls)
		out[1].Value = 0.5
		out[2].Vector = [3]Float{1, 2, 3}
		return nil
	})
}

func TestChannelsShareOneMeasurement(t *testing.T) {
	var now int64
	var calls int
	var fail error
	s := testSensor(&now, &calls, &fail)
	temp, err := s.Channel(Temperature, "")
	if err != nil {
		t.Fatal(err)
	}
	acc, err := s.Vector(Acceleration, "")
	if err != nil {
		t.Fatal(err)
	}
	if temp.Read().Value != 1 || acc.ReadVector().Vector != [3]Float{1, 2, 3} || calls != 1 {
		t.Fatalf("calls %d", calls)
	}
	if !reflect.DeepEqual(temp.Quantities(), []Key{{Temperature, ""}}) {
		t.Fatalf("keys %v", temp.Quantities())
	}
	now = 999
	if r := temp.Read(); r.TMs != 0 || calls != 1 {
		t.Fatalf("measured within the interval: %+v", r)
	}
	now = 1000
	if r := temp.Read(); r.Value != 2 || r.TMs != 1000 {
		t.Fatalf("got %+v", r)
	}
	now, fail = 2000, Timeout
	rs := s.ReadAll()
	for _, r := range rs {
		if r.Quality != Error || r.Err != Timeout || r.TMs != 2000 {
			t.Fatalf("got %+v", r)
		}
	}
	if v := rs[2].Vector[0]; v == v {
		t.Fatal("error vector is not NaN")
	}
}

func TestChannelErrors(t *testing.T) {
	var now int64
	var calls int
	var fail error
	s := testSensor(&now, &calls, &fail)
	if _, err := s.Channel(Pressure, ""); err == nil {
		t.Error("missing quantity")
	}
	if _, err := s.Channel(Temperature, "object"); err == nil {
		t.Error("missing channel")
	}
	if _, err := s.Channel(Acceleration, ""); err == nil {
		t.Error("vector as scalar")
	}
	if _, err := s.Vector(Temperature, ""); err == nil {
		t.Error("scalar as vector")
	}
}

func TestFilters(t *testing.T) {
	if _, err := NewEma(0); err == nil {
		t.Error("alpha 0 accepted")
	}
	if _, err := NewMedian(0); err == nil {
		t.Error("n 0 accepted")
	}
	m, _ := NewMockSource(Temperature, "", 10.0, Bus, 20.0)
	f, _ := NewEma(0.5)
	src := f.Filter(m)
	if src.Read().Value != 10 || src.Read().Err != Bus || src.Read().Value != 15 {
		t.Error("error reading touched the filter state")
	}
	f.Reset()
	if f.Update(7, 0) != 7 {
		t.Error("reset")
	}
	med, _ := NewMedian(3)
	if y := med.Update(NaN(), 0); y == y {
		t.Error("NaN")
	}
}

func TestPeriodMs(t *testing.T) {
	for _, c := range []struct {
		period, min float64
		want        int64
	}{{1, 0, 1000}, {0.0001, 0, 1}, {0.0015, 0, 2}, {3600, 0, 3600000}, {1, 2, 2000}, {1.1, 0, 1100}} {
		if got, err := PeriodMs(c.period, c.min); err != nil || got != c.want {
			t.Errorf("%v/%v: got %d, %v", c.period, c.min, got, err)
		}
	}
	if _, err := PeriodMs(0, 0); err == nil {
		t.Error("period 0 accepted")
	}
}

func TestPollerTiming(t *testing.T) {
	var now int64
	var slept []int64
	m, _ := NewMockSource(Temperature, "", 1.0, 2.0, 3.0, 4.0)
	p, err := NewPoller(m, 1, func() int64 { return now }, func(ms int64) {
		slept = append(slept, ms)
		now += ms
	})
	if err != nil {
		t.Fatal(err)
	}
	p.Next()
	now = 3400 // slots 1 and 2 are skipped, slot 3 is acquired at once
	p.Next()
	if now != 3400 || len(slept) != 0 {
		t.Fatalf("now %d, slept %v", now, slept)
	}
	p.Next()
	if now != 4000 || !reflect.DeepEqual(slept, []int64{600}) {
		t.Fatalf("now %d, slept %v", now, slept)
	}
}

func TestSensorPoller(t *testing.T) {
	var now int64
	var calls int
	var fail error
	s := testSensor(&now, &calls, &fail)
	p, err := NewSensorPoller(s, 1, func() int64 { return now }, func(ms int64) { now += ms })
	if err != nil {
		t.Fatal(err)
	}
	var got []Quantity
	for i := 0; i < 6; i++ {
		r := p.Next()
		got = append(got, r.Quantity)
		if want := int64(i/3) * 1000; r.TMs != want {
			t.Fatalf("reading %d at %d, want %d", i, r.TMs, want)
		}
	}
	want := []Quantity{Temperature, HumidityRel, Acceleration, Temperature, HumidityRel, Acceleration}
	if !reflect.DeepEqual(got, want) || calls != 2 {
		t.Fatalf("got %v, calls %d", got, calls)
	}
}

func TestSensorReadsDoNotAllocate(t *testing.T) {
	var now int64
	s := NewSensor([]Key{{Temperature, ""}}, 0, func() int64 { return now },
		func(_ int64, out []Reading) error { out[0].Value = 1; return nil })
	c, _ := s.Channel(Temperature, "")
	f, _ := NewMedian(5)
	src := f.Filter(c)
	if n := testing.AllocsPerRun(100, func() { src.Read(); s.ReadAll() }); n != 0 {
		t.Fatalf("%v allocations per read", n)
	}
}
