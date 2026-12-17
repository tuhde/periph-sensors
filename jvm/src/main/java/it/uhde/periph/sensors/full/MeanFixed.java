package it.uhde.periph.sensors.full;

/** Integer mean of the last {@code n} samples, halves rounded up. */
public final class MeanFixed extends FixedFilter {
    private final int[] ring;
    private int pos;
    private int count;
    private long sum;

    /** @param n window size, {@code >= 1} */
    public MeanFixed(int n) {
        if (n < 1) throw new IllegalArgumentException("n must be >= 1");
        ring = new int[n];
    }

    @Override
    public int update(int x, long tMs) {
        if (count == ring.length) sum -= ring[pos];
        else count++;
        ring[pos] = x;
        sum += x;
        pos = (pos + 1) % ring.length;
        return (int) Math.floorDiv(2 * sum + count, 2L * count);
    }

    @Override
    public void reset() {
        pos = 0;
        count = 0;
        sum = 0;
    }
}
