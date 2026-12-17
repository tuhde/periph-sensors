package it.uhde.periph.sensors;

import java.util.Objects;

/**
 * One (quantity, channel) pair a source delivers.
 *
 * @param quantity the physical quantity
 * @param name     tells apart several values of one quantity; {@code ""} for the primary one
 */
public record Channel(Quantity quantity, String name) {
    public Channel {
        Objects.requireNonNull(quantity, "quantity");
        Objects.requireNonNull(name, "name");
    }

    /**
     * @param quantity the physical quantity
     * @return the primary channel of that quantity
     */
    public static Channel of(Quantity quantity) {
        return new Channel(quantity, "");
    }
}
