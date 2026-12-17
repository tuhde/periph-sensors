package tof

import (
	"errors"

	drv "github.com/tuhde/Periph/go/periph/chips/tof"
	"github.com/tuhde/Periph/go/periph/connection"
	sensors "github.com/tuhde/periph-sensors/go"
	"github.com/tuhde/periph-sensors/go/adapters/internal/chip"
)

// Vl53l0xSource is the source for the VL53L0X: distance. A measurement the driver flags as invalid gives Error / Range.
type Vl53l0xSource struct{ chip.Source }

type vl53l0xDriver interface {
	Distance() (uint16, error)
	RangeValid() bool
}

// NewVl53l0xSourceFromDriver wraps an existing periph driver.
func NewVl53l0xSourceFromDriver(d vl53l0xDriver) *Vl53l0xSource {
	s := &Vl53l0xSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Distance)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Distance()
			if err != nil {
				return err
			}
			if !d.RangeValid() {
				return sensors.Range
			}
			chip.Scalar(&out[0], v, chip.MM)
		}
		return nil
	}, drv.ErrVL53L0XTimeout)
	return s
}

// NewVl53l0xSource constructs the periph driver NewVL53L0XMinimal and wraps it.
func NewVl53l0xSource(conn connection.Connection) (*Vl53l0xSource, error) {
	d, err := drv.NewVL53L0XMinimal(conn)
	if err != nil {
		return nil, err
	}
	return NewVl53l0xSourceFromDriver(d), nil
}

// Vl53l1xSource is the source for the VL53L1X: distance. A measurement the driver flags as invalid gives Error / Range.
type Vl53l1xSource struct{ chip.Source }

type vl53l1xDriver interface {
	Distance() (uint16, error)
	RangeValid() bool
}

// NewVl53l1xSourceFromDriver wraps an existing periph driver.
func NewVl53l1xSourceFromDriver(d vl53l1xDriver) *Vl53l1xSource {
	s := &Vl53l1xSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Distance)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Distance()
			if err != nil {
				return err
			}
			if !d.RangeValid() {
				return sensors.Range
			}
			chip.Scalar(&out[0], v, chip.MM)
		}
		return nil
	}, drv.ErrVL53L1XTimeout)
	return s
}

// NewVl53l1xSource constructs the periph driver NewVL53L1XMinimal and wraps it.
func NewVl53l1xSource(conn connection.Connection) (*Vl53l1xSource, error) {
	d, err := drv.NewVL53L1XMinimal(conn)
	if err != nil {
		return nil, err
	}
	return NewVl53l1xSourceFromDriver(d), nil
}

// Vl6180xSource is the source for the VL6180X: distance. A range error reported by the chip gives Error / Range.
type Vl6180xSource struct{ chip.Source }

type vl6180xDriver interface {
	ReadRange() (uint8, error)
}

// NewVl6180xSourceFromDriver wraps an existing periph driver.
func NewVl6180xSourceFromDriver(d vl6180xDriver) *Vl6180xSource {
	s := &Vl6180xSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Distance)}, 0, func(_ int64, out []sensors.Reading) error {
		v, err := d.ReadRange()
		if errors.Is(err, drv.ErrVL6180XRange) {
			return sensors.Range
		}
		if err != nil {
			return err
		}
		chip.Scalar(&out[0], v, chip.MM)
		return nil
	}, drv.ErrVL6180XTimeout)
	return s
}

// NewVl6180xSource constructs the periph driver NewVL6180XMinimal and wraps it.
func NewVl6180xSource(conn connection.RegisterConnection) (*Vl6180xSource, error) {
	d, err := drv.NewVL6180XMinimal(conn)
	if err != nil {
		return nil, err
	}
	return NewVl6180xSourceFromDriver(d), nil
}
