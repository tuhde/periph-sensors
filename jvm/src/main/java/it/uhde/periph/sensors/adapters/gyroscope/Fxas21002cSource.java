package it.uhde.periph.sensors.adapters.gyroscope;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.gyroscope.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code FXAS21002CMinimal}. */
public final class Fxas21002cSource extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Fxas21002cSource(FXAS21002CMinimal driver) {
        super(() -> driver.gyro(),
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
    public static Fxas21002cSource create(RegisterConnection connection) throws IOException {
        return new Fxas21002cSource(new FXAS21002CMinimal(connection));
    }
}
