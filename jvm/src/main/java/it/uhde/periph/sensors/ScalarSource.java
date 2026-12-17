package it.uhde.periph.sensors;

import java.util.List;

/** A source of a single value: {@link #read()} returns one reading. */
public interface ScalarSource extends Source {
    /**
     * Measures once. A measurement failure gives a {@link Quality#ERROR} reading.
     *
     * @return the reading
     */
    Reading read();

    @Override
    default List<Reading> readAll() {
        return List.of(read());
    }
}
