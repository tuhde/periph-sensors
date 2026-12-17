package power

import (
	"math"

	drv "github.com/tuhde/Periph/go/periph/chips/power"
	"github.com/tuhde/Periph/go/periph/connection"
	sensors "github.com/tuhde/periph-sensors/go"
	"github.com/tuhde/periph-sensors/go/adapters/internal/chip"
)

// Ina219Source is the source for the INA219: bus voltage, shunt voltage, current, power.
type Ina219Source struct{ chip.Source }

type ina219Driver interface {
	Voltage() (float32, error)
	ShuntVoltage() (float32, error)
	Current() (float32, error)
	Power() (float32, error)
}

// NewIna219SourceFromDriver wraps an existing periph driver.
func NewIna219SourceFromDriver(d ina219Driver) *Ina219Source {
	s := &Ina219Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Voltage), chip.KC(sensors.Voltage, "shunt"), chip.K(sensors.Current), chip.K(sensors.Power)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Voltage()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		{
			v, err := d.ShuntVoltage()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.SI)
		}
		{
			v, err := d.Current()
			if err != nil {
				return err
			}
			chip.Scalar(&out[2], v, chip.SI)
		}
		{
			v, err := d.Power()
			if err != nil {
				return err
			}
			chip.Scalar(&out[3], v, chip.SI)
		}
		return nil
	})
	return s
}

// NewIna219Source constructs the periph driver NewINA219Minimal and wraps it.
func NewIna219Source(conn connection.RegisterConnection, rShunt, maxCurrent float32) (*Ina219Source, error) {
	d, err := drv.NewINA219Minimal(conn, rShunt, maxCurrent)
	if err != nil {
		return nil, err
	}
	return NewIna219SourceFromDriver(d), nil
}

// Ina226Source is the source for the INA226: bus voltage, shunt voltage, current, power.
type Ina226Source struct{ chip.Source }

type ina226Driver interface {
	Voltage() (float32, error)
	ShuntVoltage() (float32, error)
	Current() (float32, error)
	Power() (float32, error)
}

// NewIna226SourceFromDriver wraps an existing periph driver.
func NewIna226SourceFromDriver(d ina226Driver) *Ina226Source {
	s := &Ina226Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Voltage), chip.KC(sensors.Voltage, "shunt"), chip.K(sensors.Current), chip.K(sensors.Power)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Voltage()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		{
			v, err := d.ShuntVoltage()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.SI)
		}
		{
			v, err := d.Current()
			if err != nil {
				return err
			}
			chip.Scalar(&out[2], v, chip.SI)
		}
		{
			v, err := d.Power()
			if err != nil {
				return err
			}
			chip.Scalar(&out[3], v, chip.SI)
		}
		return nil
	})
	return s
}

// NewIna226Source constructs the periph driver NewINA226Minimal and wraps it.
func NewIna226Source(conn connection.RegisterConnection, rShunt, maxCurrent float32) (*Ina226Source, error) {
	d, err := drv.NewINA226Minimal(conn, rShunt, maxCurrent)
	if err != nil {
		return nil, err
	}
	return NewIna226SourceFromDriver(d), nil
}

// Ina260Source is the source for the INA260: voltage, current, power.
type Ina260Source struct{ chip.Source }

type ina260Driver interface {
	Voltage() (float32, error)
	Current() (float32, error)
	Power() (float32, error)
}

// NewIna260SourceFromDriver wraps an existing periph driver.
func NewIna260SourceFromDriver(d ina260Driver) *Ina260Source {
	s := &Ina260Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Voltage), chip.K(sensors.Current), chip.K(sensors.Power)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Voltage()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		{
			v, err := d.Current()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.SI)
		}
		{
			v, err := d.Power()
			if err != nil {
				return err
			}
			chip.Scalar(&out[2], v, chip.SI)
		}
		return nil
	})
	return s
}

// NewIna260Source constructs the periph driver NewINA260Minimal and wraps it.
func NewIna260Source(conn connection.RegisterConnection) (*Ina260Source, error) {
	d, err := drv.NewINA260Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewIna260SourceFromDriver(d), nil
}

// Ltc4151Source is the source for the LTC4151: voltage, current, power.
type Ltc4151Source struct{ chip.Source }

type ltc4151Driver interface {
	Voltage() (float32, error)
	Current() (float32, error)
	Power() (float32, error)
}

// NewLtc4151SourceFromDriver wraps an existing periph driver.
func NewLtc4151SourceFromDriver(d ltc4151Driver) *Ltc4151Source {
	s := &Ltc4151Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Voltage), chip.K(sensors.Current), chip.K(sensors.Power)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Voltage()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		{
			v, err := d.Current()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.SI)
		}
		{
			v, err := d.Power()
			if err != nil {
				return err
			}
			chip.Scalar(&out[2], v, chip.SI)
		}
		return nil
	}, drv.ErrLTC4151Timeout)
	return s
}

// NewLtc4151Source constructs the periph driver NewLTC4151Minimal and wraps it.
func NewLtc4151Source(conn connection.RegisterConnection, rSense float32) (*Ltc4151Source, error) {
	d, err := drv.NewLTC4151Minimal(conn, rSense)
	if err != nil {
		return nil, err
	}
	return NewLtc4151SourceFromDriver(d), nil
}

// Lm25066Source is the source for the LM25066: input and output ("out") voltage, current, power, temperature ("internal").
type Lm25066Source struct{ chip.Source }

type lm25066Driver interface {
	VoltageIn() (float64, error)
	VoltageOut() (float64, error)
	Current() (float64, error)
	Power() (float64, error)
	Temperature() (float64, error)
}

// NewLm25066SourceFromDriver wraps an existing periph driver.
func NewLm25066SourceFromDriver(d lm25066Driver) *Lm25066Source {
	s := &Lm25066Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Voltage), chip.KC(sensors.Voltage, "out"), chip.K(sensors.Current), chip.K(sensors.Power), chip.KC(sensors.Temperature, "internal")}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.VoltageIn()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		{
			v, err := d.VoltageOut()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.SI)
		}
		{
			v, err := d.Current()
			if err != nil {
				return err
			}
			chip.Scalar(&out[2], v, chip.SI)
		}
		{
			v, err := d.Power()
			if err != nil {
				return err
			}
			chip.Scalar(&out[3], v, chip.SI)
		}
		{
			v, err := d.Temperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[4], v, chip.C)
		}
		return nil
	})
	return s
}

// NewLm25066Source constructs the periph driver NewLM25066Minimal and wraps it.
func NewLm25066Source(conn connection.RegisterConnection, rSenseMohm float64, currentLimitHigh bool) (*Lm25066Source, error) {
	d := drv.NewLM25066Minimal(conn, rSenseMohm, currentLimitHigh)
	return NewLm25066SourceFromDriver(d), nil
}

// Lc709203fSource is the source for the LC709203F: cell voltage, state of charge, temperature ("cell").
type Lc709203fSource struct{ chip.Source }

type lc709203fDriver interface {
	Voltage() (float32, error)
	Percent() (float32, error)
	Temperature() (float32, error)
}

// NewLc709203fSourceFromDriver wraps an existing periph driver.
func NewLc709203fSourceFromDriver(d lc709203fDriver) *Lc709203fSource {
	s := &Lc709203fSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Voltage), chip.K(sensors.ChargeState), chip.KC(sensors.Temperature, "cell")}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Voltage()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		{
			v, err := d.Percent()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.Pct)
		}
		{
			v, err := d.Temperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[2], v, chip.C)
		}
		return nil
	})
	return s
}

// NewLc709203fSource constructs the periph driver NewLC709203FMinimal and wraps it.
func NewLc709203fSource(conn connection.RegisterConnection, capacityMah int, profile uint8) (*Lc709203fSource, error) {
	d, err := drv.NewLC709203FMinimal(conn, capacityMah, profile)
	if err != nil {
		return nil, err
	}
	return NewLc709203fSourceFromDriver(d), nil
}

// Max17048Source is the source for the MAX17048: cell voltage, state of charge.
type Max17048Source struct{ chip.Source }

type max17048Driver interface {
	Voltage() (float32, error)
	Percent() (float32, error)
}

// NewMax17048SourceFromDriver wraps an existing periph driver.
func NewMax17048SourceFromDriver(d max17048Driver) *Max17048Source {
	s := &Max17048Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Voltage), chip.K(sensors.ChargeState)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.Voltage()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		{
			v, err := d.Percent()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.Pct)
		}
		return nil
	})
	return s
}

// NewMax17048Source constructs the periph driver NewMax17048Minimal and wraps it.
func NewMax17048Source(conn connection.RegisterConnection, cells uint8) (*Max17048Source, error) {
	d, err := drv.NewMax17048Minimal(conn, cells)
	if err != nil {
		return nil, err
	}
	return NewMax17048SourceFromDriver(d), nil
}

// Axp2101Source is the source for the AXP2101: battery voltage, state of charge.
type Axp2101Source struct{ chip.Source }

type axp2101Driver interface {
	BatteryVoltage() (float64, error)
	BatteryPercent() (int, error)
}

// NewAxp2101SourceFromDriver wraps an existing periph driver.
func NewAxp2101SourceFromDriver(d axp2101Driver) *Axp2101Source {
	s := &Axp2101Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Voltage), chip.K(sensors.ChargeState)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.BatteryVoltage()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.SI)
		}
		{
			v, err := d.BatteryPercent()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.Pct)
		}
		return nil
	})
	return s
}

// NewAxp2101Source constructs the periph driver NewAXP2101Minimal and wraps it.
func NewAxp2101Source(conn connection.RegisterConnection) (*Axp2101Source, error) {
	d, err := drv.NewAXP2101Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewAxp2101SourceFromDriver(d), nil
}

// Ina3221Source is the source for the INA3221: voltage, current and power on channels "ch1", "ch2", "ch3".
type Ina3221Source struct{ chip.Source }

type ina3221Driver interface {
	Voltage(channel uint8) (float32, error)
	Current(channel uint8) (float32, error)
	Power(channel uint8) (float32, error)
}

// NewIna3221SourceFromDriver wraps an existing periph driver.
func NewIna3221SourceFromDriver(d ina3221Driver) *Ina3221Source {
	s := &Ina3221Source{}
	s.Setup([]sensors.Key{chip.KC(sensors.Voltage, "ch1"), chip.KC(sensors.Current, "ch1"), chip.KC(sensors.Power, "ch1"), chip.KC(sensors.Voltage, "ch2"), chip.KC(sensors.Current, "ch2"), chip.KC(sensors.Power, "ch2"), chip.KC(sensors.Voltage, "ch3"), chip.KC(sensors.Current, "ch3"), chip.KC(sensors.Power, "ch3")}, 0, func(_ int64, out []sensors.Reading) error {
		for i := uint8(0); i < 3; i++ {
			v, err := d.Voltage(i + 1)
			if err != nil {
				return err
			}
			c, err := d.Current(i + 1)
			if err != nil {
				return err
			}
			p, err := d.Power(i + 1)
			if err != nil {
				return err
			}
			chip.Scalar(&out[3*i], v, chip.SI)
			chip.Scalar(&out[3*i+1], c, chip.SI)
			chip.Scalar(&out[3*i+2], p, chip.SI)
		}
		return nil
	})
	return s
}

// NewIna3221Source constructs the periph driver NewINA3221Minimal and wraps it.
func NewIna3221Source(conn connection.RegisterConnection, rShunt float32) (*Ina3221Source, error) {
	d, err := drv.NewINA3221Minimal(conn, rShunt)
	if err != nil {
		return nil, err
	}
	return NewIna3221SourceFromDriver(d), nil
}

// Ade7953Source is the source for the ADE7953: RMS voltage, RMS current, active power,
// active energy. Energy is the total since construction of the source. The driver's
// ActiveEnergy clears the chip's accumulator, so nothing else should call it.
type Ade7953Source struct{ chip.Source }

type ade7953Driver interface {
	Voltage() (float64, error)
	Current() (float64, error)
	ActivePower() (float64, error)
	ActiveEnergy() (float64, error)
}

// NewAde7953SourceFromDriver wraps an existing periph driver.
func NewAde7953SourceFromDriver(d ade7953Driver) *Ade7953Source {
	s := &Ade7953Source{}
	var totalWh float64
	keys := []sensors.Key{chip.K(sensors.Voltage), chip.K(sensors.Current), chip.K(sensors.Power), chip.K(sensors.Energy)}
	s.Setup(keys, 0, func(_ int64, out []sensors.Reading) error {
		v, err := d.Voltage()
		if err != nil {
			return err
		}
		i, err := d.Current()
		if err != nil {
			return err
		}
		p, err := d.ActivePower()
		if err != nil {
			return err
		}
		// Last, so that no later failure can lose what this call cleared from the chip.
		wh, err := d.ActiveEnergy()
		if err != nil {
			return err
		}
		chip.Scalar(&out[0], v, chip.SI)
		chip.Scalar(&out[1], i, chip.SI)
		chip.Scalar(&out[2], p, chip.SI)
		if math.IsNaN(wh) {
			chip.Scalar(&out[3], wh, chip.Wh)
		} else {
			totalWh += wh
			chip.Scalar(&out[3], totalWh, chip.Wh)
		}
		return nil
	})
	return s
}

// NewAde7953Source constructs the periph driver NewADE7953Minimal and wraps it.
func NewAde7953Source(conn connection.Connection, voltageGain, currentGain float64) (*Ade7953Source, error) {
	d, err := drv.NewADE7953Minimal(conn, voltageGain, currentGain)
	if err != nil {
		return nil, err
	}
	return NewAde7953SourceFromDriver(d), nil
}
