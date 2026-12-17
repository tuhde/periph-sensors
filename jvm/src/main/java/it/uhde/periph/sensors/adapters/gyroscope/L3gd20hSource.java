package it.uhde.periph.sensors.adapters.gyroscope;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.gyroscope.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code L3gd20hMinimal}. */
public final class L3gd20hSource extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public L3gd20hSource(L3gd20hMinimal driver) {
        super(() -> widen(driver.gyro()),
                out(Quantity.ANGULAR_RATE, "", Conversion.SI));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static L3gd20hSource create(RegisterConnection connection) throws IOException {
        return new L3gd20hSource(new L3gd20hMinimal(connection));
    }
}
