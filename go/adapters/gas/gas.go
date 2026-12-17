package gas

import (
	drv "github.com/tuhde/Periph/go/periph/chips/gas"
	"github.com/tuhde/Periph/go/periph/connection"
	sensors "github.com/tuhde/periph-sensors/go"
	"github.com/tuhde/periph-sensors/go/adapters/internal/chip"
)

// Ccs811Source is the source for the CCS811: equivalent CO2, TVOC.
type Ccs811Source struct{ chip.Source }

type ccs811Driver interface {
	Read() (drv.CCS811Measurement, error)
}

// NewCcs811SourceFromDriver wraps an existing periph driver.
func NewCcs811SourceFromDriver(d ccs811Driver) *Ccs811Source {
	s := &Ccs811Source{}
	s.Setup([]sensors.Key{chip.KC(sensors.CO2, "equivalent"), chip.K(sensors.TVOC)}, 1, func(_ int64, out []sensors.Reading) error {
		{
			m, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], m.ECO2ppm, chip.PPM)
			chip.Scalar(&out[1], m.TVOCppb, chip.PPB)
		}
		return nil
	}, drv.ErrCCS811Timeout)
	return s
}

// NewCcs811Source constructs the periph driver NewCCS811Minimal and wraps it.
func NewCcs811Source(conn connection.RegisterConnection) (*Ccs811Source, error) {
	d, err := drv.NewCCS811Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewCcs811SourceFromDriver(d), nil
}

// Ens160Source is the source for the ENS160: equivalent CO2, TVOC. Validity 1 and 2 (warm-up, initial start-up)
// mark values Suspect and 3 gives NotReady. periph's ReadAirQuality fails while the
// validity is not 0, so during those phases there is normally no value to mark and the
// readings are NotReady.
type Ens160Source struct{ chip.Source }

type ens160Driver interface {
	Status() (int, error)
	ReadAirQuality() (int, float32, float32, error)
}

// NewEns160SourceFromDriver wraps an existing periph driver.
func NewEns160SourceFromDriver(d ens160Driver) *Ens160Source {
	s := &Ens160Source{}
	s.Setup([]sensors.Key{chip.KC(sensors.CO2, "equivalent"), chip.K(sensors.TVOC)}, 1, func(_ int64, out []sensors.Reading) error {
		before, err := d.Status()
		if err != nil {
			return err
		}
		if before == 3 {
			return sensors.NotReady
		}
		_, tvoc, eco2, readErr := d.ReadAirQuality()
		after, err := d.Status()
		if err != nil {
			return err
		}
		if readErr != nil {
			if after != 0 {
				return sensors.NotReady
			}
			return readErr
		}
		if after == 3 {
			return sensors.NotReady
		}
		chip.Scalar(&out[0], eco2, chip.PPM)
		chip.Scalar(&out[1], tvoc, chip.PPB)
		if after != 0 {
			chip.MarkSuspect(out)
		}
		return nil
	})
	return s
}

// NewEns160Source constructs the periph driver NewENS160Minimal and wraps it.
func NewEns160Source(conn connection.RegisterConnection) (*Ens160Source, error) {
	d, err := drv.NewENS160Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewEns160SourceFromDriver(d), nil
}

// Rrh46410Source is the source for the RRH46410: equivalent CO2, TVOC mass. Suspect until the driver reports WarmedUp.
type Rrh46410Source struct{ chip.Source }

type rrh46410Driver interface {
	Read() (drv.RRH46410Result, error)
}

// NewRrh46410SourceFromDriver wraps an existing periph driver.
func NewRrh46410SourceFromDriver(d rrh46410Driver) *Rrh46410Source {
	s := &Rrh46410Source{}
	s.Setup([]sensors.Key{chip.KC(sensors.CO2, "equivalent"), chip.K(sensors.TVOCMass)}, 3, func(_ int64, out []sensors.Reading) error {
		{
			m, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], m.ECO2PPM, chip.PPM)
			chip.Scalar(&out[1], m.TVOCMgM3, chip.MgM3)
			if !m.WarmedUp {
				chip.MarkSuspect(out)
			}
		}
		return nil
	}, drv.ErrRRH46410Timeout)
	return s
}

// NewRrh46410Source constructs the periph driver NewRRH46410Minimal and wraps it.
func NewRrh46410Source(conn connection.Connection) (*Rrh46410Source, error) {
	d, err := drv.NewRRH46410Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewRrh46410SourceFromDriver(d), nil
}

// Rrh62000Source is the source for the RRH62000: PM1, PM2.5, PM10, TVOC mass, equivalent CO2, temperature, humidity.
type Rrh62000Source struct{ chip.Source }

type rrh62000Driver interface {
	Read() (drv.RRH62000Measurement, error)
}

// NewRrh62000SourceFromDriver wraps an existing periph driver.
func NewRrh62000SourceFromDriver(d rrh62000Driver) *Rrh62000Source {
	s := &Rrh62000Source{}
	s.Setup([]sensors.Key{chip.KC(sensors.PMMass, "pm1"), chip.KC(sensors.PMMass, "pm2_5"), chip.KC(sensors.PMMass, "pm10"), chip.K(sensors.TVOCMass), chip.KC(sensors.CO2, "equivalent"), chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 1, func(_ int64, out []sensors.Reading) error {
		{
			m, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], m.PM1UgM3, chip.UgM3)
			chip.Scalar(&out[1], m.PM2_5UgM3, chip.UgM3)
			chip.Scalar(&out[2], m.PM10UgM3, chip.UgM3)
			chip.Scalar(&out[3], m.TVOC, chip.UgM3)
			chip.Scalar(&out[4], m.ECO2Ppm, chip.PPM)
			chip.Scalar(&out[5], m.TemperatureC, chip.C)
			chip.Scalar(&out[6], m.HumidityRH, chip.Pct)
		}
		return nil
	}, drv.ErrRRH62000Timeout)
	return s
}

// NewRrh62000Source constructs the periph driver NewRRH62000Minimal and wraps it.
func NewRrh62000Source(conn connection.RegisterConnection) (*Rrh62000Source, error) {
	d, err := drv.NewRRH62000Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewRrh62000SourceFromDriver(d), nil
}

// Scd30Source is the source for the SCD30: CO2, temperature, relative humidity.
type Scd30Source struct{ chip.Source }

type scd30Driver interface {
	Read() (drv.SCD30Measurement, error)
}

// NewScd30SourceFromDriver wraps an existing periph driver.
func NewScd30SourceFromDriver(d scd30Driver) *Scd30Source {
	s := &Scd30Source{}
	s.Setup([]sensors.Key{chip.K(sensors.CO2), chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 2, func(_ int64, out []sensors.Reading) error {
		{
			m, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], m.CO2Ppm, chip.PPM)
			chip.Scalar(&out[1], m.TemperatureC, chip.C)
			chip.Scalar(&out[2], m.HumidityRH, chip.Pct)
		}
		return nil
	})
	return s
}

// NewScd30Source constructs the periph driver NewSCD30Minimal and wraps it.
func NewScd30Source(conn connection.Connection) (*Scd30Source, error) {
	d, err := drv.NewSCD30Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewScd30SourceFromDriver(d), nil
}

// Scd40Source is the source for the SCD40: CO2, temperature, relative humidity.
type Scd40Source struct{ chip.Source }

type scd40Driver interface {
	Read() (drv.SCD40Measurement, error)
}

// NewScd40SourceFromDriver wraps an existing periph driver.
func NewScd40SourceFromDriver(d scd40Driver) *Scd40Source {
	s := &Scd40Source{}
	s.Setup([]sensors.Key{chip.K(sensors.CO2), chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 5, func(_ int64, out []sensors.Reading) error {
		{
			m, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], m.CO2Ppm, chip.PPM)
			chip.Scalar(&out[1], m.TemperatureC, chip.C)
			chip.Scalar(&out[2], m.HumidityRH, chip.Pct)
		}
		return nil
	})
	return s
}

// NewScd40Source constructs the periph driver NewSCD40Minimal and wraps it.
func NewScd40Source(conn connection.Connection) (*Scd40Source, error) {
	d, err := drv.NewSCD40Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewScd40SourceFromDriver(d), nil
}

// Scd41Source is the source for the SCD41: CO2, temperature, relative humidity.
type Scd41Source struct{ chip.Source }

type scd41Driver interface {
	Read() (drv.SCD41Measurement, error)
}

// NewScd41SourceFromDriver wraps an existing periph driver.
func NewScd41SourceFromDriver(d scd41Driver) *Scd41Source {
	s := &Scd41Source{}
	s.Setup([]sensors.Key{chip.K(sensors.CO2), chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 5, func(_ int64, out []sensors.Reading) error {
		{
			m, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], m.CO2Ppm, chip.PPM)
			chip.Scalar(&out[1], m.TemperatureC, chip.C)
			chip.Scalar(&out[2], m.HumidityRH, chip.Pct)
		}
		return nil
	})
	return s
}

// NewScd41Source constructs the periph driver NewSCD41Minimal and wraps it.
func NewScd41Source(conn connection.Connection) (*Scd41Source, error) {
	d, err := drv.NewSCD41Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewScd41SourceFromDriver(d), nil
}

// Sps30Source is the source for the SPS30: PM1, PM2.5, PM4, PM10.
type Sps30Source struct{ chip.Source }

type sps30Driver interface {
	Read() (drv.SPS30Mass, error)
}

// NewSps30SourceFromDriver wraps an existing periph driver.
func NewSps30SourceFromDriver(d sps30Driver) *Sps30Source {
	s := &Sps30Source{}
	s.Setup([]sensors.Key{chip.KC(sensors.PMMass, "pm1"), chip.KC(sensors.PMMass, "pm2_5"), chip.KC(sensors.PMMass, "pm4"), chip.KC(sensors.PMMass, "pm10")}, 1, func(_ int64, out []sensors.Reading) error {
		{
			m, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], m.PM1_0, chip.UgM3)
			chip.Scalar(&out[1], m.PM2_5, chip.UgM3)
			chip.Scalar(&out[2], m.PM4_0, chip.UgM3)
			chip.Scalar(&out[3], m.PM10, chip.UgM3)
		}
		return nil
	}, drv.ErrSPS30Timeout)
	return s
}

// NewSps30Source constructs the periph driver NewSPS30Minimal and wraps it.
func NewSps30Source(conn connection.Connection) (*Sps30Source, error) {
	d, err := drv.NewSPS30Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewSps30SourceFromDriver(d), nil
}

// Sgp30Source is the source for the SGP30: equivalent CO2, TVOC. Readings are Suspect for
// the first 15 s after construction. The chip's baseline algorithm requires a read every 1 s.
type Sgp30Source struct {
	chip.Source
	clock func() int64
	start int64
	warm  bool
}

type sgp30Driver interface {
	Read() (drv.SGP30Measurement, error)
}

// NewSgp30SourceFromDriver wraps an existing periph driver.
func NewSgp30SourceFromDriver(d sgp30Driver) *Sgp30Source {
	s := &Sgp30Source{clock: sensors.TicksMs, start: sensors.TicksMs()}
	keys := []sensors.Key{chip.KC(sensors.CO2, "equivalent"), chip.K(sensors.TVOC)}
	s.Setup(keys, 1, func(t int64, out []sensors.Reading) error {
		m, err := d.Read()
		if err != nil {
			return err
		}
		chip.Scalar(&out[0], m.CO2eqPpm, chip.PPM)
		chip.Scalar(&out[1], m.TVOCPpb, chip.PPB)
		s.warm = s.warm || sensors.TicksDiff(t, s.start) >= 15000
		if !s.warm {
			chip.MarkSuspect(out)
		}
		return nil
	})
	return s
}

// SetClock replaces the clock and restarts the 15 s warm-up.
func (s *Sgp30Source) SetClock(clock func() int64) {
	s.Source.SetClock(clock)
	s.clock, s.start, s.warm = clock, clock(), false
}

// NewSgp30Source constructs the periph driver NewSGP30Minimal and wraps it.
func NewSgp30Source(conn connection.Connection) (*Sgp30Source, error) {
	d, err := drv.NewSGP30Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewSgp30SourceFromDriver(d), nil
}
