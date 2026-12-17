package it.uhde.periph.sensors.adapters.magnetometer;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.magnetometer.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code IST8310Minimal}. */
public final class Ist8310Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Ist8310Source(IST8310Minimal driver) {
        super(() -> driver.readField(),
                out(Quantity.MAGNETIC_FLUX, "", Conversion.UT));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Ist8310Source create(RegisterConnection connection) throws IOException {
        IST8310Minimal driver = new IST8310Minimal(connection);
        driver.init();
        return new Ist8310Source(driver);
    }
}
