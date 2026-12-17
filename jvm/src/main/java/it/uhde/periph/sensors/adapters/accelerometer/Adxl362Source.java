package it.uhde.periph.sensors.adapters.accelerometer;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.accelerometer.*;
import it.uhde.periph.connection.Connection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Adxl362Minimal}. */
public final class Adxl362Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Adxl362Source(Adxl362Minimal driver) {
        super(() -> widen(driver.read()),
                out(Quantity.ACCELERATION, "", Conversion.G));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Adxl362Source create(Connection connection) throws IOException {
        return new Adxl362Source(new Adxl362Minimal(connection));
    }
}
