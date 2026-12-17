package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.Channel;
import it.uhde.periph.sensors.ErrorCode;
import it.uhde.periph.sensors.Quality;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.Reading;
import it.uhde.periph.sensors.ScalarSource;
import it.uhde.periph.sensors.Ticks;
import it.uhde.periph.sensors.Window;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.Objects;
import java.util.function.LongSupplier;

/**
 * Fuses several {@link ScalarSource}s of one quantity and excludes the ones that keep failing.
 *
 * <pre>{@code
 * var room = RedundantSensor.of(a, b, c).maxDeviation(1.0).build();
 * }</pre>
 */
public final class RedundantSensor extends Combined {
    /** How the candidate values are combined. */
    public enum Strategy { MEDIAN, MEAN, WEIGHTED }

    /** State of one source as reported by {@link #health()}. */
    public enum State { OK, SUSPECT, EXCLUDED }

    /**
     * Health of one source.
     *
     * @param state     OK, SUSPECT while {@code bad > 0}, or EXCLUDED
     * @param bad       consecutive bad reads
     * @param good      consecutive good reads
     * @param lastError the source's most recent error code, or null
     */
    public record Health(State state, int bad, int good, ErrorCode lastError) {}

    /** Collects the options of a {@link RedundantSensor}. */
    public static final class Builder {
        private final List<ScalarSource> sources;
        private Strategy strategy = Strategy.MEDIAN;
        private double[] weights;
        private Double maxDeviation;
        private int failAfter = 3;
        private int recoverAfter = 3;
        private Double staleAfter;
        private LongSupplier clock = Ticks::ticksMs;

        private Builder(List<? extends ScalarSource> sources) {
            this.sources = List.copyOf(sources);
        }

        /** @param s how to combine the values; default MEDIAN @return this */
        public Builder strategy(Strategy s) {
            strategy = Objects.requireNonNull(s, "strategy");
            return this;
        }

        /** @param w one positive weight per source; selects {@link Strategy#WEIGHTED} @return this */
        public Builder weights(double... w) {
            strategy = Strategy.WEIGHTED;
            weights = w.clone();
            return this;
        }

        /** @param d outlier threshold in the quantity's unit, {@code >= 0} @return this */
        public Builder maxDeviation(double d) {
            maxDeviation = d;
            return this;
        }

        /** @param n consecutive bad reads before a source is excluded; default 3 @return this */
        public Builder failAfter(int n) {
            failAfter = n;
            return this;
        }

        /** @param n consecutive good reads before a source is readmitted; default 3 @return this */
        public Builder recoverAfter(int n) {
            recoverAfter = n;
            return this;
        }

        /** @param seconds largest accepted age of a reading, {@code >= 0} @return this */
        public Builder staleAfter(double seconds) {
            staleAfter = seconds;
            return this;
        }

        /** @param c ms clock in the domain of the readings' times; used for the age @return this */
        public Builder clock(LongSupplier c) {
            clock = Objects.requireNonNull(c, "clock");
            return this;
        }

        /**
         * @return the sensor
         * @throws IllegalArgumentException if the sources or the options are invalid
         */
        public RedundantSensor build() {
            return new RedundantSensor(this);
        }
    }

    /**
     * @param sources sources of the same quantity
     * @return a builder with the default options
     */
    public static Builder of(ScalarSource... sources) {
        return new Builder(Arrays.asList(sources));
    }

    /**
     * @param sources sources of the same quantity
     * @return a builder with the default options
     */
    public static Builder of(List<? extends ScalarSource> sources) {
        return new Builder(sources);
    }

    private static final class Entry {
        int bad;
        int good;
        boolean excluded;
        boolean disagreed;
        ErrorCode lastError;
    }

    private final Channel channel;
    private final Strategy strategy;
    private final double[] weights;
    private final Double maxDev;
    private final int failAfter;
    private final int recoverAfter;
    private final Double staleAfter;
    private final LongSupplier clock;
    private final Entry[] state;

    private RedundantSensor(Builder b) {
        super(b.sources);
        int n = sources.size();
        List<Channel> pairs = sources.stream().map(s -> s.quantities().get(0)).toList();
        Quantity quantity = pairs.get(0).quantity();
        if (pairs.stream().anyMatch(c -> c.quantity() != quantity)) {
            throw new IllegalArgumentException("all sources must deliver the same quantity");
        }
        if (quantity.isVector()) throw new IllegalArgumentException("RedundantSensor fuses scalars");
        long equivalent = pairs.stream().filter(c -> c.name().equals("equivalent")).count();
        if (quantity == Quantity.CO2 && equivalent != 0 && equivalent != n) {
            throw new IllegalArgumentException("equivalent CO2 cannot be mixed with other CO2 channels");
        }
        if (b.strategy == Strategy.WEIGHTED && (b.weights == null || b.weights.length != n
                || !Arrays.stream(b.weights).allMatch(w -> w > 0))) {
            throw new IllegalArgumentException("weighted needs one positive weight per source");
        }
        if (b.maxDeviation != null && !(b.maxDeviation >= 0)) throw new IllegalArgumentException("maxDeviation must be >= 0");
        if (b.failAfter < 1 || b.recoverAfter < 1) throw new IllegalArgumentException("failAfter and recoverAfter must be >= 1");
        if (b.staleAfter != null && !(b.staleAfter >= 0)) throw new IllegalArgumentException("staleAfter must be >= 0");
        channel = Channel.of(quantity);
        strategy = b.strategy;
        weights = b.weights == null ? null : b.weights.clone();
        maxDev = b.maxDeviation;
        failAfter = b.failAfter;
        recoverAfter = b.recoverAfter;
        staleAfter = b.staleAfter;
        clock = b.clock;
        state = new Entry[n];
        for (int i = 0; i < n; i++) state[i] = new Entry();
    }

    @Override
    public List<Channel> quantities() {
        return List.of(channel);
    }

    private boolean isCandidate(Reading r, long now) {
        if (r.quality() != Quality.OK && r.quality() != Quality.SUSPECT) return false;
        if (!Double.isFinite(r.value())) return false;
        return staleAfter == null || Ticks.ticksDiff(now, r.tMs()) <= staleAfter * 1000;
    }

    private static double median(Reading[] readings, List<Integer> indices) {
        double[] v = indices.stream().mapToDouble(i -> readings[i].value()).sorted().toArray();
        return Window.medianOfSorted(v);
    }

    private double fuse(Reading[] readings, List<Integer> used) {
        if (strategy == Strategy.MEDIAN) return median(readings, used);
        double total = 0;
        double weight = 0;
        for (int i : used) {
            double w = strategy == Strategy.WEIGHTED ? weights[i] : 1;
            total += w * readings[i].value();
            weight += w;
        }
        return total / weight;
    }

    /** Value to judge excluded sources by while all sources are excluded, or null. */
    private Double recoveryReference(Reading[] readings, boolean[] cand) {
        List<Integer> trusted = new ArrayList<>();
        List<Integer> all = new ArrayList<>();
        for (int i = 0; i < readings.length; i++) {
            if (!cand[i]) continue;
            all.add(i);
            if (!state[i].disagreed) trusted.add(i);
        }
        if (!trusted.isEmpty()) return median(readings, trusted);
        if (!all.isEmpty()) {
            double m = median(readings, all);
            long agreeing = all.stream().filter(i -> Math.abs(readings[i].value() - m) <= maxDev).count();
            if (2 * agreeing > readings.length) return m;
        }
        return null;
    }

    @Override
    public synchronized Reading read() {
        Reading[] readings = readSources();
        long now = clock.getAsLong();
        boolean[] cand = new boolean[readings.length];
        List<Integer> active = new ArrayList<>();
        for (int i = 0; i < readings.length; i++) {
            cand[i] = isCandidate(readings[i], now);
            if (cand[i] && !state[i].excluded) active.add(i);
        }
        List<Integer> outliers = new ArrayList<>();
        if (maxDev != null && active.size() >= 3) {
            double m = median(readings, active);
            for (int i : active) {
                if (Math.abs(readings[i].value() - m) > maxDev) outliers.add(i);
            }
        }
        List<Integer> used = new ArrayList<>(active);
        used.removeAll(outliers);
        Double value = used.isEmpty() ? null : fuse(readings, used);
        Double reference = value;
        boolean trustedOnly = false;
        if (maxDev != null && Arrays.stream(state).allMatch(s -> s.excluded)) {
            reference = recoveryReference(readings, cand);
            for (int i = 0; i < state.length; i++) trustedOnly |= cand[i] && !state[i].disagreed;
        }

        for (int i = 0; i < state.length; i++) {
            Entry s = state[i];
            Reading r = readings[i];
            if (r.error() != null) s.lastError = r.error();
            boolean good = !s.excluded ? used.contains(i) : cand[i] && (maxDev == null
                    || (reference != null && Math.abs(r.value() - reference) <= maxDev
                        && !(trustedOnly && s.disagreed)));
            if (good) {
                s.disagreed = false;
                s.bad = 0;
                s.good++;
                if (s.excluded && s.good >= recoverAfter) s.excluded = false;
            } else {
                if (cand[i] && (outliers.contains(i) || (s.excluded && value != null))) s.disagreed = true;
                s.good = 0;
                s.bad++;
                if (s.bad >= failAfter) s.excluded = true;
            }
        }

        if (value == null) return Reading.failed(channel, now, ErrorCode.NOT_READY);
        Reading[] fused = used.stream().map(i -> readings[i]).toArray(Reading[]::new);
        Reading out = Reading.of(channel, oldest(fused), value);
        if (maxDev != null && fused.length == 2 && Math.abs(fused[0].value() - fused[1].value()) > maxDev) {
            out = out.withQuality(Quality.SUSPECT);
        }
        return out;
    }

    /** @return the health of each source, in the order the sources were given */
    public synchronized List<Health> health() {
        return Arrays.stream(state)
                .map(s -> new Health(s.excluded ? State.EXCLUDED : s.bad > 0 ? State.SUSPECT : State.OK,
                        s.bad, s.good, s.lastError))
                .toList();
    }
}
