package it.uhde.periph.sensors.adapters.light;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.light.*;
import it.uhde.periph.connection.Connection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Bh1750Minimal}. */
public final class Bh1750Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Bh1750Source(Bh1750Minimal driver) {
        super(() -> new double[]{driver.read()},
                out(Quantity.ILLUMINANCE, "", Conversion.SI));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Bh1750Source create(Connection connection) throws IOException {
        Bh1750Minimal driver = new Bh1750Minimal(connection);
        driver.init();
        return new Bh1750Source(driver);
    }
}
