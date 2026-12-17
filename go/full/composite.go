package full

import (
	"errors"
	"math"

	sensors "github.com/tuhde/periph-sensors/go"
)

// combined is the part of Source that RedundantSensor and DerivedSensor share.
type combined struct {
	sources  []sensors.ScalarSource
	keys     [1]sensors.Key
	readings []sensors.Reading
}

func (c *combined) init(sources []sensors.ScalarSource, key sensors.Key) {
	c.sources = append([]sensors.ScalarSource(nil), sources...)
	c.keys[0] = key
	c.readings = make([]sensors.Reading, len(sources))
}

// Quantities implements sensors.Source.
func (c *combined) Quantities() []sensors.Key { return c.keys[:] }

// Trigger triggers every input.
func (c *combined) Trigger() {
	for _, s := range c.sources {
		s.Trigger()
	}
}

// IsReady reports whether every input is ready.
func (c *combined) IsReady() bool {
	for _, s := range c.sources {
		if !s.IsReady() {
			return false
		}
	}
	return true
}

// MinInterval is that of the slowest input: once it has passed, every input measures again.
func (c *combined) MinInterval() float64 {
	var m float64
	for _, s := range c.sources {
		m = math.Max(m, s.MinInterval())
	}
	return m
}

// Close closes every input.
func (c *combined) Close() {
	for _, s := range c.sources {
		s.Close()
	}
}

// Strategy is how a RedundantSensor fuses the values of its sources.
type Strategy uint8

// The fusion strategies.
const (
	Median Strategy = iota
	MeanValue
	Weighted
)

// Some returns a pointer to v, for the optional fields of RedundantOptions.
func Some[T any](v T) *T { return &v }

// RedundantOptions configures a RedundantSensor. The zero value fuses by median, without
// outlier and stale checks, excludes after 3 bad reads and readmits after 3 good ones.
type RedundantOptions struct {
	Strategy     Strategy
	Weights      []Float  // one positive weight per source, for Weighted
	MaxDeviation *Float   // outlier threshold in the quantity's unit; nil disables the check
	FailAfter    int      // consecutive bad reads before a source is excluded; 0 means 3
	RecoverAfter int      // consecutive good reads before it is readmitted; 0 means 3
	StaleAfter   *float64 // largest accepted age of a reading in seconds; nil accepts any
	// Clock returns ms in the domain of the readings' TMs; it is used for the age.
	// nil means sensors.TicksMs.
	Clock func() int64
}

// State of one source of a RedundantSensor.
type State uint8

// The states. StateSuspect is a source whose last read was bad but which is not excluded.
const (
	StateOK State = iota
	StateSuspect
	StateExcluded
)

// String returns the name of the state as written in the specification.
func (s State) String() string {
	switch s {
	case StateOK:
		return "OK"
	case StateSuspect:
		return "SUSPECT"
	case StateExcluded:
		return "EXCLUDED"
	}
	return "UNKNOWN"
}

// Health of one source of a RedundantSensor.
type Health struct {
	State     State
	Bad, Good int
	LastError sensors.ErrorCode
}

type member struct {
	bad, good                                    int
	lastError                                    sensors.ErrorCode
	excluded, disagreed, candidate, outlier, use bool
}

// RedundantSensor fuses several ScalarSources of one quantity and excludes the ones that
// keep failing. It is itself a ScalarSource.
type RedundantSensor struct {
	combined
	opt     RedundantOptions
	members []member
	scratch []Float
}

// NewRedundantSensor returns a RedundantSensor over sources. It fails if they do not
// deliver the same quantity or if an option is invalid.
func NewRedundantSensor(sources []sensors.ScalarSource, opt RedundantOptions) (*RedundantSensor, error) {
	if len(sources) == 0 {
		return nil, errors.New("periph-sensors: at least one source is required")
	}
	q := sources[0].Quantities()[0].Quantity
	equivalent := 0
	for _, s := range sources {
		k := s.Quantities()[0]
		if k.Quantity != q {
			return nil, errors.New("periph-sensors: all sources must deliver the same quantity")
		}
		if k.Channel == "equivalent" {
			equivalent++
		}
	}
	if q == sensors.CO2 && equivalent != 0 && equivalent != len(sources) {
		return nil, errors.New("periph-sensors: equivalent CO2 cannot be mixed with other CO2 channels")
	}
	switch opt.Strategy {
	case Median, MeanValue:
	case Weighted:
		if len(opt.Weights) != len(sources) {
			return nil, errors.New("periph-sensors: Weighted needs one positive weight per source")
		}
		for _, w := range opt.Weights {
			if !(w > 0) {
				return nil, errors.New("periph-sensors: Weighted needs one positive weight per source")
			}
		}
	default:
		return nil, errors.New("periph-sensors: unknown strategy")
	}
	opt.Weights = append([]Float(nil), opt.Weights...)
	if opt.MaxDeviation != nil {
		if !(*opt.MaxDeviation >= 0) {
			return nil, errors.New("periph-sensors: MaxDeviation must be >= 0")
		}
		opt.MaxDeviation = Some(*opt.MaxDeviation)
	}
	if opt.StaleAfter != nil {
		if !(*opt.StaleAfter >= 0) {
			return nil, errors.New("periph-sensors: StaleAfter must be >= 0")
		}
		opt.StaleAfter = Some(*opt.StaleAfter)
	}
	if opt.FailAfter < 0 || opt.RecoverAfter < 0 {
		return nil, errors.New("periph-sensors: FailAfter and RecoverAfter must be >= 1, or 0 for the default")
	}
	if opt.FailAfter == 0 {
		opt.FailAfter = 3
	}
	if opt.RecoverAfter == 0 {
		opt.RecoverAfter = 3
	}
	if opt.Clock == nil {
		opt.Clock = sensors.TicksMs
	}
	r := &RedundantSensor{opt: opt, members: make([]member, len(sources)),
		scratch: make([]Float, len(sources))}
	r.init(sources, sensors.Key{Quantity: q})
	return r, nil
}

func (r *RedundantSensor) isCandidate(x sensors.Reading, now int64) bool {
	if x.Quality != sensors.OK && x.Quality != sensors.Suspect {
		return false
	}
	if v := float64(x.Value); math.IsNaN(v) || math.IsInf(v, 0) {
		return false
	}
	return r.opt.StaleAfter == nil ||
		float64(sensors.TicksDiff(now, x.TMs)) <= *r.opt.StaleAfter*1000
}

// median of the values of the members selected by keep, and how many there are.
func (r *RedundantSensor) median(keep func(*member) bool) (Float, int) {
	n := 0
	for i := range r.members {
		if keep(&r.members[i]) {
			r.scratch[n] = r.readings[i].Value
			n++
		}
	}
	if n == 0 {
		return 0, 0
	}
	return sensors.MedianOf(r.scratch[:n]), n
}

func (r *RedundantSensor) fuse() (Float, int) {
	used := func(m *member) bool { return m.use }
	if r.opt.Strategy == Median {
		return r.median(used)
	}
	var total, weight Float
	n := 0
	for i := range r.members {
		if r.members[i].use {
			w := Float(1)
			if r.opt.Strategy == Weighted {
				w = r.opt.Weights[i]
			}
			total += w * r.readings[i].Value
			weight += w
			n++
		}
	}
	if n == 0 {
		return 0, 0
	}
	return total / weight, n
}

// recoveryReference is the value to judge excluded sources by while all sources are
// excluded, if there is one.
func (r *RedundantSensor) recoveryReference() (Float, bool) {
	if m, n := r.median(func(m *member) bool { return m.candidate && !m.disagreed }); n > 0 {
		return m, true
	}
	m, n := r.median(func(m *member) bool { return m.candidate })
	if n == 0 {
		return 0, false
	}
	agreeing := 0
	for _, v := range r.scratch[:n] {
		if abs(v-m) <= *r.opt.MaxDeviation {
			agreeing++
		}
	}
	return m, 2*agreeing > len(r.members)
}

// Read reads all sources and returns the fused reading. It implements sensors.ScalarSource.
func (r *RedundantSensor) Read() sensors.Reading {
	for i, s := range r.sources {
		r.readings[i] = s.Read()
	}
	now := r.opt.Clock()
	dev := r.opt.MaxDeviation
	active, allExcluded, anyTrusted := 0, true, false
	for i := range r.members {
		m := &r.members[i]
		m.candidate = r.isCandidate(r.readings[i], now)
		m.outlier = false
		m.use = m.candidate && !m.excluded
		if m.use {
			active++
		}
		allExcluded = allExcluded && m.excluded
		anyTrusted = anyTrusted || (m.candidate && !m.disagreed)
	}
	if dev != nil && active >= 3 {
		med, _ := r.median(func(m *member) bool { return m.use })
		for i := range r.members {
			m := &r.members[i]
			if m.use && abs(r.readings[i].Value-med) > *dev {
				m.outlier, m.use = true, false
			}
		}
	}
	value, used := r.fuse()
	reference, hasReference := value, used > 0
	trustedOnly := false
	if dev != nil && allExcluded {
		reference, hasReference = r.recoveryReference()
		trustedOnly = anyTrusted
	}

	oldest, first := now, true
	var lo, hi Float
	for i := range r.members {
		m := &r.members[i]
		x := r.readings[i]
		if x.Err != sensors.NoError {
			m.lastError = x.Err
		}
		if m.use {
			if first || sensors.TicksDiff(x.TMs, oldest) < 0 {
				oldest = x.TMs
			}
			if first {
				lo, hi = x.Value, x.Value
			} else {
				lo, hi = min(lo, x.Value), max(hi, x.Value)
			}
			first = false
		}
		good := m.use
		if m.excluded {
			good = m.candidate && (dev == nil || (hasReference &&
				abs(x.Value-reference) <= *dev && !(trustedOnly && m.disagreed)))
		}
		if good {
			m.disagreed = false
			m.bad = 0
			m.good++
			if m.excluded && m.good >= r.opt.RecoverAfter {
				m.excluded = false
			}
		} else {
			if m.candidate && (m.outlier || (m.excluded && used > 0)) {
				m.disagreed = true
			}
			m.good = 0
			m.bad++
			if m.bad >= r.opt.FailAfter {
				m.excluded = true
			}
		}
	}

	if used == 0 {
		return sensors.ErrorReading(r.keys[0], now, sensors.NotReady)
	}
	q := sensors.OK
	if dev != nil && used == 2 && hi-lo > *dev {
		q = sensors.Suspect
	}
	return sensors.Reading{Value: value, Quantity: r.keys[0].Quantity, TMs: oldest, Quality: q}
}

// Len is the number of sources.
func (r *RedundantSensor) Len() int { return len(r.members) }

// Health returns the health of source i.
func (r *RedundantSensor) Health(i int) Health {
	m := r.members[i]
	h := Health{Bad: m.bad, Good: m.good, LastError: m.lastError}
	switch {
	case m.excluded:
		h.State = StateExcluded
	case m.bad > 0:
		h.State = StateSuspect
	}
	return h
}

// DerivedSensor is a ScalarSource computed from other ScalarSources.
type DerivedSensor struct {
	combined
	fn     func(values []Float) Float
	values []Float
}

// NewDerivedSensor returns a source of (quantity, channel) whose value is fn of the
// values of inputs, in order. fn must not keep the slice. A NaN result or a panic in fn
// gives Error / Range.
func NewDerivedSensor(fn func(values []Float) Float, inputs []sensors.ScalarSource,
	q sensors.Quantity, channel string) (*DerivedSensor, error) {
	if len(inputs) == 0 {
		return nil, errors.New("periph-sensors: at least one input is required")
	}
	if fn == nil {
		return nil, errors.New("periph-sensors: fn is required")
	}
	d := &DerivedSensor{fn: fn, values: make([]Float, len(inputs))}
	d.init(inputs, sensors.Key{Quantity: q, Channel: channel})
	return d, nil
}

func (d *DerivedSensor) call() (v Float) {
	defer func() {
		if recover() != nil {
			v = sensors.NaN()
		}
	}()
	return d.fn(d.values)
}

// Read reads every input and returns the derived reading. It implements sensors.ScalarSource.
func (d *DerivedSensor) Read() sensors.Reading {
	for i, s := range d.sources {
		d.readings[i] = s.Read()
	}
	t := d.readings[0].TMs
	q := sensors.OK
	failed := sensors.NoError
	for i, x := range d.readings {
		if sensors.TicksDiff(x.TMs, t) < 0 {
			t = x.TMs
		}
		if x.Quality == sensors.Error && failed == sensors.NoError {
			failed = x.Err
		}
		q = max(q, x.Quality)
		d.values[i] = x.Value
	}
	if failed != sensors.NoError {
		return sensors.ErrorReading(d.keys[0], t, failed)
	}
	v := d.call()
	if v != v {
		return sensors.ErrorReading(d.keys[0], t, sensors.Range)
	}
	return sensors.Reading{Value: v, Quantity: d.keys[0].Quantity, Channel: d.keys[0].Channel,
		TMs: t, Quality: q}
}

type entry struct {
	scalar   sensors.ScalarSource
	sensor   sensors.Sensor
	callback func(sensors.Reading)
	p, due   int64
	started  bool
}

// Scheduler polls several sources, each at its own drift-free period, without goroutines.
type Scheduler struct {
	clock   func() int64
	sleep   func(ms int64)
	entries []entry
}

// NewScheduler returns a Scheduler for up to capacity sources. clock returns ms and sleep
// blocks for ms; nil selects sensors.TicksMs and sensors.SleepMs.
func NewScheduler(capacity int, clock func() int64, sleep func(ms int64)) (*Scheduler, error) {
	if capacity < 1 {
		return nil, errors.New("periph-sensors: capacity must be >= 1")
	}
	if clock == nil {
		clock = sensors.TicksMs
	}
	if sleep == nil {
		sleep = sensors.SleepMs
	}
	return &Scheduler{clock: clock, sleep: sleep, entries: make([]entry, 0, capacity)}, nil
}

func (s *Scheduler) add(src sensors.Source, periodS float64, e entry) error {
	if e.callback == nil {
		return errors.New("periph-sensors: callback is required")
	}
	p, err := sensors.PeriodMs(periodS, src.MinInterval())
	if err != nil {
		return err
	}
	if len(s.entries) == cap(s.entries) {
		return errors.New("periph-sensors: scheduler is full")
	}
	e.p = p
	s.entries = append(s.entries, e)
	return nil
}

// Add calls callback with a reading of src once per period.
func (s *Scheduler) Add(src sensors.ScalarSource, periodS float64, callback func(sensors.Reading)) error {
	return s.add(src, periodS, entry{scalar: src, callback: callback})
}

// AddSensor calls callback with every reading of sensor, once per period.
func (s *Scheduler) AddSensor(sensor sensors.Sensor, periodS float64, callback func(sensors.Reading)) error {
	return s.add(sensor, periodS, entry{sensor: sensor, callback: callback})
}

// RunOnce acquires every source that is due and returns the seconds until the next one
// is. It fails if no source has been added.
func (s *Scheduler) RunOnce() (float64, error) {
	if len(s.entries) == 0 {
		return 0, errors.New("periph-sensors: no sources added")
	}
	for i := range s.entries {
		e := &s.entries[i]
		now := s.clock()
		if !e.started {
			e.due, e.started = now, true
		}
		late := sensors.TicksDiff(now, e.due)
		if late < 0 {
			continue
		}
		e.due = sensors.TicksAdd(e.due, (late/e.p+1)*e.p)
		if e.scalar != nil {
			e.callback(e.scalar.Read())
		} else {
			for _, r := range e.sensor.ReadAll() {
				e.callback(r)
			}
		}
	}
	now := s.clock()
	wait := int64(math.MaxInt64)
	for _, e := range s.entries {
		wait = min(wait, sensors.TicksDiff(e.due, now))
	}
	return float64(max(0, wait)) / 1000, nil
}

// Run runs forever, sleeping between acquisitions. It returns only if no source has been
// added.
func (s *Scheduler) Run() error {
	for {
		wait, err := s.RunOnce()
		if err != nil {
			return err
		}
		if ms := int64(wait*1000 + 0.5); ms > 0 {
			s.sleep(ms)
		}
	}
}
