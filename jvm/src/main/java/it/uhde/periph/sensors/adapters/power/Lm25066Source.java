package it.uhde.periph.sensors.adapters.power;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.power.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code LM25066Minimal}. */
public final class Lm25066Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Lm25066Source(LM25066Minimal driver) {
        super(() -> new double[]{driver.voltageIn(), driver.voltageOut(), driver.current(), driver.power(), driver.temperature()},
                out(Quantity.VOLTAGE, "", Conversion.SI),
                out(Quantity.VOLTAGE, "out", Conversion.SI),
                out(Quantity.CURRENT, "", Conversion.SI),
                out(Quantity.POWER, "", Conversion.SI),
                out(Quantity.TEMPERATURE, "internal", Conversion.C));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Lm25066Source create(RegisterConnection connection) throws IOException {
        return new Lm25066Source(new LM25066Minimal(connection));
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @param rSenseMohm passed to the driver
     * @param currentLimitHigh passed to the driver
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Lm25066Source create(RegisterConnection connection, double rSenseMohm, boolean currentLimitHigh) throws IOException {
        return new Lm25066Source(new LM25066Minimal(connection, rSenseMohm, currentLimitHigh));
    }
}
