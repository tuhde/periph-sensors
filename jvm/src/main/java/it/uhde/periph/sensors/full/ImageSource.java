package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.ScalarSource;

/**
 * A source whose {@link #read()} returns one reading with a row-major array: use
 * {@link it.uhde.periph.sensors.Reading#values()} for the pixels.
 */
public interface ImageSource extends ScalarSource {
    /** @return number of columns */
    int width();

    /** @return number of rows */
    int height();
}
