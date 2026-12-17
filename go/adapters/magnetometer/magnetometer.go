package magnetometer

import (
	drv "github.com/tuhde/Periph/go/periph/chips/magnetometer"
	"github.com/tuhde/Periph/go/periph/connection"
	sensors "github.com/tuhde/periph-sensors/go"
	"github.com/tuhde/periph-sensors/go/adapters/internal/chip"
)

// Ak8975Source is the source for the AK8975: magnetic flux density.
type Ak8975Source struct{ chip.Source }

type ak8975Driver interface {
	ReadField() (float64, float64, float64, error)
}

// NewAk8975SourceFromDriver wraps an existing periph driver.
func NewAk8975SourceFromDriver(d ak8975Driver) *Ak8975Source {
	s := &Ak8975Source{}
	s.Setup([]sensors.Key{chip.K(sensors.MagneticFlux)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.ReadField()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.UT)
		}
		return nil
	}, drv.ErrAK8975Timeout)
	return s
}

// NewAk8975Source constructs the periph driver NewAK8975Minimal and wraps it.
func NewAk8975Source(conn connection.RegisterConnection) (*Ak8975Source, error) {
	d, err := drv.NewAK8975Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewAk8975SourceFromDriver(d), nil
}

// Ist8310Source is the source for the IST8310: magnetic flux density.
type Ist8310Source struct{ chip.Source }

type ist8310Driver interface {
	ReadField() (float64, float64, float64, error)
}

// NewIst8310SourceFromDriver wraps an existing periph driver.
func NewIst8310SourceFromDriver(d ist8310Driver) *Ist8310Source {
	s := &Ist8310Source{}
	s.Setup([]sensors.Key{chip.K(sensors.MagneticFlux)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.ReadField()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.UT)
		}
		return nil
	}, drv.ErrIST8310Timeout)
	return s
}

// NewIst8310Source constructs the periph driver NewIST8310Minimal and wraps it.
func NewIst8310Source(conn connection.RegisterConnection) (*Ist8310Source, error) {
	d, err := drv.NewIST8310Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewIst8310SourceFromDriver(d), nil
}

// Mag3110Source is the source for the MAG3110: magnetic flux density.
type Mag3110Source struct{ chip.Source }

type mag3110Driver interface {
	ReadField() (float64, float64, float64, error)
}

// NewMag3110SourceFromDriver wraps an existing periph driver.
func NewMag3110SourceFromDriver(d mag3110Driver) *Mag3110Source {
	s := &Mag3110Source{}
	s.Setup([]sensors.Key{chip.K(sensors.MagneticFlux)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.ReadField()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.UT)
		}
		return nil
	}, drv.ErrMAG3110Timeout)
	return s
}

// NewMag3110Source constructs the periph driver NewMAG3110Minimal and wraps it.
func NewMag3110Source(conn connection.RegisterConnection) (*Mag3110Source, error) {
	d, err := drv.NewMAG3110Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewMag3110SourceFromDriver(d), nil
}

// Hmc5883lSource is the source for the HMC5883L: magnetic flux density. An overflowed axis gives Error / Range.
type Hmc5883lSource struct{ chip.Source }

type hmc5883lDriver interface {
	MagneticField() (float64, float64, float64, error)
}

// NewHmc5883lSourceFromDriver wraps an existing periph driver.
func NewHmc5883lSourceFromDriver(d hmc5883lDriver) *Hmc5883lSource {
	s := &Hmc5883lSource{}
	s.Setup([]sensors.Key{chip.K(sensors.MagneticFlux)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.MagneticField()
			if err != nil {
				return err
			}
			// The driver reports an overflowed axis as -1 T.
			if x == -1 || y == -1 || z == -1 {
				return sensors.Range
			}
			chip.Vector(&out[0], x, y, z, chip.SI)
		}
		return nil
	})
	return s
}

// NewHmc5883lSource constructs the periph driver NewHMC5883LMinimal and wraps it.
func NewHmc5883lSource(conn connection.RegisterConnection) (*Hmc5883lSource, error) {
	d, err := drv.NewHMC5883LMinimal(conn)
	if err != nil {
		return nil, err
	}
	return NewHmc5883lSourceFromDriver(d), nil
}
