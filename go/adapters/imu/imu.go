package imu

import (
	drv "github.com/tuhde/Periph/go/periph/chips/imu"
	"github.com/tuhde/Periph/go/periph/connection"
	sensors "github.com/tuhde/periph-sensors/go"
	"github.com/tuhde/periph-sensors/go/adapters/internal/chip"
)

// Icm20948Source is the source for the ICM20948: acceleration, angular rate.
type Icm20948Source struct{ chip.Source }

type icm20948Driver interface {
	Accel() (float32, float32, float32, error)
	Gyro() (float32, float32, float32, error)
}

// NewIcm20948SourceFromDriver wraps an existing periph driver.
func NewIcm20948SourceFromDriver(d icm20948Driver) *Icm20948Source {
	s := &Icm20948Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Acceleration), chip.K(sensors.AngularRate)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.Accel()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.SI)
		}
		{
			x, y, z, err := d.Gyro()
			if err != nil {
				return err
			}
			chip.Vector(&out[1], x, y, z, chip.SI)
		}
		return nil
	})
	return s
}

// NewIcm20948Source constructs the periph driver NewICM20948Minimal and wraps it.
func NewIcm20948Source(conn connection.RegisterConnection) (*Icm20948Source, error) {
	d, err := drv.NewICM20948Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewIcm20948SourceFromDriver(d), nil
}

// Lsm6dslSource is the source for the LSM6DSL: acceleration, angular rate.
type Lsm6dslSource struct{ chip.Source }

type lsm6dslDriver interface {
	Accel() (float32, float32, float32, error)
	Gyro() (float32, float32, float32, error)
}

// NewLsm6dslSourceFromDriver wraps an existing periph driver.
func NewLsm6dslSourceFromDriver(d lsm6dslDriver) *Lsm6dslSource {
	s := &Lsm6dslSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Acceleration), chip.K(sensors.AngularRate)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.Accel()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.SI)
		}
		{
			x, y, z, err := d.Gyro()
			if err != nil {
				return err
			}
			chip.Vector(&out[1], x, y, z, chip.SI)
		}
		return nil
	})
	return s
}

// NewLsm6dslSource constructs the periph driver NewLSM6DSLMinimal and wraps it.
func NewLsm6dslSource(conn connection.RegisterConnection) (*Lsm6dslSource, error) {
	d, err := drv.NewLSM6DSLMinimal(conn)
	if err != nil {
		return nil, err
	}
	return NewLsm6dslSourceFromDriver(d), nil
}

// Mpu6050Source is the source for the MPU6050: acceleration, angular rate.
type Mpu6050Source struct{ chip.Source }

type mpu6050Driver interface {
	Accel() (float32, float32, float32, error)
	Gyro() (float32, float32, float32, error)
}

// NewMpu6050SourceFromDriver wraps an existing periph driver.
func NewMpu6050SourceFromDriver(d mpu6050Driver) *Mpu6050Source {
	s := &Mpu6050Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Acceleration), chip.K(sensors.AngularRate)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.Accel()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.SI)
		}
		{
			x, y, z, err := d.Gyro()
			if err != nil {
				return err
			}
			chip.Vector(&out[1], x, y, z, chip.SI)
		}
		return nil
	})
	return s
}

// NewMpu6050Source constructs the periph driver NewMPU6050Minimal and wraps it.
func NewMpu6050Source(conn connection.RegisterConnection) (*Mpu6050Source, error) {
	d, err := drv.NewMPU6050Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewMpu6050SourceFromDriver(d), nil
}

// Mpu9250Source is the source for the MPU9250: acceleration, angular rate.
type Mpu9250Source struct{ chip.Source }

type mpu9250Driver interface {
	Accel() (float32, float32, float32, error)
	Gyro() (float32, float32, float32, error)
}

// NewMpu9250SourceFromDriver wraps an existing periph driver.
func NewMpu9250SourceFromDriver(d mpu9250Driver) *Mpu9250Source {
	s := &Mpu9250Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Acceleration), chip.K(sensors.AngularRate)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.Accel()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.SI)
		}
		{
			x, y, z, err := d.Gyro()
			if err != nil {
				return err
			}
			chip.Vector(&out[1], x, y, z, chip.SI)
		}
		return nil
	})
	return s
}

// NewMpu9250Source constructs the periph driver NewMPU9250Minimal and wraps it.
func NewMpu9250Source(conn connection.RegisterConnection) (*Mpu9250Source, error) {
	d, err := drv.NewMPU9250Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewMpu9250SourceFromDriver(d), nil
}

// Mpu9255Source is the source for the MPU9255: acceleration, angular rate.
type Mpu9255Source struct{ chip.Source }

type mpu9255Driver interface {
	Accel() (float32, float32, float32, error)
	Gyro() (float32, float32, float32, error)
}

// NewMpu9255SourceFromDriver wraps an existing periph driver.
func NewMpu9255SourceFromDriver(d mpu9255Driver) *Mpu9255Source {
	s := &Mpu9255Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Acceleration), chip.K(sensors.AngularRate)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.Accel()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.SI)
		}
		{
			x, y, z, err := d.Gyro()
			if err != nil {
				return err
			}
			chip.Vector(&out[1], x, y, z, chip.SI)
		}
		return nil
	})
	return s
}

// NewMpu9255Source constructs the periph driver NewMPU9255Minimal and wraps it.
func NewMpu9255Source(conn connection.RegisterConnection) (*Mpu9255Source, error) {
	d, err := drv.NewMPU9255Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewMpu9255SourceFromDriver(d), nil
}

// Qmi8658aSource is the source for the QMI8658A: acceleration, angular rate.
type Qmi8658aSource struct{ chip.Source }

type qmi8658aDriver interface {
	Accel() (float32, float32, float32, error)
	Gyro() (float32, float32, float32, error)
}

// NewQmi8658aSourceFromDriver wraps an existing periph driver.
func NewQmi8658aSourceFromDriver(d qmi8658aDriver) *Qmi8658aSource {
	s := &Qmi8658aSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Acceleration), chip.K(sensors.AngularRate)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.Accel()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.SI)
		}
		{
			x, y, z, err := d.Gyro()
			if err != nil {
				return err
			}
			chip.Vector(&out[1], x, y, z, chip.SI)
		}
		return nil
	})
	return s
}

// NewQmi8658aSource constructs the periph driver NewQMI8658AMinimal and wraps it.
func NewQmi8658aSource(conn connection.RegisterConnection) (*Qmi8658aSource, error) {
	d, err := drv.NewQMI8658AMinimal(conn)
	if err != nil {
		return nil, err
	}
	return NewQmi8658aSourceFromDriver(d), nil
}

// Bno055Source is the source for the BNO055: acceleration, magnetic flux density. Uses the Full driver.
type Bno055Source struct{ chip.Source }

type bno055Driver interface {
	Acceleration() (float32, float32, float32, error)
	MagneticField() (float32, float32, float32, error)
}

// NewBno055SourceFromDriver wraps an existing periph driver.
func NewBno055SourceFromDriver(d bno055Driver) *Bno055Source {
	s := &Bno055Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Acceleration), chip.K(sensors.MagneticFlux)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.Acceleration()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.SI)
		}
		{
			x, y, z, err := d.MagneticField()
			if err != nil {
				return err
			}
			chip.Vector(&out[1], x, y, z, chip.UT)
		}
		return nil
	})
	return s
}

// NewBno055Source constructs the periph driver NewBNO055Full and wraps it.
func NewBno055Source(conn connection.RegisterConnection) (*Bno055Source, error) {
	d, err := drv.NewBNO055Full(conn)
	if err != nil {
		return nil, err
	}
	return NewBno055SourceFromDriver(d), nil
}

// Icm20948MagSource is the source for the ICM20948 with its magnetometer: acceleration, angular
// rate, magnetic flux density.
type Icm20948MagSource struct{ chip.Source }

type icm20948MagDriver interface {
	Accel() (float32, float32, float32, error)
	Gyro() (float32, float32, float32, error)
	Mag() (float32, float32, float32, error)
}

// NewIcm20948MagSourceFromDriver wraps an existing periph ICM20948Full on which EnableMag has
// been called. Without EnableMag every reading is an error.
func NewIcm20948MagSourceFromDriver(d icm20948MagDriver) *Icm20948MagSource {
	s := &Icm20948MagSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Acceleration), chip.K(sensors.AngularRate), chip.K(sensors.MagneticFlux)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.Accel()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.SI)
		}
		{
			x, y, z, err := d.Gyro()
			if err != nil {
				return err
			}
			chip.Vector(&out[1], x, y, z, chip.SI)
		}
		{
			x, y, z, err := d.Mag()
			if err != nil {
				return err
			}
			chip.Vector(&out[2], x, y, z, chip.UT)
		}
		return nil
	})
	return s
}

// Mpu9250MagSource is the source for the MPU9250 with its magnetometer: acceleration, angular
// rate, magnetic flux density.
type Mpu9250MagSource struct{ chip.Source }

type mpu9250MagDriver interface {
	Accel() (float32, float32, float32, error)
	Gyro() (float32, float32, float32, error)
	Mag() (float32, float32, float32, error)
}

// NewMpu9250MagSourceFromDriver wraps an existing periph MPU9250Full on which EnableMag has
// been called. Without EnableMag every reading is an error.
func NewMpu9250MagSourceFromDriver(d mpu9250MagDriver) *Mpu9250MagSource {
	s := &Mpu9250MagSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Acceleration), chip.K(sensors.AngularRate), chip.K(sensors.MagneticFlux)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.Accel()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.SI)
		}
		{
			x, y, z, err := d.Gyro()
			if err != nil {
				return err
			}
			chip.Vector(&out[1], x, y, z, chip.SI)
		}
		{
			x, y, z, err := d.Mag()
			if err != nil {
				return err
			}
			chip.Vector(&out[2], x, y, z, chip.UT)
		}
		return nil
	})
	return s
}

// Mpu9255MagSource is the source for the MPU9255 with its magnetometer: acceleration, angular
// rate, magnetic flux density.
type Mpu9255MagSource struct{ chip.Source }

type mpu9255MagDriver interface {
	Accel() (float32, float32, float32, error)
	Gyro() (float32, float32, float32, error)
	Mag() (float32, float32, float32, error)
}

// NewMpu9255MagSourceFromDriver wraps an existing periph MPU9255Full on which EnableMag has
// been called. Without EnableMag every reading is an error.
func NewMpu9255MagSourceFromDriver(d mpu9255MagDriver) *Mpu9255MagSource {
	s := &Mpu9255MagSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Acceleration), chip.K(sensors.AngularRate), chip.K(sensors.MagneticFlux)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			x, y, z, err := d.Accel()
			if err != nil {
				return err
			}
			chip.Vector(&out[0], x, y, z, chip.SI)
		}
		{
			x, y, z, err := d.Gyro()
			if err != nil {
				return err
			}
			chip.Vector(&out[1], x, y, z, chip.SI)
		}
		{
			x, y, z, err := d.Mag()
			if err != nil {
				return err
			}
			chip.Vector(&out[2], x, y, z, chip.UT)
		}
		return nil
	})
	return s
}
