package it.uhde.periph.sensors.adapters.magnetometer;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.magnetometer.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code MAG3110Minimal}. */
public final class Mag3110Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Mag3110Source(MAG3110Minimal driver) {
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
    public static Mag3110Source create(RegisterConnection connection) throws IOException {
        MAG3110Minimal driver = new MAG3110Minimal(connection);
        driver.init();
        return new Mag3110Source(driver);
    }
}
