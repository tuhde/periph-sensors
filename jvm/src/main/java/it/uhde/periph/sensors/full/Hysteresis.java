package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.Filter;

/** Two-level switch: 1 at or above {@code high}, 0 at or below {@code low}, unchanged in between. */
public final class Hysteresis extends Filter {
    private final double low;
    private final double high;
    private boolean on;

    /**
     * @param low  the output drops to 0 at or below this
     * @param high the output rises to 1 at or above this; {@code >= low}
     */
    public Hysteresis(double low, double high) {
        if (!(low <= high)) throw new IllegalArgumentException("low must be <= high");
        this.low = low;
        this.high = high;
    }

    @Override
    protected double step(double x, long tMs) {
        if (x >= high) on = true;
        else if (x <= low) on = false;
        return on ? 1 : 0;
    }

    @Override
    public void reset() {
        super.reset();
        on = false;
    }
}
