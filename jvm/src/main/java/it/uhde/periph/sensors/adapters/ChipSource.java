package it.uhde.periph.sensors.adapters;

import it.uhde.periph.sensors.Channel;
import it.uhde.periph.sensors.ErrorCode;
import it.uhde.periph.sensors.Quality;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.Reading;
import it.uhde.periph.sensors.Sensor;
import java.util.ArrayList;
import java.util.List;
import java.util.Objects;

/**
 * Base class of the sources for periph drivers. A source is described by its outputs and a
 * reader that calls the driver and returns the raw values in the order of the outputs, three
 * per vector. This class converts them to SI and turns NaN into ERROR / RANGE.
 */
public abstract class ChipSource extends Sensor {
    /** Calls the driver. */
    @FunctionalInterface
    protected interface Reader {
        /**
         * @return the raw values, in the order of the outputs
         * @throws Exception if the driver fails
         */
        double[] read() throws Exception;
    }

    /**
     * One value a source delivers.
     *
     * @param channel    quantity and channel name
     * @param conversion from the driver's unit to SI
     */
    protected record Output(Channel channel, Conversion conversion) {}

    private Reader reader;
    private List<Output> outputs;
    private List<Channel> channels;

    /**
     * @param reader  calls the driver
     * @param outputs what the reader's values are
     */
    protected ChipSource(Reader reader, Output... outputs) {
        setOutputs(reader, List.of(outputs));
    }

    /**
     * Replaces reader and outputs, for sources that decide them in their constructor.
     *
     * @param reader  calls the driver
     * @param outputs what the reader's values are
     */
    protected final void setOutputs(Reader reader, List<Output> outputs) {
        this.reader = Objects.requireNonNull(reader, "reader");
        this.outputs = List.copyOf(outputs);
        this.channels = this.outputs.stream().map(Output::channel).toList();
    }

    @Override
    public List<Channel> quantities() {
        return channels;
    }

    @Override
    protected List<Reading> measure(long tMs) throws Exception {
        double[] raw = reader.read();
        List<Reading> readings = new ArrayList<>(outputs.size());
        int i = 0;
        for (Output o : outputs) {
            double[] values = new double[o.channel.quantity().isVector() ? 3 : 1];
            boolean valid = true;
            for (int k = 0; k < values.length; k++) {
                values[k] = o.conversion.apply(raw[i++]);
                valid &= !Double.isNaN(values[k]);
            }
            readings.add(valid ? Reading.of(o.channel, tMs, values) : Reading.failed(o.channel, tMs, ErrorCode.RANGE));
        }
        return readings;
    }

    /**
     * @param readings readings of one measurement
     * @return the same readings, with OK replaced by SUSPECT
     */
    protected static List<Reading> suspect(List<Reading> readings) {
        return readings.stream()
                .map(r -> r.quality() == Quality.OK ? r.withQuality(Quality.SUSPECT) : r).toList();
    }

    /**
     * @param quantity   the quantity
     * @param name       the channel name
     * @param conversion from the driver's unit to SI
     * @return an output description
     */
    protected static Output out(Quantity quantity, String name, Conversion conversion) {
        return new Output(new Channel(quantity, name), conversion);
    }

    /**
     * @param a first values
     * @param b further values
     * @return both, one after the other
     */
    protected static double[] concat(double[] a, double[] b) {
        double[] out = new double[a.length + b.length];
        System.arraycopy(a, 0, out, 0, a.length);
        System.arraycopy(b, 0, out, a.length, b.length);
        return out;
    }

    /**
     * @param values single-precision values
     * @return the same values in double precision
     */
    protected static double[] widen(float[] values) {
        double[] out = new double[values.length];
        for (int i = 0; i < out.length; i++) out[i] = values[i];
        return out;
    }

    /**
     * @param values values where null means "not measurable"
     * @return the same values with NaN for null
     */
    protected static double[] unbox(Double[] values) {
        double[] out = new double[values.length];
        for (int i = 0; i < out.length; i++) out[i] = values[i] == null ? Double.NaN : values[i];
        return out;
    }
}
