package it.uhde.periph.sensors.adapters.light;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.light.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Veml6075Full}. */
public final class Veml6075Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Veml6075Source(Veml6075Full driver) {
        super(() -> new double[]{driver.readUvaIrradiance(), driver.readUvbIrradiance()},
                out(Quantity.IRRADIANCE, "uva", Conversion.SI),
                out(Quantity.IRRADIANCE, "uvb", Conversion.SI));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Veml6075Source create(RegisterConnection connection) throws IOException {
        return new Veml6075Source(new Veml6075Full(connection));
    }
}
