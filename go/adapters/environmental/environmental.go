package environmental

import (
	drv "github.com/tuhde/Periph/go/periph/chips/environmental"
	"github.com/tuhde/Periph/go/periph/connection"
	sensors "github.com/tuhde/periph-sensors/go"
	"github.com/tuhde/periph-sensors/go/adapters/internal/chip"
)

// Aht10Source is the source for the AHT10: temperature, relative humidity.
type Aht10Source struct{ chip.Source }

type aht10Driver interface {
	Read() (float32, float32, error)
}

// NewAht10SourceFromDriver wraps an existing periph driver.
func NewAht10SourceFromDriver(d aht10Driver) *Aht10Source {
	s := &Aht10Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 1, func(_ int64, out []sensors.Reading) error {
		{
			t, h, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], t, chip.C)
			chip.Scalar(&out[1], h, chip.Pct)
		}
		return nil
	}, drv.ErrAHT10Timeout)
	return s
}

// NewAht10Source constructs the periph driver NewAHT10Minimal and wraps it.
func NewAht10Source(conn connection.Connection) (*Aht10Source, error) {
	d, err := drv.NewAHT10Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewAht10SourceFromDriver(d), nil
}

// Aht20Source is the source for the AHT20: temperature, relative humidity.
type Aht20Source struct{ chip.Source }

type aht20Driver interface {
	Read() (float32, float32, error)
}

// NewAht20SourceFromDriver wraps an existing periph driver.
func NewAht20SourceFromDriver(d aht20Driver) *Aht20Source {
	s := &Aht20Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 1, func(_ int64, out []sensors.Reading) error {
		{
			t, h, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], t, chip.C)
			chip.Scalar(&out[1], h, chip.Pct)
		}
		return nil
	}, drv.ErrAHT20Timeout)
	return s
}

// NewAht20Source constructs the periph driver NewAHT20Minimal and wraps it.
func NewAht20Source(conn connection.Connection) (*Aht20Source, error) {
	d, err := drv.NewAHT20Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewAht20SourceFromDriver(d), nil
}

// Aht21Source is the source for the AHT21: temperature, relative humidity.
type Aht21Source struct{ chip.Source }

type aht21Driver interface {
	Read() (float32, float32, error)
}

// NewAht21SourceFromDriver wraps an existing periph driver.
func NewAht21SourceFromDriver(d aht21Driver) *Aht21Source {
	s := &Aht21Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 1, func(_ int64, out []sensors.Reading) error {
		{
			t, h, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], t, chip.C)
			chip.Scalar(&out[1], h, chip.Pct)
		}
		return nil
	})
	return s
}

// NewAht21Source constructs the periph driver NewAHT21Minimal and wraps it.
func NewAht21Source(conn connection.Connection) (*Aht21Source, error) {
	d, err := drv.NewAHT21Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewAht21SourceFromDriver(d), nil
}

// Am2315Source is the source for the AM2315: temperature, relative humidity.
type Am2315Source struct{ chip.Source }

type am2315Driver interface {
	Read() (float32, float32, error)
}

// NewAm2315SourceFromDriver wraps an existing periph driver.
func NewAm2315SourceFromDriver(d am2315Driver) *Am2315Source {
	s := &Am2315Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 2, func(_ int64, out []sensors.Reading) error {
		{
			t, h, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], t, chip.C)
			chip.Scalar(&out[1], h, chip.Pct)
		}
		return nil
	})
	return s
}

// NewAm2315Source constructs the periph driver NewAM2315Minimal and wraps it.
func NewAm2315Source(conn connection.Connection) (*Am2315Source, error) {
	d := drv.NewAM2315Minimal(conn)
	return NewAm2315SourceFromDriver(d), nil
}

// Am2320Source is the source for the AM2320: temperature, relative humidity.
type Am2320Source struct{ chip.Source }

type am2320Driver interface {
	Read() (float32, float32, error)
}

// NewAm2320SourceFromDriver wraps an existing periph driver.
func NewAm2320SourceFromDriver(d am2320Driver) *Am2320Source {
	s := &Am2320Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 2, func(_ int64, out []sensors.Reading) error {
		{
			t, h, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], t, chip.C)
			chip.Scalar(&out[1], h, chip.Pct)
		}
		return nil
	})
	return s
}

// NewAm2320Source constructs the periph driver NewAM2320Minimal and wraps it.
func NewAm2320Source(conn connection.Connection) (*Am2320Source, error) {
	d := drv.NewAM2320Minimal(conn)
	return NewAm2320SourceFromDriver(d), nil
}

// Bme280Source is the source for the BME280: temperature, relative humidity, pressure.
type Bme280Source struct{ chip.Source }

type bme280Driver interface {
	Temperature() (float32, error)
	Humidity() (float32, error)
	Pressure() (float32, error)
}

// NewBme280SourceFromDriver wraps an existing periph driver.
func NewBme280SourceFromDriver(d bme280Driver) *Bme280Source {
	s := &Bme280Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature), chip.K(sensors.HumidityRel), chip.K(sensors.Pressure)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Temperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.C)
		}
		{
			v, err := d.Humidity()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.Pct)
		}
		{
			v, err := d.Pressure()
			if err != nil {
				return err
			}
			chip.Scalar(&out[2], v, chip.HPa)
		}
		return nil
	})
	return s
}

// NewBme280Source constructs the periph driver NewBME280Minimal and wraps it.
func NewBme280Source(conn connection.RegisterConnection) (*Bme280Source, error) {
	d, err := drv.NewBME280Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewBme280SourceFromDriver(d), nil
}

// Bme680Source is the source for the BME680: temperature, relative humidity, pressure.
type Bme680Source struct{ chip.Source }

type bme680Driver interface {
	Temperature() (float32, error)
	Humidity() (float32, error)
	Pressure() (float32, error)
}

// NewBme680SourceFromDriver wraps an existing periph driver.
func NewBme680SourceFromDriver(d bme680Driver) *Bme680Source {
	s := &Bme680Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature), chip.K(sensors.HumidityRel), chip.K(sensors.Pressure)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Temperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.C)
		}
		{
			v, err := d.Humidity()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.Pct)
		}
		{
			v, err := d.Pressure()
			if err != nil {
				return err
			}
			chip.Scalar(&out[2], v, chip.HPa)
		}
		return nil
	})
	return s
}

// NewBme680Source constructs the periph driver NewBME680Minimal and wraps it.
func NewBme680Source(conn connection.RegisterConnection) (*Bme680Source, error) {
	d, err := drv.NewBME680Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewBme680SourceFromDriver(d), nil
}

// Bme688Source is the source for the BME688: temperature, relative humidity, pressure.
type Bme688Source struct{ chip.Source }

type bme688Driver interface {
	Temperature() (float32, error)
	Humidity() (float32, error)
	Pressure() (float32, error)
}

// NewBme688SourceFromDriver wraps an existing periph driver.
func NewBme688SourceFromDriver(d bme688Driver) *Bme688Source {
	s := &Bme688Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature), chip.K(sensors.HumidityRel), chip.K(sensors.Pressure)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Temperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.C)
		}
		{
			v, err := d.Humidity()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.Pct)
		}
		{
			v, err := d.Pressure()
			if err != nil {
				return err
			}
			chip.Scalar(&out[2], v, chip.HPa)
		}
		return nil
	})
	return s
}

// NewBme688Source constructs the periph driver NewBME688Minimal and wraps it.
func NewBme688Source(conn connection.RegisterConnection) (*Bme688Source, error) {
	d, err := drv.NewBME688Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewBme688SourceFromDriver(d), nil
}
