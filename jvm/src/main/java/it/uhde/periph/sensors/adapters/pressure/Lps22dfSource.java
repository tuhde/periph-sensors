package it.uhde.periph.sensors.adapters.pressure;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.pressure.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Lps22dfMinimal}. */
public final class Lps22dfSource extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Lps22dfSource(Lps22dfMinimal driver) {
        super(() -> new double[]{driver.pressure(), driver.temperature()},
                out(Quantity.PRESSURE, "", Conversion.SI),
                out(Quantity.TEMPERATURE, "", Conversion.C));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Lps22dfSource create(RegisterConnection connection) throws IOException {
        return new Lps22dfSource(new Lps22dfMinimal(connection));
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @param addr passed to the driver
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Lps22dfSource create(RegisterConnection connection, int addr) throws IOException {
        return new Lps22dfSource(new Lps22dfMinimal(connection, addr));
    }
}
