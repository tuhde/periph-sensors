package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.Filter;

/** Holds the output until the input differs from it by more than {@code width}. */
public final class Deadband extends Filter {
    private final double width;
    private double y;
    private boolean started;

    /** @param width largest difference that is ignored, {@code >= 0} */
    public Deadband(double width) {
        if (!(width >= 0)) throw new IllegalArgumentException("width must be >= 0");
        this.width = width;
    }

    @Override
    protected double step(double x, long tMs) {
        if (!started || Math.abs(x - y) > width) {
            y = x;
            started = true;
        }
        return y;
    }

    @Override
    public void reset() {
        super.reset();
        started = false;
    }
}
