package temperature

import (
	"fmt"

	drv "github.com/tuhde/Periph/go/periph/chips/temperature"
	"github.com/tuhde/Periph/go/periph/connection"
	sensors "github.com/tuhde/periph-sensors/go"
	"github.com/tuhde/periph-sensors/go/adapters/internal/chip"
)

// Mlx90640Source is the source for the MLX90640: a 32×24 thermal image on channel
// "object" and a scalar temperature on channel "ambient". Failed pixels are NaN and do
// not make the reading an error.
type Mlx90640Source struct {
	chip.Source
	pixels [768]sensors.Float
}

type mlx90640Driver interface {
	ReadFrame() ([]float32, error)
	ReadAmbient() (float32, error)
}

// NewMlx90640SourceFromDriver wraps an existing periph driver.
func NewMlx90640SourceFromDriver(d mlx90640Driver) *Mlx90640Source {
	s := &Mlx90640Source{}
	keys := []sensors.Key{chip.KC(sensors.Temperature, "object"), chip.KC(sensors.Temperature, "ambient")}
	s.Setup(keys, 0, func(_ int64, out []sensors.Reading) error {
		frame, err := d.ReadFrame()
		if err != nil {
			return err
		}
		if len(frame) != len(s.pixels) {
			return fmt.Errorf("periph-sensors: MLX90640 frame has %d pixels", len(frame))
		}
		ambient, err := d.ReadAmbient()
		if err != nil {
			return err
		}
		for i, c := range frame {
			s.pixels[i] = sensors.Float(float64(c) + 273.15)
		}
		out[0].Image = s.pixels[:]
		chip.Scalar(&out[1], ambient, chip.C)
		return nil
	}, drv.ErrMLX90640Timeout)
	return s
}

// NewMlx90640Source constructs the periph driver NewMLX90640Minimal and wraps it.
func NewMlx90640Source(conn connection.RegisterConnection) (*Mlx90640Source, error) {
	d, err := drv.NewMLX90640Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewMlx90640SourceFromDriver(d), nil
}

// Channel returns a source for the scalar channel "ambient". The image is available
// through Image.
func (s *Mlx90640Source) Channel(q sensors.Quantity, channel string) (sensors.ScalarSource, error) {
	if q == sensors.Temperature && channel == "object" {
		return nil, fmt.Errorf("periph-sensors: %s %q is an image, use Image", q, channel)
	}
	return s.Source.Channel(q, channel)
}

// Image returns the source of the thermal image. It shares the measurement with the
// ambient channel.
func (s *Mlx90640Source) Image() sensors.ImageSource {
	// The pair exists, so this cannot fail.
	ch, _ := s.Source.Channel(sensors.Temperature, "object")
	return mlx90640Image{ch}
}

type mlx90640Image struct{ sensors.ScalarSource }

func (i mlx90640Image) ReadImage() sensors.Reading { return i.Read() }
func (mlx90640Image) Width() int                   { return 32 }
func (mlx90640Image) Height() int                  { return 24 }
