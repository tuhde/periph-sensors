package light

import (
	"errors"

	drv "github.com/tuhde/Periph/go/periph/chips/light"
	"github.com/tuhde/Periph/go/periph/connection"
	sensors "github.com/tuhde/periph-sensors/go"
	"github.com/tuhde/periph-sensors/go/adapters/internal/chip"
)

// Apds9930Source is the source for the APDS9930: illuminance.
type Apds9930Source struct{ chip.Source }

type apds9930Driver interface {
	Lux() (float64, error)
}

// NewApds9930SourceFromDriver wraps an existing periph driver.
func NewApds9930SourceFromDriver(d apds9930Driver) *Apds9930Source {
	s := &Apds9930Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Illuminance)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Lux()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		return nil
	})
	return s
}

// NewApds9930Source constructs the periph driver NewAPDS9930Minimal and wraps it.
func NewApds9930Source(conn connection.RegisterConnection) (*Apds9930Source, error) {
	d, err := drv.NewAPDS9930Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewApds9930SourceFromDriver(d), nil
}

// Bh1750Source is the source for the BH1750: illuminance.
type Bh1750Source struct{ chip.Source }

type bh1750Driver interface {
	Read() (float32, error)
}

// NewBh1750SourceFromDriver wraps an existing periph driver.
func NewBh1750SourceFromDriver(d bh1750Driver) *Bh1750Source {
	s := &Bh1750Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Illuminance)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		return nil
	})
	return s
}

// NewBh1750Source constructs the periph driver NewBH1750Minimal and wraps it.
func NewBh1750Source(conn connection.Connection) (*Bh1750Source, error) {
	d := drv.NewBH1750Minimal(conn)
	return NewBh1750SourceFromDriver(d), nil
}

// Max44009Source is the source for the MAX44009: illuminance.
type Max44009Source struct{ chip.Source }

type max44009Driver interface {
	Lux() (float32, error)
}

// NewMax44009SourceFromDriver wraps an existing periph driver.
func NewMax44009SourceFromDriver(d max44009Driver) *Max44009Source {
	s := &Max44009Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Illuminance)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Lux()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		return nil
	})
	return s
}

// NewMax44009Source constructs the periph driver NewMAX44009Minimal and wraps it.
func NewMax44009Source(conn connection.RegisterConnection) (*Max44009Source, error) {
	d, err := drv.NewMAX44009Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewMax44009SourceFromDriver(d), nil
}

// Tsl2561Source is the source for the TSL2561: illuminance.
type Tsl2561Source struct{ chip.Source }

type tsl2561Driver interface {
	ReadLux() (float32, error)
}

// NewTsl2561SourceFromDriver wraps an existing periph driver.
func NewTsl2561SourceFromDriver(d tsl2561Driver) *Tsl2561Source {
	s := &Tsl2561Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Illuminance)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.ReadLux()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		return nil
	})
	return s
}

// NewTsl2561Source constructs the periph driver NewTSL2561Minimal and wraps it.
func NewTsl2561Source(conn connection.RegisterConnection) (*Tsl2561Source, error) {
	d, err := drv.NewTSL2561Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewTsl2561SourceFromDriver(d), nil
}

// Tsl2591Source is the source for the TSL2591: illuminance.
type Tsl2591Source struct{ chip.Source }

type tsl2591Driver interface {
	Read() (float32, error)
}

// NewTsl2591SourceFromDriver wraps an existing periph driver.
func NewTsl2591SourceFromDriver(d tsl2591Driver) *Tsl2591Source {
	s := &Tsl2591Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Illuminance)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		return nil
	}, drv.ErrTSL2591Timeout)
	return s
}

// NewTsl2591Source constructs the periph driver NewTSL2591Minimal and wraps it.
func NewTsl2591Source(conn connection.RegisterConnection) (*Tsl2591Source, error) {
	d, err := drv.NewTSL2591Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewTsl2591SourceFromDriver(d), nil
}

// Vcnl4040Source is the source for the VCNL4040: illuminance.
type Vcnl4040Source struct{ chip.Source }

type vcnl4040Driver interface {
	ReadLux() (float32, error)
}

// NewVcnl4040SourceFromDriver wraps an existing periph driver.
func NewVcnl4040SourceFromDriver(d vcnl4040Driver) *Vcnl4040Source {
	s := &Vcnl4040Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Illuminance)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.ReadLux()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		return nil
	})
	return s
}

// NewVcnl4040Source constructs the periph driver NewVCNL4040Minimal and wraps it.
func NewVcnl4040Source(conn connection.RegisterConnection) (*Vcnl4040Source, error) {
	d, err := drv.NewVCNL4040Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewVcnl4040SourceFromDriver(d), nil
}

// Vcnl4200Source is the source for the VCNL4200: illuminance.
type Vcnl4200Source struct{ chip.Source }

type vcnl4200Driver interface {
	ReadLux() (float32, error)
}

// NewVcnl4200SourceFromDriver wraps an existing periph driver.
func NewVcnl4200SourceFromDriver(d vcnl4200Driver) *Vcnl4200Source {
	s := &Vcnl4200Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Illuminance)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.ReadLux()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		return nil
	})
	return s
}

// NewVcnl4200Source constructs the periph driver NewVCNL4200Minimal and wraps it.
func NewVcnl4200Source(conn connection.RegisterConnection) (*Vcnl4200Source, error) {
	d, err := drv.NewVCNL4200Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewVcnl4200SourceFromDriver(d), nil
}

// Veml7700Source is the source for the VEML7700: illuminance.
type Veml7700Source struct{ chip.Source }

type veml7700Driver interface {
	ReadLux() (float32, error)
}

// NewVeml7700SourceFromDriver wraps an existing periph driver.
func NewVeml7700SourceFromDriver(d veml7700Driver) *Veml7700Source {
	s := &Veml7700Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Illuminance)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.ReadLux()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		return nil
	})
	return s
}

// NewVeml7700Source constructs the periph driver NewVEML7700Minimal and wraps it.
func NewVeml7700Source(conn connection.RegisterConnection) (*Veml7700Source, error) {
	d, err := drv.NewVEML7700Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewVeml7700SourceFromDriver(d), nil
}

// Veml6075Source is the source for the VEML6075: irradiance on channels "uva" and "uvb". Uses the Full driver.
type Veml6075Source struct{ chip.Source }

type veml6075Driver interface {
	ReadUVAIrradiance() (float32, error)
	ReadUVBIrradiance() (float32, error)
}

// NewVeml6075SourceFromDriver wraps an existing periph driver.
func NewVeml6075SourceFromDriver(d veml6075Driver) *Veml6075Source {
	s := &Veml6075Source{}
	s.Setup([]sensors.Key{chip.KC(sensors.Irradiance, "uva"), chip.KC(sensors.Irradiance, "uvb")}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.ReadUVAIrradiance()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		{
			v, err := d.ReadUVBIrradiance()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.SI)
		}
		return nil
	})
	return s
}

// NewVeml6075Source constructs the periph driver NewVEML6075Full and wraps it.
func NewVeml6075Source(conn connection.RegisterConnection) (*Veml6075Source, error) {
	d, err := drv.NewVEML6075Full(conn)
	if err != nil {
		return nil, err
	}
	return NewVeml6075SourceFromDriver(d), nil
}

// Veml6070Source is the source for the VEML6070: UVA irradiance on channel "uva". Uses the
// Full driver.
type Veml6070Source struct{ chip.Source }

type veml6070Driver interface {
	ReadIrradiance(rsetKohm float32) (float32, error)
}

// NewVeml6070SourceFromDriver wraps an existing, initialised periph driver. rsetKohm is
// the RSET resistor in kΩ and must be > 0.
func NewVeml6070SourceFromDriver(d veml6070Driver, rsetKohm float32) (*Veml6070Source, error) {
	if !(rsetKohm > 0) {
		return nil, errors.New("periph-sensors: rsetKohm must be > 0")
	}
	s := &Veml6070Source{}
	s.Setup([]sensors.Key{chip.KC(sensors.Irradiance, "uva")}, 0, func(_ int64, out []sensors.Reading) error {
		v, err := d.ReadIrradiance(rsetKohm)
		if err != nil {
			return err
		}
		chip.Scalar(&out[0], v, chip.SI)
		return nil
	})
	return s, nil
}

// NewVeml6070Source constructs and initialises the periph driver NewVEML6070Full on conn
// (address 0x38) and connMSB (address 0x39) and wraps it.
func NewVeml6070Source(conn, connMSB connection.Connection, rsetKohm float32) (*Veml6070Source, error) {
	d := drv.NewVEML6070Full(conn, connMSB, nil)
	if err := d.Init(); err != nil {
		return nil, err
	}
	return NewVeml6070SourceFromDriver(d, rsetKohm)
}
