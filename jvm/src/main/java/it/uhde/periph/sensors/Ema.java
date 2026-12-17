package it.uhde.periph.sensors;

/** Exponential moving average: {@code y0 = x0}, then {@code y = y + alpha·(x − y)}. */
public final class Ema extends Filter {
    private final double alpha;
    private double y;
    private boolean started;

    /** @param alpha smoothing factor, {@code 0 < alpha <= 1} */
    public Ema(double alpha) {
        if (!(alpha > 0 && alpha <= 1)) throw new IllegalArgumentException("alpha must be in (0, 1]");
        this.alpha = alpha;
    }

    @Override
    protected double step(double x, long tMs) {
        y = started ? y + alpha * (x - y) : x;
        started = true;
        return y;
    }

    @Override
    public void reset() {
        super.reset();
        started = false;
    }
}
