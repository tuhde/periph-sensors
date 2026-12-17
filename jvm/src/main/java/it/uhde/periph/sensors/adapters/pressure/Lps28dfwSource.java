package it.uhde.periph.sensors.adapters.pressure;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.pressure.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Lps28dfwMinimal}. */
public final class Lps28dfwSource extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Lps28dfwSource(Lps28dfwMinimal driver) {
        super(() -> new double[]{driver.readPressure(), driver.readTemperature()},
                out(Quantity.PRESSURE, "", Conversion.HPA),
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
    public static Lps28dfwSource create(RegisterConnection connection) throws IOException {
        return new Lps28dfwSource(new Lps28dfwMinimal(connection));
    }
}
