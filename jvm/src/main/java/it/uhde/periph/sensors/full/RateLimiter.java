package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.Filter;
import it.uhde.periph.sensors.Ticks;

/** Limits how fast the output follows the input. */
public final class RateLimiter extends Filter {
    private final double maxRate;
    private double y;
    private long t;
    private boolean started;

    /** @param maxRate largest change of the output per second, {@code >= 0} */
    public RateLimiter(double maxRate) {
        if (!(maxRate >= 0)) throw new IllegalArgumentException("maxRate must be >= 0");
        this.maxRate = maxRate;
    }

    @Override
    protected double step(double x, long tMs) {
        if (!started) {
            y = x;
            started = true;
        } else {
            double limit = maxRate * Math.max(0, Ticks.ticksDiff(tMs, t)) / 1000;
            y += Math.max(-limit, Math.min(limit, x - y));
        }
        t = tMs;
        return y;
    }

    @Override
    public void reset() {
        super.reset();
        started = false;
    }
}
