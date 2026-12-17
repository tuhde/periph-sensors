package it.uhde.periph.sensors.full;

/** Implemented by sensors that deliver an image, so that {@link Channels#image} knows its size. */
public interface Imaging {
    /** @return number of columns */
    int width();

    /** @return number of rows */
    int height();
}
