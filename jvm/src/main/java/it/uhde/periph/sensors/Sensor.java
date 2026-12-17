package it.uhde.periph.sensors;

import java.util.List;
import java.util.Objects;
import java.util.function.LongSupplier;

/**
 * A device that delivers one or more readings per measurement.
 *
 * <p>Subclasses implement {@link #quantities()} and {@link #measure(long)}, and override
 * {@link #minInterval()} if the device restricts its measurement rate. {@link #read()} is
 * synchronized, so a device never sees two measurements at once.
 */
public abstract class Sensor implements Source {
    private LongSupplier clock;
    private List<Reading> last;
    private long lastT;

    /** A sensor on the system's monotonic clock. */
    protected Sensor() {
        this(Ticks::ticksMs);
    }

    /** @param clock returns ms in the domain of {@link Ticks#ticksMs()} */
    protected Sensor(LongSupplier clock) {
        this.clock = Objects.requireNonNull(clock, "clock");
    }

    /**
     * Replaces the clock that stamps readings and times {@link #minInterval()}. Call it before
     * the first read.
     *
     * @param clock returns ms in the domain of {@link Ticks#ticksMs()}
     * @return this sensor
     */
    public synchronized Sensor withClock(LongSupplier clock) {
        this.clock = Objects.requireNonNull(clock, "clock");
        last = null;
        clockChanged();
        return this;
    }

    /** Called after {@link #withClock}, for subclasses that remember a time. */
    protected void clockChanged() {}

    /** @return the current time of this sensor's clock in ms */
    protected final long now() {
        return clock.getAsLong();
    }

    /**
     * Measures once. Any exception thrown here becomes one ERROR reading per quantity.
     *
     * @param tMs the time to stamp the readings with
     * @return one reading per entry of {@link #quantities()}, all at {@code tMs}
     * @throws Exception if the measurement fails
     */
    protected abstract List<Reading> measure(long tMs) throws Exception;

    /**
     * Returns the readings of one measurement. A call sooner than {@link #minInterval()} after
     * the last measurement returns the previous readings unchanged, including their time.
     *
     * @return one reading per entry of {@link #quantities()}
     */
    public synchronized List<Reading> read() {
        long now = clock.getAsLong();
        if (last != null) {
            long age = Ticks.ticksDiff(now, lastT);
            if (age >= 0 && age < minInterval() * 1000) return last;
        }
        List<Reading> readings;
        try {
            readings = List.copyOf(measure(now));
        } catch (Exception e) {
            if (e instanceof InterruptedException) Thread.currentThread().interrupt();
            ErrorCode code = ErrorCode.of(e);
            readings = quantities().stream().map(c -> Reading.failed(c, now, code)).toList();
        }
        last = readings;
        lastT = now;
        return readings;
    }

    @Override
    public List<Reading> readAll() {
        return read();
    }

    /**
     * @param quantity a scalar quantity
     * @return a source for the primary channel of that quantity
     * @throws IllegalArgumentException if the sensor does not provide it as a scalar
     */
    public ScalarSource channel(Quantity quantity) {
        return channel(quantity, "");
    }

    /**
     * Returns a source for one value of this sensor. Channels of one sensor share the
     * underlying measurement. Vector and image values have their own accessors in
     * {@code it.uhde.periph.sensors.full.Channels}.
     *
     * @param quantity a scalar quantity
     * @param name     the channel name
     * @return a source for that value
     * @throws IllegalArgumentException if the sensor does not provide the pair as a scalar
     */
    public ScalarSource channel(Quantity quantity, String name) {
        int index = indexOf(quantity, name);
        if (quantity.isVector() || isImage(index)) {
            throw new IllegalArgumentException(quantity + " '" + name + "' is not a scalar; see full.Channels");
        }
        return new View(index);
    }

    /**
     * @param index position in {@link #quantities()}
     * @return true if the value at that position is an image
     */
    protected boolean isImage(int index) {
        return false;
    }

    private int indexOf(Quantity quantity, String name) {
        int index = quantities().indexOf(new Channel(quantity, name));
        if (index < 0) throw new IllegalArgumentException("sensor does not provide " + quantity + " '" + name + "'");
        return index;
    }

    /** One value of the enclosing sensor. */
    private final class View implements ScalarSource {
        private final int index;

        View(int index) {
            this.index = index;
        }

        @Override public List<Channel> quantities() { return List.of(Sensor.this.quantities().get(index)); }
        @Override public Reading read() { return Sensor.this.read().get(index); }
        @Override public void trigger() { Sensor.this.trigger(); }
        @Override public boolean isReady() { return Sensor.this.isReady(); }
        @Override public double minInterval() { return Sensor.this.minInterval(); }
        @Override public void close() { Sensor.this.close(); }
    }
}
