package it.uhde.periph.sensors;

import java.util.List;
import java.util.Objects;

/**
 * A {@link ScalarSource} that replays given values, with a caller-controlled clock. After the
 * last value, every read gives ERROR / NOT_READY.
 */
public final class MockSource implements ScalarSource {
    private final Channel channel;
    private final List<?> values;
    private int index;
    private long now;

    /**
     * @param quantity a scalar quantity
     * @param values   {@link Number}s and {@link ErrorCode}s, returned in order
     */
    public MockSource(Quantity quantity, List<?> values) {
        this(quantity, values, "");
    }

    /**
     * @param quantity a scalar quantity
     * @param values   {@link Number}s and {@link ErrorCode}s, returned in order
     * @param name     the channel name
     */
    public MockSource(Quantity quantity, List<?> values, String name) {
        channel = new Channel(quantity, name);
        if (quantity.isVector()) throw new IllegalArgumentException("MockSource delivers scalars");
        this.values = List.copyOf(values);
        for (Object v : this.values) {
            if (!(v instanceof Number) && !(v instanceof ErrorCode)) {
                throw new IllegalArgumentException("values must be numbers or ErrorCodes: " + v);
            }
        }
    }

    /** @return current clock value in ms */
    public long now() {
        return now;
    }

    /**
     * Moves the clock forward.
     *
     * @param ms milliseconds, {@code >= 0}
     */
    public void advance(long ms) {
        if (ms < 0) throw new IllegalArgumentException("ms must be >= 0");
        now = Ticks.ticksAdd(now, ms);
    }

    @Override
    public List<Channel> quantities() {
        return List.of(channel);
    }

    @Override
    public synchronized Reading read() {
        Object v = index < values.size() ? values.get(index++) : ErrorCode.NOT_READY;
        if (v instanceof ErrorCode code) return Reading.failed(channel, now, code);
        return Reading.of(channel, now, ((Number) Objects.requireNonNull(v)).doubleValue());
    }
}
