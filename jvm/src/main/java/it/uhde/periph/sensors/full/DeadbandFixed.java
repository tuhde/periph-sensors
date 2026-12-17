package it.uhde.periph.sensors.full;

/** Integer deadband. */
public final class DeadbandFixed extends FixedFilter {
    private final int width;
    private int y;
    private boolean started;

    /** @param width largest difference that is ignored, {@code >= 0} */
    public DeadbandFixed(int width) {
        if (width < 0) throw new IllegalArgumentException("width must be >= 0");
        this.width = width;
    }

    @Override
    public int update(int x, long tMs) {
        if (!started || Math.abs((long) x - y) > width) {
            y = x;
            started = true;
        }
        return y;
    }

    @Override
    public void reset() {
        started = false;
    }
}
