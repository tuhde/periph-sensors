package it.uhde.periph.sensors.adapters.power;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.power.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Max17048Minimal}. */
public final class Max17048Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Max17048Source(Max17048Minimal driver) {
        super(() -> new double[]{driver.voltage(), driver.percent()},
                out(Quantity.VOLTAGE, "", Conversion.SI),
                out(Quantity.CHARGE_STATE, "", Conversion.PCT));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Max17048Source create(RegisterConnection connection) throws IOException {
        return new Max17048Source(new Max17048Minimal(connection));
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @param cells passed to the driver
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Max17048Source create(RegisterConnection connection, int cells) throws IOException {
        return new Max17048Source(new Max17048Minimal(connection, cells));
    }
}
