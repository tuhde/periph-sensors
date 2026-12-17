package humidity

import (
	drv "github.com/tuhde/Periph/go/periph/chips/humidity"
	"github.com/tuhde/Periph/go/periph/connection"
	sensors "github.com/tuhde/periph-sensors/go"
	"github.com/tuhde/periph-sensors/go/adapters/internal/chip"
)

// Dht11Source is the source for the DHT11: temperature, relative humidity.
type Dht11Source struct{ chip.Source }

type dht11Driver interface {
	Read() (float32, float32, error)
}

// NewDht11SourceFromDriver wraps an existing periph driver.
func NewDht11SourceFromDriver(d dht11Driver) *Dht11Source {
	s := &Dht11Source{}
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

// NewDht11Source constructs the periph driver NewDHT11Minimal and wraps it.
func NewDht11Source(conn connection.DHTxxConn) (*Dht11Source, error) {
	d, err := drv.NewDHT11Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewDht11SourceFromDriver(d), nil
}

// Hdc1008Source is the source for the HDC1008: temperature, relative humidity.
type Hdc1008Source struct{ chip.Source }

type hdc1008Driver interface {
	Read() (float32, float32, error)
}

// NewHdc1008SourceFromDriver wraps an existing periph driver.
func NewHdc1008SourceFromDriver(d hdc1008Driver) *Hdc1008Source {
	s := &Hdc1008Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			t, h, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], t, chip.C)
			chip.Scalar(&out[1], h, chip.Pct)
		}
		return nil
	}, drv.ErrHDC1008Timeout)
	return s
}

// NewHdc1008Source constructs the periph driver NewHDC1008Minimal and wraps it.
func NewHdc1008Source(conn connection.Connection) (*Hdc1008Source, error) {
	d := drv.NewHDC1008Minimal(conn)
	return NewHdc1008SourceFromDriver(d), nil
}

// Hdc1080Source is the source for the HDC1080: temperature, relative humidity.
type Hdc1080Source struct{ chip.Source }

type hdc1080Driver interface {
	Read() (float32, float32, error)
}

// NewHdc1080SourceFromDriver wraps an existing periph driver.
func NewHdc1080SourceFromDriver(d hdc1080Driver) *Hdc1080Source {
	s := &Hdc1080Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			t, h, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], t, chip.C)
			chip.Scalar(&out[1], h, chip.Pct)
		}
		return nil
	}, drv.ErrHDC1080Timeout)
	return s
}

// NewHdc1080Source constructs the periph driver NewHDC1080Minimal and wraps it.
func NewHdc1080Source(conn connection.Connection) (*Hdc1080Source, error) {
	d := drv.NewHDC1080Minimal(conn)
	return NewHdc1080SourceFromDriver(d), nil
}

// Hs30xxSource is the source for the HS30XX: temperature, relative humidity.
type Hs30xxSource struct{ chip.Source }

type hs30xxDriver interface {
	Read() (float32, float32, error)
}

// NewHs30xxSourceFromDriver wraps an existing periph driver.
func NewHs30xxSourceFromDriver(d hs30xxDriver) *Hs30xxSource {
	s := &Hs30xxSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 0, func(_ int64, out []sensors.Reading) error {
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

// NewHs30xxSource constructs the periph driver NewHS30xxMinimal and wraps it.
func NewHs30xxSource(conn connection.Connection) (*Hs30xxSource, error) {
	d := drv.NewHS30xxMinimal(conn)
	return NewHs30xxSourceFromDriver(d), nil
}

// Hs40xxSource is the source for the HS40XX: temperature, relative humidity.
type Hs40xxSource struct{ chip.Source }

type hs40xxDriver interface {
	Read() (float32, float32, error)
}

// NewHs40xxSourceFromDriver wraps an existing periph driver.
func NewHs40xxSourceFromDriver(d hs40xxDriver) *Hs40xxSource {
	s := &Hs40xxSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 0, func(_ int64, out []sensors.Reading) error {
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

// NewHs40xxSource constructs the periph driver NewHS40xxMinimal and wraps it.
func NewHs40xxSource(conn connection.Connection) (*Hs40xxSource, error) {
	d := drv.NewHS40xxMinimal(conn)
	return NewHs40xxSourceFromDriver(d), nil
}

// Hts221Source is the source for the HTS221: temperature, relative humidity.
type Hts221Source struct{ chip.Source }

type hts221Driver interface {
	Read() (float32, float32, error)
}

// NewHts221SourceFromDriver wraps an existing periph driver.
func NewHts221SourceFromDriver(d hts221Driver) *Hts221Source {
	s := &Hts221Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			t, h, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], t, chip.C)
			chip.Scalar(&out[1], h, chip.Pct)
		}
		return nil
	}, drv.ErrHTS221Timeout)
	return s
}

// NewHts221Source constructs the periph driver NewHTS221Minimal and wraps it.
func NewHts221Source(conn connection.RegisterConnection) (*Hts221Source, error) {
	d := drv.NewHTS221Minimal(conn)
	return NewHts221SourceFromDriver(d), nil
}

// Htu21dfSource is the source for the HTU21DF: temperature, relative humidity.
type Htu21dfSource struct{ chip.Source }

type htu21dfDriver interface {
	Read() (float32, float32, error)
}

// NewHtu21dfSourceFromDriver wraps an existing periph driver.
func NewHtu21dfSourceFromDriver(d htu21dfDriver) *Htu21dfSource {
	s := &Htu21dfSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			t, h, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], t, chip.C)
			chip.Scalar(&out[1], h, chip.Pct)
		}
		return nil
	}, drv.ErrHTU21DFTimeout)
	return s
}

// NewHtu21dfSource constructs the periph driver NewHTU21DFMinimal and wraps it.
func NewHtu21dfSource(conn connection.Connection) (*Htu21dfSource, error) {
	d := drv.NewHTU21DFMinimal(conn)
	return NewHtu21dfSourceFromDriver(d), nil
}

// Htu31dSource is the source for the HTU31D: temperature, relative humidity.
type Htu31dSource struct{ chip.Source }

type htu31dDriver interface {
	Read() (float32, float32, error)
}

// NewHtu31dSourceFromDriver wraps an existing periph driver.
func NewHtu31dSourceFromDriver(d htu31dDriver) *Htu31dSource {
	s := &Htu31dSource{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 0, func(_ int64, out []sensors.Reading) error {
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

// NewHtu31dSource constructs the periph driver NewHTU31DMinimal and wraps it.
func NewHtu31dSource(conn connection.Connection) (*Htu31dSource, error) {
	d := drv.NewHTU31DMinimal(conn)
	return NewHtu31dSourceFromDriver(d), nil
}

// Sht31Source is the source for the SHT31: temperature, relative humidity.
type Sht31Source struct{ chip.Source }

type sht31Driver interface {
	Read() (float32, float32, error)
}

// NewSht31SourceFromDriver wraps an existing periph driver.
func NewSht31SourceFromDriver(d sht31Driver) *Sht31Source {
	s := &Sht31Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			t, h, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], t, chip.C)
			chip.Scalar(&out[1], h, chip.Pct)
		}
		return nil
	}, drv.ErrSHT31Timeout)
	return s
}

// NewSht31Source constructs the periph driver NewSHT31Minimal and wraps it.
func NewSht31Source(conn connection.Connection) (*Sht31Source, error) {
	d, err := drv.NewSHT31Minimal(conn)
	if err != nil {
		return nil, err
	}
	return NewSht31SourceFromDriver(d), nil
}

// Shtc3Source is the source for the SHTC3: temperature, relative humidity.
type Shtc3Source struct{ chip.Source }

type shtc3Driver interface {
	Read() (float32, float32, error)
}

// NewShtc3SourceFromDriver wraps an existing periph driver.
func NewShtc3SourceFromDriver(d shtc3Driver) *Shtc3Source {
	s := &Shtc3Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 0, func(_ int64, out []sensors.Reading) error {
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

// NewShtc3Source constructs the periph driver NewSHTC3Minimal and wraps it.
func NewShtc3Source(conn connection.Connection) (*Shtc3Source, error) {
	d := drv.NewSHTC3Minimal(conn)
	return NewShtc3SourceFromDriver(d), nil
}

// Si7021Source is the source for the SI7021: temperature, relative humidity.
type Si7021Source struct{ chip.Source }

type si7021Driver interface {
	Read() (float32, float32, error)
}

// NewSi7021SourceFromDriver wraps an existing periph driver.
func NewSi7021SourceFromDriver(d si7021Driver) *Si7021Source {
	s := &Si7021Source{}
	s.Setup([]sensors.Key{chip.K(sensors.Temperature), chip.K(sensors.HumidityRel)}, 0, func(_ int64, out []sensors.Reading) error {
		{
			t, h, err := d.Read()
			if err != nil {
				return err
			}
			chip.Scalar(&out[0], t, chip.C)
			chip.Scalar(&out[1], h, chip.Pct)
		}
		return nil
	}, drv.ErrSi7021Timeout)
	return s
}

// NewSi7021Source constructs the periph driver NewSi7021Minimal and wraps it.
func NewSi7021Source(conn connection.Connection) (*Si7021Source, error) {
	d := drv.NewSi7021Minimal(conn)
	return NewSi7021SourceFromDriver(d), nil
}
