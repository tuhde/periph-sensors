package it.uhde.periph.sensors;

import java.util.Arrays;
import java.util.Objects;

/**
 * One measured value: a scalar, a 3-vector or an array, in the SI unit of its quantity.
 * Immutable; the {@code with...} methods return modified copies.
 */
public final class Reading {
    private final double[] values;
    private final Channel channel;
    private final long tMs;
    private final Quality quality;
    private final ErrorCode error;
    private final Double tWall;
    private final Double uncertainty;

    private Reading(double[] values, Channel channel, long tMs, Quality quality, ErrorCode error,
                    Double tWall, Double uncertainty) {
        this.values = values;
        this.channel = Objects.requireNonNull(channel, "channel");
        this.tMs = tMs;
        this.quality = Objects.requireNonNull(quality, "quality");
        this.error = error;
        this.tWall = tWall;
        this.uncertainty = uncertainty;
    }

    /**
     * @param channel what was measured
     * @param tMs     monotonic milliseconds at acquisition
     * @param values  one value for a scalar, three for a vector, or a row-major array; copied
     * @return a reading of quality {@link Quality#OK}
     */
    public static Reading of(Channel channel, long tMs, double... values) {
        if (values.length == 0) throw new IllegalArgumentException("a reading needs a value");
        return new Reading(values.clone(), channel, tMs, Quality.OK, null, null, null);
    }

    /**
     * @param channel what was to be measured
     * @param tMs     monotonic milliseconds at the attempt
     * @param error   why there is no value
     * @return a reading of quality {@link Quality#ERROR} whose value is NaN
     */
    public static Reading failed(Channel channel, long tMs, ErrorCode error) {
        double[] values = new double[channel.quantity().isVector() ? 3 : 1];
        Arrays.fill(values, Double.NaN);
        return new Reading(values, channel, tMs, Quality.ERROR,
                Objects.requireNonNull(error, "error"), null, null);
    }

    /** @return the scalar value; the first element of a vector or array */
    public double value() {
        return values[0];
    }

    /** @return a copy of all values: length 1 for a scalar, 3 for a vector */
    public double[] values() {
        return values.clone();
    }

    /** @return the quantity */
    public Quantity quantity() {
        return channel.quantity();
    }

    /** @return the channel name, {@code ""} for the primary value */
    public String channel() {
        return channel.name();
    }

    /** @return monotonic milliseconds at acquisition */
    public long tMs() {
        return tMs;
    }

    /** @return the quality */
    public Quality quality() {
        return quality;
    }

    /** @return the error code, or null unless the quality is ERROR */
    public ErrorCode error() {
        return error;
    }

    /** @return Unix time in seconds, or null if not recorded */
    public Double tWall() {
        return tWall;
    }

    /** @return 1σ in the unit of the value, or null if unknown */
    public Double uncertainty() {
        return uncertainty;
    }

    /**
     * @param q the new quality
     * @return a copy with that quality
     */
    public Reading withQuality(Quality q) {
        return new Reading(values, channel, tMs, q, error, tWall, uncertainty);
    }

    /**
     * @param value the new scalar value
     * @return a copy with that value
     */
    public Reading withValue(double value) {
        return new Reading(new double[]{value}, channel, tMs, quality, error, tWall, uncertainty);
    }

    /**
     * @param seconds Unix time in seconds, or null
     * @return a copy with that wall-clock time
     */
    public Reading withTWall(Double seconds) {
        return new Reading(values, channel, tMs, quality, error, seconds, uncertainty);
    }

    /**
     * @param sigma 1σ in the unit of the value, or null
     * @return a copy with that uncertainty
     */
    public Reading withUncertainty(Double sigma) {
        return new Reading(values, channel, tMs, quality, error, tWall, sigma);
    }

    @Override
    public String toString() {
        String v = values.length == 1 ? Double.toString(values[0])
                : values.length <= 3 ? Arrays.toString(values) : "[" + values.length + " values]";
        return "Reading[" + channel.quantity() + (channel.name().isEmpty() ? "" : "/" + channel.name())
                + " " + v + " t=" + tMs + " " + quality + (error == null ? "" : " " + error) + "]";
    }
}
