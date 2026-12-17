package it.uhde.periph.sensors.adapters.gas;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.gas.*;
import it.uhde.periph.connection.*;
import it.uhde.periph.sensors.*;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;
import java.util.ArrayList;
import java.util.List;
import java.util.Objects;

/**
 * Source for periph's {@code Sgp30Minimal}. Readings are SUSPECT for the first 15 s after
 * construction of the source. The chip's baseline algorithm requires a read every 1 s.
 */
public final class Sgp30Source extends ChipSource {
    private long start;
    private boolean warm;

    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Sgp30Source(Sgp30Minimal driver) {
        super(() -> {
            Sgp30Minimal.Measurement m = driver.read();
            return new double[]{m.co2eqPpm(), m.tvocPpb()};
        }, out(Quantity.CO2, "equivalent", Conversion.PPM), out(Quantity.TVOC, "", Conversion.PPB));
        Objects.requireNonNull(driver, "driver");
        start = now();
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be initialised
     */
    public static Sgp30Source create(Connection connection) throws IOException {
        Sgp30Minimal driver = new Sgp30Minimal(connection);
        driver.init();
        return new Sgp30Source(driver);
    }

    @Override
    public double minInterval() {
        return 1;
    }

    @Override
    protected void clockChanged() {
        start = now();
        warm = false;
    }

    @Override
    protected List<Reading> measure(long tMs) throws Exception {
        List<Reading> readings = super.measure(tMs);
        warm = warm || Ticks.ticksDiff(tMs, start) >= 15_000;
        return warm ? readings : suspect(readings);
    }
}
