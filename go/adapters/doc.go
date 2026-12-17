// Package adapters groups the sources for the periph chip drivers, one subpackage per
// periph category (humidity, pressure, ...). Only these packages import periph.
//
// Every chip has a type <Chip>Source and two constructors: New<Chip>Source takes the
// arguments of the periph driver's constructor and builds the driver, and
// New<Chip>SourceFromDriver wraps an existing Minimal or Full driver. A source is a
// sensors.Sensor; Channel and Vector select one of its values.
package adapters
