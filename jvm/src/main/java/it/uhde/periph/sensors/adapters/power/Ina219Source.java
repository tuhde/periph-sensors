package it.uhde.periph.sensors.adapters.power;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.power.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Ina219Minimal}. */
public final class Ina219Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Ina219Source(Ina219Minimal driver) {
        super(() -> new double[]{driver.voltage(), driver.shuntVoltage(), driver.current(), driver.power()},
                out(Quantity.VOLTAGE, "", Conversion.SI),
                out(Quantity.VOLTAGE, "shunt", Conversion.SI),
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
    public static Ina219Source create(RegisterConnection connection) throws IOException {
        return new Ina219Source(new Ina219Minimal(connection));
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @param rShunt passed to the driver
     * @param maxCurrent passed to the driver
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Ina219Source create(RegisterConnection connection, double rShunt, double maxCurrent) throws IOException {
        return new Ina219Source(new Ina219Minimal(connection, rShunt, maxCurrent));
    }
}
