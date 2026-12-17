package it.uhde.periph.sensors.adapters.power;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.power.*;
import it.uhde.periph.connection.*;
import it.uhde.periph.sensors.*;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;
import java.util.ArrayList;
import java.util.List;
import java.util.Objects;

/**
 * Source for periph's {@code Ade7953Minimal}. ENERGY is the total since construction of the
 * source. The driver's {@code activeEnergy()} clears the chip's accumulator, so nothing else
 * should call it.
 */
public final class Ade7953Source extends ChipSource {
    private double totalWh;

    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Ade7953Source(Ade7953Minimal driver) {
        super(() -> new double[0]);
        Objects.requireNonNull(driver, "driver");
        setOutputs(() -> {
            double v = driver.voltage();
            double i = driver.current();
            double p = driver.activePower();
            // Last, so that no later failure can lose what this call cleared from the chip.
            double wh = driver.activeEnergy();
            if (Double.isNaN(wh)) return new double[]{v, i, p, wh};
            totalWh += wh;
            return new double[]{v, i, p, totalWh};
        }, List.of(
                out(Quantity.VOLTAGE, "", Conversion.SI),
                out(Quantity.CURRENT, "", Conversion.SI),
                out(Quantity.POWER, "", Conversion.SI),
                out(Quantity.ENERGY, "", Conversion.WH)));
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection  a periph connection; stays owned by the caller
     * @param voltageGain passed to the driver
     * @param currentGain passed to the driver
     * @return the source
     * @throws IOException if the driver cannot be constructed
     */
    public static Ade7953Source create(Connection connection, double voltageGain, double currentGain)
            throws IOException {
        return new Ade7953Source(new Ade7953Minimal(connection, voltageGain, currentGain));
    }
}
