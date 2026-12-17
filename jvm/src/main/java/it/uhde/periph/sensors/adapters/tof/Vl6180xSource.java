package it.uhde.periph.sensors.adapters.tof;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.tof.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code VL6180XMinimal}. */
public final class Vl6180xSource extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Vl6180xSource(VL6180XMinimal driver) {
        super(() -> new double[]{driver.readRange()},
                out(Quantity.DISTANCE, "", Conversion.MM));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Vl6180xSource create(RegisterConnection connection) throws IOException {
        return new Vl6180xSource(new VL6180XMinimal(connection));
    }
}
