package it.uhde.periph.sensors.adapters.humidity;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.humidity.*;
import it.uhde.periph.connection.Connection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code HDC1008Minimal}. */
public final class Hdc1008Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Hdc1008Source(HDC1008Minimal driver) {
        super(() -> driver.read(),
                out(Quantity.TEMPERATURE, "", Conversion.C),
                out(Quantity.HUMIDITY_REL, "", Conversion.PCT));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Hdc1008Source create(Connection connection) throws IOException {
        HDC1008Minimal driver = new HDC1008Minimal(connection);
        driver.init();
        return new Hdc1008Source(driver);
    }
}
