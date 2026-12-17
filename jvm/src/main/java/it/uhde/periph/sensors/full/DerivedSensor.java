package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.Channel;
import it.uhde.periph.sensors.ErrorCode;
import it.uhde.periph.sensors.Quality;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.Reading;
import it.uhde.periph.sensors.ScalarSource;
import java.util.List;
import java.util.Objects;

/** A {@link ScalarSource} computed from the values of other sources. */
public final class DerivedSensor extends Combined {
    /** The computation. */
    @FunctionalInterface
    public interface Function {
        /**
         * @param values one value per input, in order
         * @return the derived value
         * @throws Exception if no value can be computed; gives ERROR / RANGE
         */
        double apply(double[] values) throws Exception;
    }

    private final Function fn;
    private final Channel channel;

    /**
     * @param fn       called with one value per input
     * @param inputs   at least one source
     * @param quantity quantity of the result
     */
    public DerivedSensor(Function fn, List<? extends ScalarSource> inputs, Quantity quantity) {
        this(fn, inputs, quantity, "");
    }

    /**
     * @param fn       called with one value per input
     * @param inputs   at least one source
     * @param quantity quantity of the result
     * @param name     channel of the result
     */
    public DerivedSensor(Function fn, List<? extends ScalarSource> inputs, Quantity quantity, String name) {
        super(inputs);
        this.fn = Objects.requireNonNull(fn, "fn");
        this.channel = new Channel(quantity, name);
    }

    @Override
    public List<Channel> quantities() {
        return List.of(channel);
    }

    @Override
    public synchronized Reading read() {
        Reading[] readings = readSources();
        long t = oldest(readings);
        double[] values = new double[readings.length];
        Quality quality = Quality.OK;
        for (int i = 0; i < readings.length; i++) {
            if (readings[i].quality() == Quality.ERROR) return Reading.failed(channel, t, readings[i].error());
            values[i] = readings[i].value();
            quality = Quality.worst(quality, readings[i].quality());
        }
        double value;
        try {
            value = fn.apply(values);
        } catch (Exception e) {
            if (e instanceof InterruptedException) Thread.currentThread().interrupt();
            value = Double.NaN;
        }
        if (Double.isNaN(value)) return Reading.failed(channel, t, ErrorCode.RANGE);
        return Reading.of(channel, t, value).withQuality(quality);
    }
}
