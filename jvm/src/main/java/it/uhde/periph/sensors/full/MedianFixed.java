package it.uhde.periph.sensors.full;

import java.util.Arrays;

/** Integer median of the last {@code n} samples; an even count rounds the middle mean half up. */
public final class MedianFixed extends FixedFilter {
    private final int[] ring;
    private final int[] scratch;
    private int pos;
    private int count;

    /** @param n window size, {@code >= 1} */
    public MedianFixed(int n) {
        if (n < 1) throw new IllegalArgumentException("n must be >= 1");
        ring = new int[n];
        scratch = new int[n];
    }

    @Override
    public int update(int x, long tMs) {
        ring[pos] = x;
        pos = (pos + 1) % ring.length;
        if (count < ring.length) count++;
        System.arraycopy(ring, 0, scratch, 0, count);
        Arrays.sort(scratch, 0, count);
        int mid = count / 2;
        if (count % 2 == 1) return scratch[mid];
        return (int) (((long) scratch[mid - 1] + scratch[mid] + 1) >> 1);
    }

    @Override
    public void reset() {
        pos = 0;
        count = 0;
    }
}
