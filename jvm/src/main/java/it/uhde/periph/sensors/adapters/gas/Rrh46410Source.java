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

/** Source for periph's {@code Rrh46410Minimal}. Readings are SUSPECT until the chip has warmed up. */
public final class Rrh46410Source extends ChipSource {
    private boolean warmedUp;

    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Rrh46410Source(Rrh46410Minimal driver) {
        super(() -> new double[0]);
        Objects.requireNonNull(driver, "driver");
        setOutputs(() -> {
            Rrh46410Minimal.Measurement m = driver.read();
            warmedUp = m.warmedUp();
            return new double[]{m.eco2Ppm(), m.tvocMgM3()};
        }, List.of(
                out(Quantity.CO2, "equivalent", Conversion.PPM),
                out(Quantity.TVOC_MASS, "", Conversion.MGM3)));
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be initialised
     */
    public static Rrh46410Source create(Connection connection) throws IOException {
        Rrh46410Minimal driver = new Rrh46410Minimal(connection);
        driver.init();
        return new Rrh46410Source(driver);
    }

    @Override
    public double minInterval() {
        return 3;
    }

    @Override
    protected List<Reading> measure(long tMs) throws Exception {
        List<Reading> readings = super.measure(tMs);
        return warmedUp ? readings : suspect(readings);
    }
}
