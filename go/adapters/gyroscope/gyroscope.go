package gyroscope

import (
	drv "github.com/tuhde/Periph/go/periph/chips/gyroscope"
	"github.com/tuhde/Periph/go/periph/connection"
	sensors "github.com/tuhde/periph-sensors/go"
	"github.com/tuhde/periph-sensors/go/adapters/internal/chip"
)

// Fxas21002cSource is the source for the FXAS21002C: angular rate.
type Fxas21002cSource struct{ chip.Source }

type fxas21002cDriver interface {
	Gyro() (float32, float32, float32, error)
}

// NewFxas21002cSourceFromDriver wraps an existing periph driver.
func NewFxas21002cSourceFromDriver(d fxas21002cDriver) *Fxas21002cSource {
	s := &Fxas21002cSource{}
	s.Setup([]sensors.Key{chip.K(sensors.AngularRate)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.Gyro()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.SI)
		}
		return nil
	})
	return s
}

// NewFxas21002cSource constructs the periph driver NewFXAS21002CMinimal and wraps it.
func NewFxas21002cSource(conn connection.RegisterConnection) (*Fxas21002cSource, error) {
	d, err := drv.NewFXAS21002CMinimal(conn)
	if err != nil {
		return nil, err
	}
	return NewFxas21002cSourceFromDriver(d), nil
}

// L3gd20hSource is the source for the L3GD20H: angular rate.
type L3gd20hSource struct{ chip.Source }

type l3gd20hDriver interface {
	AngularRate() (float32, float32, float32, error)
}

// NewL3gd20hSourceFromDriver wraps an existing periph driver.
func NewL3gd20hSourceFromDriver(d l3gd20hDriver) *L3gd20hSource {
	s := &L3gd20hSource{}
	s.Setup([]sensors.Key{chip.K(sensors.AngularRate)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.AngularRate()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.SI)
		}
		return nil
	})
	return s
}

// NewL3gd20hSource constructs the periph driver NewL3GD20HMinimal and wraps it.
func NewL3gd20hSource(conn connection.RegisterConnection) (*L3gd20hSource, error) {
	d, err := drv.NewL3GD20HMinimal(conn)
	if err != nil {
		return nil, err
	}
	return NewL3gd20hSourceFromDriver(d), nil
}

// L3g4200dSource is the source for the L3G4200D: angular rate.
type L3g4200dSource struct{ chip.Source }

type l3g4200dDriver interface {
	AngularRate() (float32, float32, float32, error)
}

// NewL3g4200dSourceFromDriver wraps an existing periph driver.
func NewL3g4200dSourceFromDriver(d l3g4200dDriver) *L3g4200dSource {
	s := &L3g4200dSource{}
	s.Setup([]sensors.Key{chip.K(sensors.AngularRate)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.AngularRate()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.SI)
		}
		return nil
	})
	return s
}

// NewL3g4200dSource constructs the periph driver NewL3G4200DMinimal and wraps it.
func NewL3g4200dSource(conn connection.RegisterConnection) (*L3g4200dSource, error) {
	d, err := drv.NewL3G4200DMinimal(conn)
	if err != nil {
		return nil, err
	}
	return NewL3g4200dSourceFromDriver(d), nil
}

// Itg3200Source is the source for the ITG3200: angular rate.
type Itg3200Source struct{ chip.Source }

type itg3200Driver interface {
	ReadGyro() (float32, float32, float32, error)
}

// NewItg3200SourceFromDriver wraps an existing periph driver.
func NewItg3200SourceFromDriver(d itg3200Driver) *Itg3200Source {
	s := &Itg3200Source{}
	s.Setup([]sensors.Key{chip.K(sensors.AngularRate)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.ReadGyro()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.DPS)
		}
		return nil
	})
	return s
}

// NewItg3200Source constructs the periph driver NewITG3200Minimal and wraps it.
func NewItg3200Source(conn connection.RegisterConnection) (*Itg3200Source, error) {
	d, err := drv.NewITG3200Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewItg3200SourceFromDriver(d), nil
}
