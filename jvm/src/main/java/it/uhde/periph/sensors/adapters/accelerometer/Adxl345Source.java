package it.uhde.periph.sensors.adapters.accelerometer;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.accelerometer.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Adxl345Minimal}. */
public final class Adxl345Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Adxl345Source(Adxl345Minimal driver) {
        super(() -> driver.read(),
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
    public static Adxl345Source create(RegisterConnection connection) throws IOException {
        return new Adxl345Source(new Adxl345Minimal(connection));
    }
}
