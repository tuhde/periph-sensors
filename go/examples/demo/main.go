// Three redundant temperature sensors, one of which fails. Needs no hardware.
//
// The stand-in drivers answer like the BME280, SHT31 and AHT20 drivers. With chips
// attached, construct each source on its periph connection instead.
package main

import (
	"errors"
	"fmt"
	"log"

	sensors "github.com/tuhde/periph-sensors/go"
	"github.com/tuhde/periph-sensors/go/adapters/environmental"
	"github.com/tuhde/periph-sensors/go/adapters/humidity"
	"github.com/tuhde/periph-sensors/go/full"
)

// bme280 has one method per value, like periph's BME280 driver.
type bme280 struct{ celsius float32 }

func (d bme280) Temperature() (float32, error) { return d.celsius, nil }
func (d bme280) Humidity() (float32, error)    { return 45, nil }
func (d bme280) Pressure() (float32, error)    { return 1013.25, nil }

// readDriver returns both values from Read, like periph's SHT31 and AHT20 drivers. It
// stops answering after `left` measurements; a negative count means never.
type readDriver struct {
	celsius float32
	left    int
}

func (d *readDriver) Read() (float32, float32, error) {
	if d.left == 0 {
		return 0, 0, errors.New("no acknowledge")
	}
	d.left--
	return d.celsius, 45, nil
}

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func main() {
	// --- Three sources, one quantity ---------------------------------------------------
	// Different chips with different driver APIs and units all deliver Temperature in
	// kelvin, so they can be fused directly. The third one stops answering after four
	// measurements. The clock advances one second per cycle, so that the AHT20's 1 s
	// minimum interval passes without the demo having to wait for it.
	var now int64
	clock := func() int64 { return now }
	sleep := func(ms int64) { now += ms }

	bme := environmental.NewBme280SourceFromDriver(bme280{21.3})        // Wrap a BME280 driver, (driver) → *Bme280Source
	sht := humidity.NewSht31SourceFromDriver(&readDriver{21.6, -1})     // Wrap an SHT31 driver, (driver) → *Sht31Source
	aht := environmental.NewAht20SourceFromDriver(&readDriver{21.4, 4}) // Wrap an AHT20 driver, (driver) → *Aht20Source
	bme.SetClock(clock)                                                 // Set the time source, (clock ms)
	sht.SetClock(clock)                                                 // Set the time source, (clock ms)
	aht.SetClock(clock)                                                 // Set the time source, (clock ms)
	room := must(full.NewRedundantSensor([]sensors.ScalarSource{        // Fuse the channels, (sources, options) → *RedundantSensor, error
		must(bme.Channel(sensors.Temperature, "")), // Select a temperature, (quantity, channel) → ScalarSource, error
		must(sht.Channel(sensors.Temperature, "")),
		must(aht.Channel(sensors.Temperature, "")),
	}, full.RedundantOptions{MaxDeviation: full.Some(full.Float(1)), FailAfter: 3, Clock: clock}))

	// --- Watch the failure -------------------------------------------------------------
	// The fused value stays available throughout. The third source turns SUSPECT on its
	// first failed read and EXCLUDED on the third in a row; Health says which one needs
	// attention.
	poller := must(sensors.NewPoller(room, 1, clock, sleep)) // Poll each second, (source, period s, clock ms, sleep ms) → *Poller, error
	for cycle := 1; cycle <= 8; cycle++ {
		r := poller.Next() // Fuse one measurement, () → Reading
		states := make([]full.State, room.Len())
		for i := range states {
			states[i] = room.Health(i).State // Get a source's health, (index) → Health
		}
		if r.Quality == sensors.Error {
			fmt.Println(cycle, r.Err, states)
		} else {
			fmt.Printf("%d %.2f °C %v\n", cycle, sensors.Celsius(r.Value), states) // Convert for display, (k K) → Float °C
		}
	}
}
