package it.uhde.periph.sensors.adapters.power;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.power.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Ina3221Minimal}. */
public final class Ina3221Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Ina3221Source(Ina3221Minimal driver) {
        super(() -> ina3221(driver),
                out(Quantity.VOLTAGE, "ch1", Conversion.SI),
                out(Quantity.CURRENT, "ch1", Conversion.SI),
                out(Quantity.POWER, "ch1", Conversion.SI),
                out(Quantity.VOLTAGE, "ch2", Conversion.SI),
                out(Quantity.CURRENT, "ch2", Conversion.SI),
                out(Quantity.POWER, "ch2", Conversion.SI),
                out(Quantity.VOLTAGE, "ch3", Conversion.SI),
                out(Quantity.CURRENT, "ch3", Conversion.SI),
                out(Quantity.POWER, "ch3", Conversion.SI));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Ina3221Source create(RegisterConnection connection) throws IOException {
        return new Ina3221Source(new Ina3221Minimal(connection));
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @param rShunt passed to the driver
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Ina3221Source create(RegisterConnection connection, double rShunt) throws IOException {
        return new Ina3221Source(new Ina3221Minimal(connection, rShunt));
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @param rShunts passed to the driver
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Ina3221Source create(RegisterConnection connection, double[] rShunts) throws IOException {
        return new Ina3221Source(new Ina3221Minimal(connection, rShunts));
    }

    private static double[] ina3221(Ina3221Minimal driver) throws IOException {
        double[] out = new double[9];
        for (int ch = 1; ch <= 3; ch++) {
            out[3 * ch - 3] = driver.voltage(ch);
            out[3 * ch - 2] = driver.current(ch);
            out[3 * ch - 1] = driver.power(ch);
        }
        return out;
    }
}
