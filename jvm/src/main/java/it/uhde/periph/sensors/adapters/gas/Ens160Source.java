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
 * Source for periph's {@code Ens160Minimal}. Validity 1 and 2 (warm-up, initial start-up) mark
 * values SUSPECT; 3 gives NOT_READY. periph's {@code readAirQuality()} throws while the validity
 * is not 0, so during those phases there is normally no value to mark and the readings are
 * NOT_READY.
 */
public final class Ens160Source extends ChipSource {
    private final Ens160Minimal driver;

    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Ens160Source(Ens160Minimal driver) {
        super(() -> {
            double[] aqiTvocEco2 = driver.readAirQuality();
            return new double[]{aqiTvocEco2[2], aqiTvocEco2[1]};
        }, out(Quantity.CO2, "equivalent", Conversion.PPM), out(Quantity.TVOC, "", Conversion.PPB));
        this.driver = Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed
     */
    public static Ens160Source create(RegisterConnection connection) throws IOException {
        return new Ens160Source(new Ens160Minimal(connection));
    }

    @Override
    public double minInterval() {
        return 1;
    }

    private List<Reading> notReady(long tMs) {
        return quantities().stream().map(c -> Reading.failed(c, tMs, ErrorCode.NOT_READY)).toList();
    }

    @Override
    protected List<Reading> measure(long tMs) throws Exception {
        if (driver.status() == 3) return notReady(tMs);
        List<Reading> readings;
        try {
            readings = super.measure(tMs);
        } catch (IOException e) {
            if (driver.status() != 0) return notReady(tMs);
            throw e;
        }
        int status = driver.status();
        if (status == 3) return notReady(tMs);
        return status != 0 ? suspect(readings) : readings;
    }
}
