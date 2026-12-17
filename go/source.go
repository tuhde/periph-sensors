package sensors

import "errors"

// Source is what all sensors and sources have in common.
type Source interface {
	// Quantities lists what a read delivers, in order. The slice must not be modified.
	Quantities() []Key
	// Trigger starts a measurement. A no-op for most sources.
	Trigger()
	// IsReady reports whether a read would not wait.
	IsReady() bool
	// MinInterval is the shortest time between two measurements in seconds; 0 if unrestricted.
	MinInterval() float64
	// Close releases the source. It does not close the connection.
	Close()
}

// Sensor is a device that delivers one or more readings per measurement.
type Sensor interface {
	Source
	// ReadAll returns one reading per entry of Quantities, measuring if needed.
	// Measurement failures give readings of quality Error. The slice is owned by the
	// sensor and valid until the next call.
	ReadAll() []Reading
}

// ScalarSource delivers one scalar reading, in Reading.Value.
type ScalarSource interface {
	Source
	Read() Reading
}

// Vector3Source delivers one reading with a 3-vector, in Reading.Vector.
type Vector3Source interface {
	Source
	ReadVector() Reading
}

// ImageSource delivers one reading with a row-major array, in Reading.Image.
type ImageSource interface {
	Source
	ReadImage() Reading
	Width() int
	Height() int
}

// Measure performs one measurement and writes the result into out, which has one entry
// per key of the sensor, prefilled with quantity, channel, time and quality OK. It may
// change value, quality and error code of single entries. If it returns an error, every
// entry becomes an Error reading with the code FromError(err).
type Measure func(tMs int64, out []Reading) error

// BaseSensor implements Sensor on top of a Measure function, including MinInterval:
// a read sooner than the interval returns the previous readings unchanged.
type BaseSensor struct {
	keys        []Key
	measure     Measure
	clock       func() int64
	minInterval float64
	last        []Reading
	out         []Reading
	lastT       int64
	measured    bool
}

// NewSensor returns a sensor that delivers keys by calling measure. minInterval is in
// seconds. clock returns milliseconds; nil means TicksMs.
func NewSensor(keys []Key, minInterval float64, clock func() int64, measure Measure) *BaseSensor {
	s := &BaseSensor{}
	s.Init(keys, minInterval, clock, measure)
	return s
}

// Init is NewSensor for a BaseSensor embedded in another struct.
func (s *BaseSensor) Init(keys []Key, minInterval float64, clock func() int64, measure Measure) {
	if clock == nil {
		clock = TicksMs
	}
	*s = BaseSensor{keys: keys, measure: measure, clock: clock, minInterval: minInterval,
		last: make([]Reading, len(keys)), out: make([]Reading, len(keys))}
}

// SetClock replaces the clock that stamps readings and times MinInterval. clock returns
// milliseconds.
func (s *BaseSensor) SetClock(clock func() int64) { s.clock = clock }

// Quantities implements Source.
func (s *BaseSensor) Quantities() []Key { return s.keys }

// Trigger implements Source.
func (s *BaseSensor) Trigger() {}

// IsReady implements Source.
func (s *BaseSensor) IsReady() bool { return true }

// MinInterval implements Source.
func (s *BaseSensor) MinInterval() float64 { return s.minInterval }

// Close implements Source.
func (s *BaseSensor) Close() {}

func (s *BaseSensor) update() {
	now := s.clock()
	if s.measured {
		age := TicksDiff(now, s.lastT)
		if age >= 0 && float64(age) < s.minInterval*1000 {
			return
		}
	}
	for i, k := range s.keys {
		s.last[i] = Reading{Quantity: k.Quantity, Channel: k.Channel, TMs: now}
	}
	if err := s.measure(now, s.last); err != nil {
		code := FromError(err)
		for i, k := range s.keys {
			s.last[i] = ErrorReading(k, now, code)
		}
	}
	s.lastT = now
	s.measured = true
}

// ReadAll implements Sensor.
func (s *BaseSensor) ReadAll() []Reading {
	s.update()
	copy(s.out, s.last)
	return s.out
}

func (s *BaseSensor) index(q Quantity, channel string) (int, error) {
	for i, k := range s.keys {
		if k.Quantity == q && k.Channel == channel {
			return i, nil
		}
	}
	return 0, errors.New("periph-sensors: sensor does not provide " + q.String() + " \"" + channel + "\"")
}

// Channel returns a source for one scalar (quantity, channel) of the sensor. All channels
// of a sensor share its measurement. It fails if the sensor does not provide the pair or
// if the quantity is a vector.
func (s *BaseSensor) Channel(q Quantity, channel string) (ScalarSource, error) {
	i, err := s.index(q, channel)
	if err != nil {
		return nil, err
	}
	if q.IsVector() {
		return nil, errors.New("periph-sensors: " + q.String() + " is a vector, use Vector")
	}
	return &scalarChannel{channelBase{s, i}}, nil
}

// Vector returns a source for one vector (quantity, channel) of the sensor. It fails if
// the sensor does not provide the pair or if the quantity is a scalar.
func (s *BaseSensor) Vector(q Quantity, channel string) (Vector3Source, error) {
	i, err := s.index(q, channel)
	if err != nil {
		return nil, err
	}
	if !q.IsVector() {
		return nil, errors.New("periph-sensors: " + q.String() + " is a scalar, use Channel")
	}
	return &vectorChannel{channelBase{s, i}}, nil
}

type channelBase struct {
	sensor *BaseSensor
	i      int
}

func (c *channelBase) Quantities() []Key    { return c.sensor.keys[c.i : c.i+1 : c.i+1] }
func (c *channelBase) Trigger()             { c.sensor.Trigger() }
func (c *channelBase) IsReady() bool        { return c.sensor.IsReady() }
func (c *channelBase) MinInterval() float64 { return c.sensor.MinInterval() }
func (c *channelBase) Close()               { c.sensor.Close() }
func (c *channelBase) read() Reading {
	c.sensor.update()
	return c.sensor.last[c.i]
}

type scalarChannel struct{ channelBase }

func (c *scalarChannel) Read() Reading { return c.read() }

type vectorChannel struct{ channelBase }

func (c *vectorChannel) ReadVector() Reading { return c.read() }

// MockSource is a ScalarSource that replays given values, with a caller-controlled clock.
type MockSource struct {
	keys   [1]Key
	values []mockValue
	index  int
	now    int64
}

type mockValue struct {
	v    Float
	code ErrorCode
}

// NewMockSource returns a source that delivers values in order. A value is a float64, a
// float32, an int or an ErrorCode other than NoError, which produces an Error reading.
// After the last value, every read is Error / NotReady.
func NewMockSource(q Quantity, channel string, values ...any) (*MockSource, error) {
	m := &MockSource{keys: [1]Key{{q, channel}}, values: make([]mockValue, len(values))}
	for i, raw := range values {
		switch v := raw.(type) {
		case float64:
			m.values[i].v = Float(v)
		case float32:
			m.values[i].v = Float(v)
		case int:
			m.values[i].v = Float(v)
		case ErrorCode:
			if v == NoError {
				return nil, errors.New("periph-sensors: NoError is not a mock value")
			}
			m.values[i].code = v
		default:
			return nil, errors.New("periph-sensors: a mock value must be a float64, float32, int or ErrorCode")
		}
	}
	return m, nil
}

// Now returns the current clock value in ms. It can be used as the clock of a Poller.
func (m *MockSource) Now() int64 { return m.now }

// Advance moves the clock forward by ms, which must not be negative.
func (m *MockSource) Advance(ms int64) error {
	if ms < 0 {
		return errors.New("periph-sensors: ms must be >= 0")
	}
	m.now = TicksAdd(m.now, ms)
	return nil
}

// Quantities implements Source.
func (m *MockSource) Quantities() []Key { return m.keys[:] }

// Trigger implements Source.
func (m *MockSource) Trigger() {}

// IsReady implements Source.
func (m *MockSource) IsReady() bool { return true }

// MinInterval implements Source.
func (m *MockSource) MinInterval() float64 { return 0 }

// Close implements Source.
func (m *MockSource) Close() {}

// Read implements ScalarSource.
func (m *MockSource) Read() Reading {
	v := mockValue{code: NotReady}
	if m.index < len(m.values) {
		v = m.values[m.index]
		m.index++
	}
	if v.code != NoError {
		return ErrorReading(m.keys[0], m.now, v.code)
	}
	return Reading{Value: v.v, Quantity: m.keys[0].Quantity, Channel: m.keys[0].Channel, TMs: m.now}
}
