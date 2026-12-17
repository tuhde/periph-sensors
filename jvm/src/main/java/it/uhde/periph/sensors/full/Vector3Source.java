package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.ScalarSource;

/**
 * A source whose {@link #read()} returns one reading with a 3-vector: use
 * {@link it.uhde.periph.sensors.Reading#values()} for (x, y, z). It is not meant to be passed
 * to scalar filters.
 */
public interface Vector3Source extends ScalarSource {}
