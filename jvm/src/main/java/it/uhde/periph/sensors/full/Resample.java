package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.Quality;
import it.uhde.periph.sensors.Ticks;

/** Linear interpolation onto a grid of {@code periodMs} starting at the first sample. */
public final class Resample extends RateChanger {
    private final long periodMs;
    private boolean first;
    private long due;
    private Emitted prev;
    private Emitted cur;

    /** @param periodMs grid spacing in ms, {@code >= 1} */
    public Resample(long periodMs) {
        if (periodMs < 1) throw new IllegalArgumentException("periodMs must be >= 1");
        this.periodMs = periodMs;
    }

    @Override
    void feed(double x, long tMs, Quality quality) {
        if (cur == null) {
            first = true;
            due = Ticks.ticksAdd(tMs, periodMs);
        }
        prev = cur;
        cur = new Emitted(tMs, x, quality);
    }

    @Override
    Emitted pop() {
        if (first) {
            first = false;
            return cur;
        }
        if (prev == null || Ticks.ticksDiff(due, cur.tMs()) > 0) return null;
        Emitted a = prev;
        Emitted b = cur;
        long t = due;
        long span = Ticks.ticksDiff(b.tMs(), a.tMs());
        double y = span == 0 ? b.y() : a.y() + (b.y() - a.y()) * Ticks.ticksDiff(t, a.tMs()) / span;
        due = Ticks.ticksAdd(t, periodMs);
        return new Emitted(t, y, Quality.worst(a.quality(), b.quality()));
    }

    @Override
    public void reset() {
        first = false;
        prev = null;
        cur = null;
    }
}
