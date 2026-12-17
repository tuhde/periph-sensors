package it.uhde.periph.sensors.adapters.gyroscope;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.gyroscope.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code L3g4200dMinimal}. */
public final class L3g4200dSource extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public L3g4200dSource(L3g4200dMinimal driver) {
        super(() -> widen(driver.angularRate()),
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
    public static L3g4200dSource create(RegisterConnection connection) throws IOException {
        return new L3g4200dSource(new L3g4200dMinimal(connection));
    }
}
