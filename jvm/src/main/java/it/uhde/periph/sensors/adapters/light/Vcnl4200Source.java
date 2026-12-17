package it.uhde.periph.sensors.adapters.light;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.light.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Vcnl4200Minimal}. */
public final class Vcnl4200Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Vcnl4200Source(Vcnl4200Minimal driver) {
        super(() -> new double[]{driver.readLux()},
                out(Quantity.ILLUMINANCE, "", Conversion.SI));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Vcnl4200Source create(RegisterConnection connection) throws IOException {
        return new Vcnl4200Source(new Vcnl4200Minimal(connection));
    }
}
