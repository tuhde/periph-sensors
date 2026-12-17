package it.uhde.periph.sensors;

import java.util.List;

/** What {@link Sensor} and {@link ScalarSource} have in common. */
public interface Source extends AutoCloseable {
    /** @return the (quantity, channel) pairs this source delivers, in order */
    List<Channel> quantities();

    /**
     * Measures, and returns the readings in the order of {@link #quantities()}. Measurement
     * failures give {@link Quality#ERROR} readings, not exceptions.
     *
     * @return one reading per entry of {@link #quantities()}
     */
    List<Reading> readAll();

    /** Start a measurement. No-op by default. */
    default void trigger() {}

    /** @return true if a read would not wait */
    default boolean isReady() {
        return true;
    }

    /** @return shortest time between two measurements in seconds; 0 if unrestricted */
    default double minInterval() {
        return 0;
    }

    /** Release the source. Does not close the connection. */
    @Override
    default void close() {}
}
