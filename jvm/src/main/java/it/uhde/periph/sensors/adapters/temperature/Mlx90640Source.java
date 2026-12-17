package it.uhde.periph.sensors.adapters.temperature;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.temperature.*;
import it.uhde.periph.connection.*;
import it.uhde.periph.sensors.*;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;
import java.util.ArrayList;
import java.util.List;
import java.util.Objects;

/**
 * Source for periph's {@code Mlx90640Minimal}: a 32×24 thermal image on channel
 * {@code "object"} and a scalar on channel {@code "ambient"}. The image comes from
 * {@code Channels.image(source, Quantity.TEMPERATURE, "object")}; its values are row-major, in
 * K. Failed pixels are NaN and do not make the reading an error.
 */
public final class Mlx90640Source extends ChipSource implements it.uhde.periph.sensors.full.Imaging {
    private static final Channel IMAGE = new Channel(Quantity.TEMPERATURE, "object");
    private static final Channel AMBIENT = new Channel(Quantity.TEMPERATURE, "ambient");

    private final Mlx90640Minimal driver;

    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Mlx90640Source(Mlx90640Minimal driver) {
        super(() -> new double[0]);
        this.driver = Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection with a 2-byte register width; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be initialised
     */
    public static Mlx90640Source create(RegisterConnection connection) throws IOException {
        Mlx90640Minimal driver = new Mlx90640Minimal(connection);
        driver.init();
        return new Mlx90640Source(driver);
    }

    @Override
    public int width() {
        return 32;
    }

    @Override
    public int height() {
        return 24;
    }

    @Override
    public List<Channel> quantities() {
        return List.of(IMAGE, AMBIENT);
    }

    @Override
    protected boolean isImage(int index) {
        return index == 0;
    }

    @Override
    protected List<Reading> measure(long tMs) throws Exception {
        double[] frame = driver.readFrame();
        double[] kelvin = new double[frame.length];
        for (int i = 0; i < frame.length; i++) kelvin[i] = Units.kelvin(frame[i]);
        double ambient = driver.readAmbient();
        return List.of(Reading.of(IMAGE, tMs, kelvin), Double.isNaN(ambient)
                ? Reading.failed(AMBIENT, tMs, ErrorCode.RANGE) : Reading.of(AMBIENT, tMs, Units.kelvin(ambient)));
    }
}
