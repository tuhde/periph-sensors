package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.Ticks;

/** Integer rate limiter. */
public final class RateLimiterFixed extends FixedFilter {
    // No two int32 samples are further apart than this.
    private static final long MAX_STEP = 1L << 32;

    private final int maxRate;
    private int y;
    private long t;
    private boolean started;

    /** @param maxRate largest change of the output in sample units per second, {@code >= 0} */
    public RateLimiterFixed(int maxRate) {
        if (maxRate < 0) throw new IllegalArgumentException("maxRate must be >= 0");
        this.maxRate = maxRate;
    }

    @Override
    public int update(int x, long tMs) {
        if (!started) {
            y = x;
            started = true;
        } else {
            long dt = Math.max(0, Ticks.ticksDiff(tMs, t));
            long step = maxRate != 0 && dt > Long.MAX_VALUE / maxRate
                    ? MAX_STEP : Math.min(MAX_STEP, maxRate * dt / 1000);
            y = (int) (y + Math.max(-step, Math.min(step, (long) x - y)));
        }
        t = tMs;
        return y;
    }

    @Override
    public void reset() {
        started = false;
    }
}
