package accelerometer

import (
	drv "github.com/tuhde/Periph/go/periph/chips/accelerometer"
	"github.com/tuhde/Periph/go/periph/connection"
	sensors "github.com/tuhde/periph-sensors/go"
	"github.com/tuhde/periph-sensors/go/adapters/internal/chip"
)

// Adxl345Source is the source for the ADXL345: acceleration.
type Adxl345Source struct{ chip.Source }

type adxl345Driver interface {
	Read() (float32, float32, float32, error)
}

// NewAdxl345SourceFromDriver wraps an existing periph driver.
func NewAdxl345SourceFromDriver(d adxl345Driver) *Adxl345Source {
	s := &Adxl345Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Acceleration)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.Read()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.G)
		}
		return nil
	})
	return s
}

// NewAdxl345Source constructs the periph driver NewADXL345Minimal and wraps it.
func NewAdxl345Source(conn connection.RegisterConnection) (*Adxl345Source, error) {
	d, err := drv.NewADXL345Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewAdxl345SourceFromDriver(d), nil
}

// Adxl362Source is the source for the ADXL362: acceleration.
type Adxl362Source struct{ chip.Source }

type adxl362Driver interface {
	Read() (float32, float32, float32, error)
}

// NewAdxl362SourceFromDriver wraps an existing periph driver.
func NewAdxl362SourceFromDriver(d adxl362Driver) *Adxl362Source {
	s := &Adxl362Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Acceleration)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.Read()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.G)
		}
		return nil
	})
	return s
}

// NewAdxl362Source constructs the periph driver NewADXL362Minimal and wraps it.
func NewAdxl362Source(conn connection.Connection) (*Adxl362Source, error) {
	d, err := drv.NewADXL362Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewAdxl362SourceFromDriver(d), nil
}

// Bma150Source is the source for the BMA150: acceleration.
type Bma150Source struct{ chip.Source }

type bma150Driver interface {
	Read() (float32, float32, float32, error)
}

// NewBma150SourceFromDriver wraps an existing periph driver.
func NewBma150SourceFromDriver(d bma150Driver) *Bma150Source {
	s := &Bma150Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Acceleration)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.Read()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.G)
		}
		return nil
	})
	return s
}

// NewBma150Source constructs the periph driver NewBMA150Minimal and wraps it.
func NewBma150Source(conn connection.RegisterConnection) (*Bma150Source, error) {
	d, err := drv.NewBMA150Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewBma150SourceFromDriver(d), nil
}

// Bma180Source is the source for the BMA180: acceleration.
type Bma180Source struct{ chip.Source }

type bma180Driver interface {
	Read() (float32, float32, float32, error)
}

// NewBma180SourceFromDriver wraps an existing periph driver.
func NewBma180SourceFromDriver(d bma180Driver) *Bma180Source {
	s := &Bma180Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Acceleration)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.Read()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.G)
		}
		return nil
	})
	return s
}

// NewBma180Source constructs the periph driver NewBMA180Minimal and wraps it.
func NewBma180Source(conn connection.RegisterConnection) (*Bma180Source, error) {
	d, err := drv.NewBMA180Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewBma180SourceFromDriver(d), nil
}

// Lis3dhSource is the source for the LIS3DH: acceleration.
type Lis3dhSource struct{ chip.Source }

type lis3dhDriver interface {
	Read() (float64, float64, float64, error)
}

// NewLis3dhSourceFromDriver wraps an existing periph driver.
func NewLis3dhSourceFromDriver(d lis3dhDriver) *Lis3dhSource {
	s := &Lis3dhSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Acceleration)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.Read()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.G)
		}
		return nil
	})
	return s
}

// NewLis3dhSource constructs the periph driver NewLIS3DHMinimal and wraps it.
func NewLis3dhSource(conn connection.RegisterConnection, addr uint8) (*Lis3dhSource, error) {
	d, err := drv.NewLIS3DHMinimal(conn, addr)
	if err != nil {
		return nil, err
	}
	return NewLis3dhSourceFromDriver(d), nil
}

// Mma8451qSource is the source for the MMA8451Q: acceleration.
type Mma8451qSource struct{ chip.Source }

type mma8451qDriver interface {
	Read() (float32, float32, float32, error)
}

// NewMma8451qSourceFromDriver wraps an existing periph driver.
func NewMma8451qSourceFromDriver(d mma8451qDriver) *Mma8451qSource {
	s := &Mma8451qSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Acceleration)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.Read()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.G)
		}
		return nil
	})
	return s
}

// NewMma8451qSource constructs the periph driver NewMMA8451QMinimal and wraps it.
func NewMma8451qSource(conn connection.RegisterConnection) (*Mma8451qSource, error) {
	d, err := drv.NewMMA8451QMinimal(conn)
	if err != nil {
		return nil, err
	}
	return NewMma8451qSourceFromDriver(d), nil
}

// Fxos8700Source is the source for the FXOS8700: acceleration, magnetic flux density.
type Fxos8700Source struct{ chip.Source }

type fxos8700Driver interface {
	ReadAccel() (float32, float32, float32, error)
	ReadMag() (float32, float32, float32, error)
}

// NewFxos8700SourceFromDriver wraps an existing periph driver.
func NewFxos8700SourceFromDriver(d fxos8700Driver) *Fxos8700Source {
	s := &Fxos8700Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Acceleration), chip.K(sensors.MagneticFlux)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.ReadAccel()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.G)
		}
		{
			x, y, z, err := d.ReadMag()
			if err != nil {
				return err
			}
			chip.Vector(&out[1], x, y, z, chip.UT)
		}
		return nil
	})
	return s
}

// NewFxos8700Source constructs the periph driver NewFXOS8700Minimal and wraps it.
func NewFxos8700Source(conn connection.RegisterConnection) (*Fxos8700Source, error) {
	d, err := drv.NewFXOS8700Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewFxos8700SourceFromDriver(d), nil
}

// Lsm303Source is the source for the LSM303: acceleration, magnetic flux density.
type Lsm303Source struct{ chip.Source }

type lsm303Driver interface {
	ReadAcceleration() (float32, float32, float32, error)
	ReadMagnetic() (float32, float32, float32, error)
}

// NewLsm303SourceFromDriver wraps an existing periph driver.
func NewLsm303SourceFromDriver(d lsm303Driver) *Lsm303Source {
	s := &Lsm303Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Acceleration), chip.K(sensors.MagneticFlux)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.ReadAcceleration()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.G)
		}
		{
			x, y, z, err := d.ReadMagnetic()
			if err != nil {
				return err
			}
			chip.Vector(&out[1], x, y, z, chip.UT)
		}
		return nil
	})
	return s
}

// NewLsm303Source constructs the periph driver NewLSM303Minimal and wraps it.
func NewLsm303Source(accelConn, magConn connection.RegisterConnection) (*Lsm303Source, error) {
	d, err := drv.NewLSM303Minimal(accelConn, magConn)
	if err != nil {
		return nil, err
	}
	return NewLsm303SourceFromDriver(d), nil
}
