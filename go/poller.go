package sensors

import (
	"errors"
	"math"
)

// PeriodMs is the polling period in ms for a requested period and a source's minimum
// interval, both in seconds. It fails if periodS is not > 0.
func PeriodMs(periodS, minIntervalS float64) (int64, error) {
	if !(periodS > 0) {
		return 0, errors.New("periph-sensors: period must be > 0")
	}
	// The absolute 0.001 ms keeps binary rounding from adding a whole millisecond.
	p := int64(math.Ceil(1000*math.Max(periodS, minIntervalS) - 0.001))
	if p < 1 {
		p = 1
	}
	return p, nil
}

// Poller reads a source at a fixed, drift-free period. Missed slots are not caught up.
type Poller struct {
	scalar  ScalarSource
	sensor  Sensor
	clock   func() int64
	sleep   func(ms int64)
	p, due  int64
	started bool
	pending []Reading
}

func newPoller(src Source, periodS float64, clock func() int64, sleep func(int64)) (*Poller, error) {
	p, err := PeriodMs(periodS, src.MinInterval())
	if err != nil {
		return nil, err
	}
	if clock == nil {
		clock = TicksMs
	}
	if sleep == nil {
		sleep = SleepMs
	}
	return &Poller{clock: clock, sleep: sleep, p: p}, nil
}

// NewPoller polls a ScalarSource. periodS is in seconds, > 0, and is raised to the
// source's MinInterval if shorter. clock returns ms and sleep blocks for ms; nil selects
// TicksMs and SleepMs.
func NewPoller(src ScalarSource, periodS float64, clock func() int64, sleep func(ms int64)) (*Poller, error) {
	p, err := newPoller(src, periodS, clock, sleep)
	if err != nil {
		return nil, err
	}
	p.scalar = src
	return p, nil
}

// NewSensorPoller polls a Sensor: Next returns its readings one by one, in the order of
// Quantities, and the next slot starts after the last of them.
func NewSensorPoller(s Sensor, periodS float64, clock func() int64, sleep func(ms int64)) (*Poller, error) {
	if len(s.Quantities()) == 0 {
		return nil, errors.New("periph-sensors: sensor provides no quantities")
	}
	p, err := newPoller(s, periodS, clock, sleep)
	if err != nil {
		return nil, err
	}
	p.sensor = s
	return p, nil
}

// Next waits for the next slot if necessary and returns the next reading.
func (p *Poller) Next() Reading {
	if len(p.pending) > 0 {
		r := p.pending[0]
		p.pending = p.pending[1:]
		return r
	}
	p.wait()
	if p.scalar != nil {
		return p.scalar.Read()
	}
	rs := p.sensor.ReadAll()
	p.pending = rs[1:]
	return rs[0]
}

func (p *Poller) wait() {
	if !p.started {
		p.due, p.started = p.clock(), true
		return
	}
	p.due = TicksAdd(p.due, p.p)
	late := TicksDiff(p.clock(), p.due)
	if late < 0 {
		p.sleep(-late)
	} else if late >= p.p {
		p.due = TicksAdd(p.due, late/p.p*p.p)
	}
}
