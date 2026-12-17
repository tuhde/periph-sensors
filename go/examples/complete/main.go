// Tour of an adapter source: channels, readings, filters, errors. Needs no hardware.
//
// standInDriver answers like periph's INA219 driver. With a chip attached, construct the
// source on a periph connection instead: power.NewIna219Source(conn, 0.1, 2).
package main

import (
	"errors"
	"fmt"
	"log"

	sensors "github.com/tuhde/periph-sensors/go"
	"github.com/tuhde/periph-sensors/go/adapters/power"
)

type standInDriver struct{ unplugged bool }

func (d *standInDriver) Voltage() (float32, error) {
	if d.unplugged {
		return 0, errors.New("no acknowledge")
	}
	return 12.04, nil
}
func (d *standInDriver) ShuntVoltage() (float32, error) { return 0.0512, nil }
func (d *standInDriver) Current() (float32, error)      { return 0.512, nil }
func (d *standInDriver) Power() (float32, error)        { return 6.16, nil }

func main() {
	driver := &standInDriver{}
	src := power.NewIna219SourceFromDriver(driver) // Wrap a driver, (Minimal or Full driver) → *Ina219Source
	// NewIna219Source(conn, rShunt, maxCurrent) constructs INA219Minimal itself.

	keys := src.Quantities() // List what a read delivers, () → []Key
	// The order is fixed and is also the order of the readings.
	fmt.Println(keys)

	interval := src.MinInterval() // Get the shortest measurement interval, () → float64 s
	// 0 means unrestricted: every read measures.
	fmt.Println("min interval", interval)

	ready := src.IsReady() // Check whether a read would wait, () → bool
	// The periph adapters measure inside the read, so this is always true.
	fmt.Println("ready", ready)

	src.Trigger() // Start a measurement, ()
	// A no-op for these sources; present so that all sources share one interface.

	for _, r := range src.ReadAll() { // Measure all channels, () → []Reading
		// All readings of one measurement share TMs and are in SI units.
		fmt.Printf("%v %q %.4f %d\n", r.Quantity, r.Channel, r.Value, r.TMs)
	}

	shunt, err := src.Channel(sensors.Voltage, "shunt") // Select one value, (quantity, channel) → ScalarSource, error
	// It fails if the source does not provide the pair.
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("shunt voltage %.4f V\n", shunt.Read().Value)

	current, err := src.Channel(sensors.Current, "") // Select the primary current, (quantity, channel) → ScalarSource, error
	if err != nil {
		log.Fatal(err)
	}
	ema, err := sensors.NewEma(0.2) // Create an EMA, (alpha) → *Ema, error
	// A filtered channel is itself a ScalarSource.
	if err != nil {
		log.Fatal(err)
	}
	poller, err := sensors.NewPoller(ema.Filter(current), 0.1, nil, nil) // Poll periodically, (source, period s, clock ms, sleep ms) → *Poller, error
	// Slot 0 is acquired at once, later slots every period without drift.
	if err != nil {
		log.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		r := poller.Next() // Wait for the next slot and read, () → Reading
		// Blocks until the slot is due.
		fmt.Printf("current %.3f A\n", r.Value)
	}

	driver.unplugged = true
	voltage, err := src.Channel(sensors.Voltage, "") // Select the bus voltage, (quantity, channel) → ScalarSource, error
	if err != nil {
		log.Fatal(err)
	}
	r := voltage.Read() // Read while the chip does not answer, () → Reading
	// A driver error is not returned: the reading has quality Error and an error code.
	fmt.Println("failed:", r.Quality == sensors.Error, r.Err)

	src.Close() // Release the source, ()
	// The periph connection stays open; it belongs to the caller.
}
