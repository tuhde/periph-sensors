package temperature

import (
	drv "github.com/tuhde/Periph/go/periph/chips/temperature"
	"github.com/tuhde/Periph/go/periph/connection"
	sensors "github.com/tuhde/periph-sensors/go"
	"github.com/tuhde/periph-sensors/go/adapters/internal/chip"
)

// Lm75bSource is the source for the LM75B: temperature.
type Lm75bSource struct{ chip.Source }

type lm75bDriver interface {
	ReadTemperature() (float32, error)
}

// NewLm75bSourceFromDriver wraps an existing periph driver.
func NewLm75bSourceFromDriver(d lm75bDriver) *Lm75bSource {
	s := &Lm75bSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.ReadTemperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.C)
		}
		return nil
	})
	return s
}

// NewLm75bSource constructs the periph driver NewLM75BMinimal and wraps it.
func NewLm75bSource(conn connection.RegisterConnection) (*Lm75bSource, error) {
	d := drv.NewLM75BMinimal(conn)
	return NewLm75bSourceFromDriver(d), nil
}

// Mcp9808Source is the source for the MCP9808: temperature.
type Mcp9808Source struct{ chip.Source }

type mcp9808Driver interface {
	ReadTemperature() (float32, error)
}

// NewMcp9808SourceFromDriver wraps an existing periph driver.
func NewMcp9808SourceFromDriver(d mcp9808Driver) *Mcp9808Source {
	s := &Mcp9808Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.ReadTemperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.C)
		}
		return nil
	})
	return s
}

// NewMcp9808Source constructs the periph driver NewMCP9808Minimal and wraps it.
func NewMcp9808Source(conn connection.RegisterConnection) (*Mcp9808Source, error) {
	d, err := drv.NewMCP9808Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewMcp9808SourceFromDriver(d), nil
}

// Stds75Source is the source for the STDS75: temperature.
type Stds75Source struct{ chip.Source }

type stds75Driver interface {
	ReadTemperature() (float32, error)
}

// NewStds75SourceFromDriver wraps an existing periph driver.
func NewStds75SourceFromDriver(d stds75Driver) *Stds75Source {
	s := &Stds75Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.ReadTemperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.C)
		}
		return nil
	})
	return s
}

// NewStds75Source constructs the periph driver NewSTDS75Minimal and wraps it.
func NewStds75Source(conn connection.RegisterConnection) (*Stds75Source, error) {
	d := drv.NewSTDS75Minimal(conn)
	return NewStds75SourceFromDriver(d), nil
}

// Tmp102Source is the source for the TMP102: temperature.
type Tmp102Source struct{ chip.Source }

type tmp102Driver interface {
	ReadTemperature() (float32, error)
}

// NewTmp102SourceFromDriver wraps an existing periph driver.
func NewTmp102SourceFromDriver(d tmp102Driver) *Tmp102Source {
	s := &Tmp102Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.ReadTemperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.C)
		}
		return nil
	}, drv.ErrTMP102Timeout)
	return s
}

// NewTmp102Source constructs the periph driver NewTMP102Minimal and wraps it.
func NewTmp102Source(conn connection.RegisterConnection) (*Tmp102Source, error) {
	d := drv.NewTMP102Minimal(conn)
	return NewTmp102SourceFromDriver(d), nil
}

// Tmp117Source is the source for the TMP117: temperature.
type Tmp117Source struct{ chip.Source }

type tmp117Driver interface {
	ReadTemperature() (float32, error)
}

// NewTmp117SourceFromDriver wraps an existing periph driver.
func NewTmp117SourceFromDriver(d tmp117Driver) *Tmp117Source {
	s := &Tmp117Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.ReadTemperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.C)
		}
		return nil
	})
	return s
}

// NewTmp117Source constructs the periph driver NewTMP117Minimal and wraps it.
func NewTmp117Source(conn connection.RegisterConnection) (*Tmp117Source, error) {
	d, err := drv.NewTMP117Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewTmp117SourceFromDriver(d), nil
}

// Mlx90614Source is the source for the MLX90614: temperature on channel "object".
type Mlx90614Source struct{ chip.Source }

type mlx90614Driver interface {
	ReadObjectTemperature() (float32, error)
}

// NewMlx90614SourceFromDriver wraps an existing periph driver.
func NewMlx90614SourceFromDriver(d mlx90614Driver) *Mlx90614Source {
	s := &Mlx90614Source{}
	s.Setup([]sensors.Key{chip.KC(sensors.Temperature, "object")}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.ReadObjectTemperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.C)
		}
		return nil
	})
	return s
}

// NewMlx90614Source constructs the periph driver NewMLX90614Minimal and wraps it.
func NewMlx90614Source(conn connection.RegisterConnection, address uint8) (*Mlx90614Source, error) {
	d := drv.NewMLX90614Minimal(conn, address)
	return NewMlx90614SourceFromDriver(d), nil
}

// Mlx90632Source is the source for the MLX90632: temperature on channels "object" and "ambient".
type Mlx90632Source struct{ chip.Source }

type mlx90632Driver interface {
	Read() (float32, float32, error)
}

// NewMlx90632SourceFromDriver wraps an existing periph driver.
func NewMlx90632SourceFromDriver(d mlx90632Driver) *Mlx90632Source {
	s := &Mlx90632Source{}
	s.Setup([]sensors.Key{chip.KC(sensors.Temperature, "object"), chip.KC(sensors.Temperature, "ambient")}, 0, func(_ int64, out []sensors.Reading) error {
		{
			o, a, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], o, chip.C)
			chip.Scalar(&out[1], a, chip.C)
		}
		return nil
	}, drv.ErrMLX90632Timeout, drv.ErrMLX90632EEPROMBusy)
	return s
}

// NewMlx90632Source constructs the periph driver NewMLX90632Minimal and wraps it.
func NewMlx90632Source(conn connection.RegisterConnection) (*Mlx90632Source, error) {
	d, err := drv.NewMLX90632Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewMlx90632SourceFromDriver(d), nil
}

// Tmp007Source is the source for the TMP007: temperature on channels "object" and "die".
type Tmp007Source struct{ chip.Source }

type tmp007Driver interface {
	ObjectTemperature() (float32, error)
	DieTemperature() (float32, error)
}

// NewTmp007SourceFromDriver wraps an existing periph driver.
func NewTmp007SourceFromDriver(d tmp007Driver) *Tmp007Source {
	s := &Tmp007Source{}
	s.Setup([]sensors.Key{chip.KC(sensors.Temperature, "object"), chip.KC(sensors.Temperature, "die")}, 0, func(_ int64, out []sensors.Reading) error {
		{
			v, err := d.ObjectTemperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], v, chip.C)
		}
		{
			v, err := d.DieTemperature()
			if err != nil {
				return err
			}
			chip.Scalar(&out[1], v, chip.C)
		}
		return nil
	})
	return s
}

// NewTmp007Source constructs the periph driver NewTMP007Minimal and wraps it.
func NewTmp007Source(conn connection.RegisterConnection) (*Tmp007Source, error) {
	d, err := drv.NewTMP007Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewTmp007SourceFromDriver(d), nil
}
