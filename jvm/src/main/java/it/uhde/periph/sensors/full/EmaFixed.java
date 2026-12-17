package it.uhde.periph.sensors.full;

/** Integer exponential moving average with a Q15 smoothing factor. */
public final class EmaFixed extends FixedFilter {
    private final int alphaQ15;
    private long s;
    private boolean started;

    /** @param alphaQ15 alpha in Q15, {@code 1..32768} */
    public EmaFixed(int alphaQ15) {
        if (alphaQ15 < 1 || alphaQ15 > 32768) throw new IllegalArgumentException("alphaQ15 must be in 1..32768");
        this.alphaQ15 = alphaQ15;
    }

    @Override
    public int update(int x, long tMs) {
        long xs = (long) x << 15;
        s = started ? s + ((alphaQ15 * (xs - s)) >> 15) : xs;
        started = true;
        return (int) ((s + 16384) >> 15);
    }

    @Override
    public void reset() {
        started = false;
    }
}
