package it.uhde.periph.sensors;

import java.util.List;
import java.util.Objects;

/**
 * Base of the sources that wrap another {@link ScalarSource} and transform its readings. It
 * recognises a rate-limited source repeating its previous reading, which is not a new sample.
 */
public abstract class WrappedSource implements ScalarSource {
    private final ScalarSource source;
    private long tMs;
    private Reading out;

    /** @param source the wrapped source */
    protected WrappedSource(ScalarSource source) {
        this.source = Objects.requireNonNull(source, "source");
    }

    /**
     * @param r a new reading of the wrapped source, possibly an ERROR
     * @return the output for it
     */
    protected abstract Reading sample(Reading r);

    /** @return an output that is due without reading the wrapped source, or null */
    protected Reading pending() {
        return null;
    }

    @Override
    public synchronized Reading read() {
        Reading ready = pending();
        if (ready != null) return out = ready;
        Reading r = source.read();
        if (out != null && r.tMs() == tMs && source.minInterval() > 0) return out;
        tMs = r.tMs();
        return out = sample(r);
    }

    @Override public List<Channel> quantities() { return source.quantities(); }
    @Override public void trigger() { source.trigger(); }
    @Override public boolean isReady() { return source.isReady(); }
    @Override public double minInterval() { return source.minInterval(); }
    @Override public void close() { source.close(); }
}
