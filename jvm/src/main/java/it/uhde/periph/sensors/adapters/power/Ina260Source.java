package it.uhde.periph.sensors.adapters.power;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.power.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Ina260Minimal}. */
public final class Ina260Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Ina260Source(Ina260Minimal driver) {
        super(() -> new double[]{driver.voltage(), driver.current(), driver.power()},
                out(Quantity.VOLTAGE, "", Conversion.SI),
                out(Quantity.CURRENT, "", Conversion.SI),
                out(Quantity.POWER, "", Conversion.SI));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Ina260Source create(RegisterConnection connection) throws IOException {
        return new Ina260Source(new Ina260Minimal(connection));
    }
}
