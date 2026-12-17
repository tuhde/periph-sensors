package pressure

import (
	drv "github.com/tuhde/Periph/go/periph/chips/pressure"
	"github.com/tuhde/Periph/go/periph/connection"
	sensors "github.com/tuhde/periph-sensors/go"
	"github.com/tuhde/periph-sensors/go/adapters/internal/chip"
)

// Bmp085Source is the source for the BMP085: pressure, temperature.
type Bmp085Source struct{ chip.Source }

type bmp085Driver interface {
	Pressure() (float64, error)
	Temperature() (float64, error)
}

// NewBmp085SourceFromDriver wraps an existing periph driver.
func NewBmp085SourceFromDriver(d bmp085Driver) *Bmp085Source {
	s := &Bmp085Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Pressure), chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Pressure()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		{
			v, err := d.Temperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.C)
		}
		return nil
	})
	return s
}

// NewBmp085Source constructs the periph driver NewBmp085Minimal and wraps it.
func NewBmp085Source(conn connection.RegisterConnection) (*Bmp085Source, error) {
	d, err := drv.NewBmp085Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewBmp085SourceFromDriver(d), nil
}

// Bmp180Source is the source for the BMP180: pressure, temperature.
type Bmp180Source struct{ chip.Source }

type bmp180Driver interface {
	Pressure() (float64, error)
	Temperature() (float64, error)
}

// NewBmp180SourceFromDriver wraps an existing periph driver.
func NewBmp180SourceFromDriver(d bmp180Driver) *Bmp180Source {
	s := &Bmp180Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Pressure), chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Pressure()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		{
			v, err := d.Temperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.C)
		}
		return nil
	})
	return s
}

// NewBmp180Source constructs the periph driver NewBmp180Minimal and wraps it.
func NewBmp180Source(conn connection.RegisterConnection) (*Bmp180Source, error) {
	d, err := drv.NewBmp180Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewBmp180SourceFromDriver(d), nil
}

// Bmp280Source is the source for the BMP280: pressure, temperature.
type Bmp280Source struct{ chip.Source }

type bmp280Driver interface {
	Pressure() (float32, error)
	Temperature() (float32, error)
}

// NewBmp280SourceFromDriver wraps an existing periph driver.
func NewBmp280SourceFromDriver(d bmp280Driver) *Bmp280Source {
	s := &Bmp280Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Pressure), chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Pressure()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.HPa)
		}
		{
			v, err := d.Temperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.C)
		}
		return nil
	})
	return s
}

// NewBmp280Source constructs the periph driver NewBMP280Minimal and wraps it.
func NewBmp280Source(conn connection.RegisterConnection) (*Bmp280Source, error) {
	d, err := drv.NewBMP280Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewBmp280SourceFromDriver(d), nil
}

// Bmp384Source is the source for the BMP384: pressure, temperature.
type Bmp384Source struct{ chip.Source }

type bmp384Driver interface {
	Pressure() (float32, error)
	Temperature() (float32, error)
}

// NewBmp384SourceFromDriver wraps an existing periph driver.
func NewBmp384SourceFromDriver(d bmp384Driver) *Bmp384Source {
	s := &Bmp384Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Pressure), chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Pressure()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.HPa)
		}
		{
			v, err := d.Temperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.C)
		}
		return nil
	})
	return s
}

// NewBmp384Source constructs the periph driver NewBMP384Minimal and wraps it.
func NewBmp384Source(conn connection.RegisterConnection) (*Bmp384Source, error) {
	d, err := drv.NewBMP384Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewBmp384SourceFromDriver(d), nil
}

// Bmp581Source is the source for the BMP581: pressure, temperature.
type Bmp581Source struct{ chip.Source }

type bmp581Driver interface {
	Pressure() (float32, error)
	Temperature() (float32, error)
}

// NewBmp581SourceFromDriver wraps an existing periph driver.
func NewBmp581SourceFromDriver(d bmp581Driver) *Bmp581Source {
	s := &Bmp581Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Pressure), chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Pressure()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		{
			v, err := d.Temperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.C)
		}
		return nil
	})
	return s
}

// NewBmp581Source constructs the periph driver NewBMP581Minimal and wraps it.
func NewBmp581Source(conn connection.RegisterConnection) (*Bmp581Source, error) {
	d, err := drv.NewBMP581Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewBmp581SourceFromDriver(d), nil
}

// Lps22dfSource is the source for the LPS22DF: pressure, temperature.
type Lps22dfSource struct{ chip.Source }

type lps22dfDriver interface {
	Pressure() (float32, error)
	Temperature() (float32, error)
}

// NewLps22dfSourceFromDriver wraps an existing periph driver.
func NewLps22dfSourceFromDriver(d lps22dfDriver) *Lps22dfSource {
	s := &Lps22dfSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Pressure), chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Pressure()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		{
			v, err := d.Temperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.C)
		}
		return nil
	})
	return s
}

// NewLps22dfSource constructs the periph driver NewLPS22DFMinimal and wraps it.
func NewLps22dfSource(conn connection.RegisterConnection) (*Lps22dfSource, error) {
	d, err := drv.NewLPS22DFMinimal(conn)
	if err != nil {
		return nil, err
	}
	return NewLps22dfSourceFromDriver(d), nil
}

// Lps22hbSource is the source for the LPS22HB: pressure, temperature.
type Lps22hbSource struct{ chip.Source }

type lps22hbDriver interface {
	Pressure() (float32, error)
	Temperature() (float32, error)
}

// NewLps22hbSourceFromDriver wraps an existing periph driver.
func NewLps22hbSourceFromDriver(d lps22hbDriver) *Lps22hbSource {
	s := &Lps22hbSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Pressure), chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Pressure()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		{
			v, err := d.Temperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.C)
		}
		return nil
	})
	return s
}

// NewLps22hbSource constructs the periph driver NewLPS22HBMinimal and wraps it.
func NewLps22hbSource(conn connection.RegisterConnection, addr uint8) (*Lps22hbSource, error) {
	d, err := drv.NewLPS22HBMinimal(conn, addr)
	if err != nil {
		return nil, err
	}
	return NewLps22hbSourceFromDriver(d), nil
}

// Lps28dfwSource is the source for the LPS28DFW: pressure, temperature.
type Lps28dfwSource struct{ chip.Source }

type lps28dfwDriver interface {
	ReadPressure() (float32, error)
	ReadTemperature() (float32, error)
}

// NewLps28dfwSourceFromDriver wraps an existing periph driver.
func NewLps28dfwSourceFromDriver(d lps28dfwDriver) *Lps28dfwSource {
	s := &Lps28dfwSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Pressure), chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.ReadPressure()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.HPa)
		}
		{
			v, err := d.ReadTemperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.C)
		}
		return nil
	})
	return s
}

// NewLps28dfwSource constructs the periph driver NewLPS28DFWMinimal and wraps it.
func NewLps28dfwSource(conn connection.RegisterConnection) (*Lps28dfwSource, error) {
	d, err := drv.NewLPS28DFWMinimal(conn)
	if err != nil {
		return nil, err
	}
	return NewLps28dfwSourceFromDriver(d), nil
}

// Lps33hwSource is the source for the LPS33HW: pressure, temperature.
type Lps33hwSource struct{ chip.Source }

type lps33hwDriver interface {
	Pressure() (float32, error)
	Temperature() (float32, error)
}

// NewLps33hwSourceFromDriver wraps an existing periph driver.
func NewLps33hwSourceFromDriver(d lps33hwDriver) *Lps33hwSource {
	s := &Lps33hwSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Pressure), chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Pressure()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		{
			v, err := d.Temperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.C)
		}
		return nil
	})
	return s
}

// NewLps33hwSource constructs the periph driver NewLPS33HWMinimal and wraps it.
func NewLps33hwSource(conn connection.RegisterConnection, addr uint8) (*Lps33hwSource, error) {
	d, err := drv.NewLPS33HWMinimal(conn, addr)
	if err != nil {
		return nil, err
	}
	return NewLps33hwSourceFromDriver(d), nil
}

// Mpl115a2Source is the source for the MPL115A2: pressure, temperature.
type Mpl115a2Source struct{ chip.Source }

type mpl115a2Driver interface {
	ReadPressure() (float64, error)
	ReadTemperature() (float64, error)
}

// NewMpl115a2SourceFromDriver wraps an existing periph driver.
func NewMpl115a2SourceFromDriver(d mpl115a2Driver) *Mpl115a2Source {
	s := &Mpl115a2Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Pressure), chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.ReadPressure()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		{
			v, err := d.ReadTemperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.C)
		}
		return nil
	})
	return s
}

// NewMpl115a2Source constructs the periph driver NewMpl115a2Minimal and wraps it.
func NewMpl115a2Source(conn connection.RegisterConnection) (*Mpl115a2Source, error) {
	d, err := drv.NewMpl115a2Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewMpl115a2SourceFromDriver(d), nil
}

// Mpl3115a2Source is the source for the MPL3115A2: pressure, temperature.
type Mpl3115a2Source struct{ chip.Source }

type mpl3115a2Driver interface {
	ReadPressure() (float32, error)
	ReadTemperature() (float32, error)
}

// NewMpl3115a2SourceFromDriver wraps an existing periph driver.
func NewMpl3115a2SourceFromDriver(d mpl3115a2Driver) *Mpl3115a2Source {
	s := &Mpl3115a2Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Pressure), chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.ReadPressure()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		{
			v, err := d.ReadTemperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.C)
		}
		return nil
	}, drv.ErrMPL3115A2Timeout)
	return s
}

// NewMpl3115a2Source constructs the periph driver NewMPL3115A2Minimal and wraps it.
func NewMpl3115a2Source(conn connection.RegisterConnection) (*Mpl3115a2Source, error) {
	d := drv.NewMPL3115A2Minimal(conn)
	return NewMpl3115a2SourceFromDriver(d), nil
}

// Ms5607Source is the source for the MS5607: pressure, temperature.
type Ms5607Source struct{ chip.Source }

type ms5607Driver interface {
	Read() (float32, float32, error)
}

// NewMs5607SourceFromDriver wraps an existing periph driver.
func NewMs5607SourceFromDriver(d ms5607Driver) *Ms5607Source {
	s := &Ms5607Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Pressure), chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			t, p, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], p, chip.SI)
			chip.Scalar(&out[1], t, chip.C)
		}
		return nil
	})
	return s
}

// NewMs5607Source constructs the periph driver NewMS5607Minimal and wraps it.
func NewMs5607Source(conn connection.Connection) (*Ms5607Source, error) {
	d := drv.NewMS5607Minimal(conn)
	return NewMs5607SourceFromDriver(d), nil
}

// Ms5611Source is the source for the MS5611: pressure, temperature.
type Ms5611Source struct{ chip.Source }

type ms5611Driver interface {
	Read() (float32, float32, error)
}

// NewMs5611SourceFromDriver wraps an existing periph driver.
func NewMs5611SourceFromDriver(d ms5611Driver) *Ms5611Source {
	s := &Ms5611Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Pressure), chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			t, p, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], p, chip.SI)
			chip.Scalar(&out[1], t, chip.C)
		}
		return nil
	})
	return s
}

// NewMs5611Source constructs the periph driver NewMS5611Minimal and wraps it.
func NewMs5611Source(conn connection.Connection) (*Ms5611Source, error) {
	d := drv.NewMS5611Minimal(conn)
	return NewMs5611SourceFromDriver(d), nil
}

// Spl06Source is the source for the SPL06: pressure, temperature.
type Spl06Source struct{ chip.Source }

type spl06Driver interface {
	Read() (drv.SPL06Measurement, error)
}

// NewSpl06SourceFromDriver wraps an existing periph driver.
func NewSpl06SourceFromDriver(d spl06Driver) *Spl06Source {
	s := &Spl06Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Pressure), chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			m, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], m.PressurePa, chip.SI)
			chip.Scalar(&out[1], m.TemperatureC, chip.C)
		}
		return nil
	}, drv.ErrSPL06Timeout)
	return s
}

// NewSpl06Source constructs the periph driver NewSPL06Minimal and wraps it.
func NewSpl06Source(conn connection.RegisterConnection) (*Spl06Source, error) {
	d, err := drv.NewSPL06Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewSpl06SourceFromDriver(d), nil
}
