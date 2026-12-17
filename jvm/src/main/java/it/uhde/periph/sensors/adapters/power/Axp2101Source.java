package it.uhde.periph.sensors.adapters.power;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.power.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code AXP2101Minimal}. */
public final class Axp2101Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Axp2101Source(AXP2101Minimal driver) {
        super(() -> new double[]{driver.batteryVoltage(), driver.batteryPercent()},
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
    public static Axp2101Source create(RegisterConnection connection) throws IOException {
        return new Axp2101Source(new AXP2101Minimal(connection));
    }
}
