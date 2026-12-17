package it.uhde.periph.sensors.adapters.tof;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.tof.*;
import it.uhde.periph.connection.Connection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code VL53L0XMinimal}. */
public final class Vl53l0xSource extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Vl53l0xSource(VL53L0XMinimal driver) {
        super(() -> ranged(driver.distance(), driver.rangeValid()),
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
    public static Vl53l0xSource create(Connection connection) throws IOException {
        return new Vl53l0xSource(new VL53L0XMinimal(connection));
    }

    private static double[] ranged(int distanceMm, boolean valid) {
        return new double[]{valid ? distanceMm : Double.NaN};
    }
}
