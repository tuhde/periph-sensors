package it.uhde.periph.sensors.adapters.power;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.power.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code LC709203FMinimal}. */
public final class Lc709203fSource extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Lc709203fSource(LC709203FMinimal driver) {
        super(() -> new double[]{driver.voltage(), driver.percent(), driver.temperature()},
                out(Quantity.VOLTAGE, "", Conversion.SI),
                out(Quantity.CHARGE_STATE, "", Conversion.PCT),
                out(Quantity.TEMPERATURE, "cell", Conversion.C));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Lc709203fSource create(RegisterConnection connection) throws IOException {
        return new Lc709203fSource(new LC709203FMinimal(connection));
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @param capacityMah passed to the driver
     * @param profile passed to the driver
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Lc709203fSource create(RegisterConnection connection, int capacityMah, int profile) throws IOException {
        return new Lc709203fSource(new LC709203FMinimal(connection, capacityMah, profile));
    }
}
