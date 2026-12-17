package it.uhde.periph.sensors;

import static org.junit.jupiter.api.Assertions.*;

import it.uhde.periph.sensors.full.*;
import java.io.IOException;
import java.net.SocketTimeoutException;
import java.util.ArrayList;
import java.util.List;
import org.junit.jupiter.api.Test;

class CoreTest {
    private static final Channel T = Channel.of(Quantity.TEMPERATURE);

    private long now;

    /** A sensor with two values that counts its measurements. */
    private final class Fake extends Sensor {
        int measurements;
        double interval;
        Exception failure;

        Fake() {
            super(() -> now);
        }

        @Override
        public List<Channel> quantities() {
            return List.of(T, Channel.of(Quantity.ACCELERATION));
        }

        @Override
        protected List<Reading> measure(long tMs) throws Exception {
            measurements++;
            if (failure != null) throw failure;
            return List.of(Reading.of(T, tMs, measurements),
                    Reading.of(Channel.of(Quantity.ACCELERATION), tMs, 1, 2, 3));
        }

        @Override
        public double minInterval() {
            return interval;
        }
    }

    private static MockSource temps(Object... values) {
        return new MockSource(Quantity.TEMPERATURE, List.of(values));
    }

    @Test
    void errorCodes() {
        assertEquals(ErrorCode.TIMEOUT, ErrorCode.of(new SocketTimeoutException()));
        assertEquals(ErrorCode.TIMEOUT, ErrorCode.of(new IOException("AHT20 measurement timeout")));
        assertEquals(ErrorCode.TIMEOUT, ErrorCode.of(new IOException("Connection timed out")));
        assertEquals(ErrorCode.TIMEOUT, ErrorCode.of(new IOException("ENS160: NEWDAT not set within 5000 ms")));
        assertEquals(ErrorCode.TIMEOUT, ErrorCode.of(new IOException("RRH62000 no new data within 4 s")));
        assertEquals(ErrorCode.NOT_SUPPORTED, ErrorCode.of(new UnsupportedOperationException()));
        assertEquals(ErrorCode.BUS, ErrorCode.of(new IOException("CRC mismatch")));
        assertEquals(ErrorCode.BUS, ErrorCode.of(new IOException()));
        assertEquals(ErrorCode.BUS, ErrorCode.of(new IllegalStateException()));
    }

    @Test
    void errorReadingsAreNaN() {
        assertTrue(Double.isNaN(Reading.failed(T, 0, ErrorCode.BUS).value()));
        double[] v = Reading.failed(Channel.of(Quantity.ACCELERATION), 0, ErrorCode.BUS).values();
        assertEquals(3, v.length);
    }

    @Test
    void readingsAreImmutable() {
        double[] in = {1, 2, 3};
        Reading r = Reading.of(Channel.of(Quantity.ACCELERATION), 0, in);
        in[0] = 9;
        r.values()[1] = 9;
        assertArrayEquals(new double[]{1, 2, 3}, r.values());
    }

    @Test
    void staleAndUnits() {
        Reading r = Reading.of(T, 1000, 300);
        assertFalse(Errors.isStale(r, 3000, 2));
        assertTrue(Errors.isStale(r, 3001, 2));
        assertEquals(273.15, Units.kelvin(0), 1e-12);
        assertEquals(1013.25, Units.hectopascal(101325), 1e-12);
    }

    @Test
    void mockSource() {
        MockSource m = temps(1.5);
        m.advance(5);
        assertEquals(1.5, m.read().value());
        assertEquals(5, m.read().tMs());
        assertEquals(ErrorCode.NOT_READY, m.read().error());
        assertThrows(IllegalArgumentException.class, () -> m.advance(-1));
    }

    @Test
    void channelsShareARateLimitedMeasurement() {
        Fake s = new Fake();
        s.interval = 1;
        ScalarSource t = s.channel(Quantity.TEMPERATURE);
        Vector3Source a = Channels.vector(s, Quantity.ACCELERATION);
        assertEquals(1, t.read().value());
        now = 999;
        assertArrayEquals(new double[]{1, 2, 3}, a.read().values());
        assertEquals(0, a.read().tMs());
        assertEquals(1, s.measurements);
        now = 1000;
        assertEquals(2, t.read().value());
    }

    @Test
    void unrestrictedSensorMeasuresEveryTime() {
        Fake s = new Fake();
        s.read();
        s.read();
        assertEquals(2, s.measurements);
    }

    @Test
    void failureGivesOneErrorPerQuantity() {
        Fake s = new Fake();
        s.failure = new IOException("NACK");
        List<Reading> out = s.read();
        assertEquals(2, out.size());
        assertTrue(out.stream().allMatch(r -> r.quality() == Quality.ERROR && r.error() == ErrorCode.BUS));
    }

    @Test
    void wrongChannelThrows() {
        Fake s = new Fake();
        assertThrows(IllegalArgumentException.class, () -> s.channel(Quantity.PRESSURE));
        assertThrows(IllegalArgumentException.class, () -> s.channel(Quantity.ACCELERATION));
        assertThrows(IllegalArgumentException.class, () -> Channels.vector(s, Quantity.TEMPERATURE));
        assertThrows(IllegalArgumentException.class, () -> Channels.image(s, Quantity.TEMPERATURE, ""));
    }

    @Test
    void invalidParameters() {
        assertThrows(IllegalArgumentException.class, () -> new Ema(0));
        assertThrows(IllegalArgumentException.class, () -> new Ema(Double.NaN));
        assertThrows(IllegalArgumentException.class, () -> new Median(0));
        assertThrows(IllegalArgumentException.class, () -> new TrimmedMean(5, -1));
        assertThrows(IllegalArgumentException.class, () -> new Hysteresis(2, 1));
        assertThrows(IllegalArgumentException.class, () -> new Resample(0));
        assertThrows(IllegalArgumentException.class, () -> new EmaFixed(32769));
        assertThrows(IllegalArgumentException.class, () -> new StuckDetector(1));
    }

    @Test
    void filterPassesErrorsThroughAndKeepsItsState() {
        ScalarSource f = new Ema(0.5).filter(temps(10.0, ErrorCode.TIMEOUT, 20.0));
        assertEquals(10, f.read().value());
        assertEquals(ErrorCode.TIMEOUT, f.read().error());
        assertEquals(15, f.read().value());
    }

    @Test
    void repeatedReadingIsNotANewSample() {
        Fake s = new Fake();
        s.interval = 1;
        ScalarSource f = new Ema(0.5).filter(s.channel(Quantity.TEMPERATURE));
        assertEquals(1, f.read().value());
        now = 500;
        assertEquals(1, f.read().value());
        now = 1000;
        assertEquals(1.5, f.read().value());
    }

    @Test
    void hampelMarksSuspect() {
        MockSource m = temps(1.0, 1.0, 1.0, 50.0);
        ScalarSource f = new Hampel(5).filter(m);
        f.read();
        f.read();
        f.read();
        Reading r = f.read();
        assertEquals(1, r.value());
        assertEquals(Quality.SUSPECT, r.quality());
    }

    @Test
    void wrappedDecimate() {
        ScalarSource f = new Decimate(2).filter(temps(1.0, 3.0));
        assertEquals(ErrorCode.NOT_READY, f.read().error());
        assertEquals(2, f.read().value());
    }

    @Test
    void wrappedResampleDrainsPendingBeforeReadingAgain() {
        MockSource m = temps(0.0, 30.0, 99.0);
        ScalarSource f = new Resample(10).filter(m);
        assertEquals(0, f.read().value());
        m.advance(30);
        for (int i = 1; i <= 3; i++) {
            Reading r = f.read();
            assertEquals(10.0 * i, r.value(), 1e-12);
            assertEquals(10L * i, r.tMs());
        }
        assertEquals(ErrorCode.NOT_READY, f.read().error());
    }

    @Test
    void fixedFiltersAtTheInt32Limits() {
        EmaFixed e = new EmaFixed(32768);
        assertEquals(Integer.MIN_VALUE, e.update(Integer.MIN_VALUE, 0));
        assertEquals(Integer.MAX_VALUE, e.update(Integer.MAX_VALUE, 1));
        RateLimiterFixed r = new RateLimiterFixed(Integer.MAX_VALUE);
        r.update(Integer.MIN_VALUE, 0);
        assertEquals(Integer.MAX_VALUE, r.update(Integer.MAX_VALUE, Long.MAX_VALUE));
        DeadbandFixed d = new DeadbandFixed(1);
        d.update(Integer.MIN_VALUE, 0);
        assertEquals(Integer.MAX_VALUE, d.update(Integer.MAX_VALUE, 1));
    }

    @Test
    void stuckDetector() {
        ScalarSource s = new StuckDetector(3).filter(temps(5.0, 5.0, ErrorCode.BUS, 5.0, 6.0));
        assertEquals(Quality.OK, s.read().quality());
        assertEquals(Quality.OK, s.read().quality());
        assertEquals(Quality.ERROR, s.read().quality());
        assertEquals(Quality.SUSPECT, s.read().quality());
        assertEquals(Quality.OK, s.read().quality());
    }

    // Poller

    private final List<Long> sleeps = new ArrayList<>();

    private Poller poller(Source s, double periodS) {
        return new Poller(s, periodS, () -> now, ms -> {
            sleeps.add(ms);
            now += ms;
        });
    }

    @Test
    void pollerKeepsItsGridAndSkipsMissedSlots() {
        Fake s = new Fake();
        Poller p = poller(s, 1);
        assertEquals(0, p.next().tMs());
        p.next();
        now = 3400;
        assertEquals(3400, p.next().tMs());
        p.next();
        assertEquals(4000, p.next().tMs());
        assertEquals(List.of(600L), sleeps);
    }

    @Test
    void periodRounding() {
        assertEquals(100, Poller.periodMs(0.1, 0));
        assertEquals(3_600_000, Poller.periodMs(3600, 0));
        assertEquals(1, Poller.periodMs(0.0000001, 0));
        assertEquals(2000, Poller.periodMs(1, 2));
        assertThrows(IllegalArgumentException.class, () -> Poller.periodMs(0, 0));
    }

    @Test
    void interruptEndsThePoller() {
        Poller p = new Poller(temps(1.0, 2.0), 1, () -> now, ms -> {
            throw new InterruptedException();
        });
        assertEquals(1, p.next().value());
        assertFalse(p.hasNext());
        assertTrue(Thread.interrupted());
    }

    // RedundantSensor, DerivedSensor, Scheduler

    private static List<RedundantSensor.State> states(RedundantSensor r) {
        return r.health().stream().map(RedundantSensor.Health::state).toList();
    }

    @Test
    void redundantExcludesAndReadmits() {
        MockSource bad = temps(10.0, 50.0, 50.0, 50.0, 10.0, 10.0, 10.0);
        RedundantSensor r = RedundantSensor.of(
                temps(10., 10., 10., 10., 10., 10., 10.), temps(10., 10., 10., 10., 10., 10., 10.), bad)
                .maxDeviation(1).clock(() -> now).build();
        r.read();
        r.read();
        assertEquals(RedundantSensor.State.SUSPECT, states(r).get(2));
        r.read();
        assertEquals(10, r.read().value());
        assertEquals(RedundantSensor.State.EXCLUDED, states(r).get(2));
        r.read();
        r.read();
        assertEquals(RedundantSensor.State.EXCLUDED, states(r).get(2));
        r.read();
        assertEquals(RedundantSensor.State.OK, states(r).get(2));
    }

    @Test
    void redundantTwoDisagreeingIsSuspect() {
        RedundantSensor r = RedundantSensor.of(temps(10.0), temps(20.0)).maxDeviation(1).clock(() -> now).build();
        Reading out = r.read();
        assertEquals(15, out.value());
        assertEquals(Quality.SUSPECT, out.quality());
    }

    @Test
    void redundantMeanAndWeighted() {
        assertEquals(20, RedundantSensor.of(temps(10.0), temps(20.0), temps(30.0))
                .strategy(RedundantSensor.Strategy.MEAN).build().read().value());
        assertEquals(12.5, RedundantSensor.of(temps(10.0), temps(20.0)).weights(3, 1).build().read().value());
    }

    @Test
    void redundantStaleReadingIsNoCandidate() {
        MockSource m = temps(10.0);
        now = 5000;
        RedundantSensor r = RedundantSensor.of(m).staleAfter(1).clock(() -> now).build();
        assertEquals(ErrorCode.NOT_READY, r.read().error());
    }

    @Test
    void redundantSourcesThatOnlyFailedReturnOneByOne() {
        MockSource a = temps(ErrorCode.BUS, 10.0, 10.0, 10.0);
        MockSource b = temps(ErrorCode.BUS, ErrorCode.BUS, ErrorCode.BUS, ErrorCode.BUS);
        RedundantSensor r = RedundantSensor.of(a, b).maxDeviation(1).failAfter(1).recoverAfter(3)
                .clock(() -> now).build();
        for (int i = 0; i < 4; i++) r.read();
        assertEquals(List.of(RedundantSensor.State.OK, RedundantSensor.State.EXCLUDED), states(r));
    }

    @Test
    void redundantDisagreeingSourceIsNotReadmittedAlone() {
        MockSource good1 = temps(10.0, 10.0, ErrorCode.BUS, ErrorCode.BUS, ErrorCode.BUS, ErrorCode.BUS);
        MockSource good2 = temps(10.0, 10.0, ErrorCode.BUS, ErrorCode.BUS, ErrorCode.BUS, ErrorCode.BUS);
        MockSource bad = temps(50.0, 50.0, 50.0, 50.0, 50.0, 50.0);
        RedundantSensor r = RedundantSensor.of(good1, good2, bad).maxDeviation(1).failAfter(1).recoverAfter(2)
                .clock(() -> now).build();
        for (int i = 0; i < 6; i++) r.read();
        assertEquals(RedundantSensor.State.EXCLUDED, states(r).get(2));
    }

    @Test
    void redundantRejectsMixedSources() {
        assertThrows(IllegalArgumentException.class, () -> RedundantSensor.of(temps(1.0),
                new MockSource(Quantity.PRESSURE, List.of(1.0))).build());
        assertThrows(IllegalArgumentException.class, () -> RedundantSensor.of(
                new MockSource(Quantity.CO2, List.of(1.0)),
                new MockSource(Quantity.CO2, List.of(1.0), "equivalent")).build());
        assertThrows(IllegalArgumentException.class, () -> RedundantSensor.of().build());
        assertThrows(IllegalArgumentException.class, () -> RedundantSensor.of(temps(1.0)).weights(1, 2).build());
    }

    @Test
    void derived() {
        DerivedSensor d = new DerivedSensor(v -> v[0] - v[1], List.of(temps(30.0), temps(10.0)), Quantity.TEMPERATURE, "delta");
        assertEquals(20, d.read().value());
        assertEquals(ErrorCode.NOT_READY, d.read().error());
        DerivedSensor throwing = new DerivedSensor(v -> {
            throw new ArithmeticException();
        }, List.of(temps(1.0)), Quantity.TEMPERATURE);
        assertEquals(ErrorCode.RANGE, throwing.read().error());
    }

    @Test
    void scheduler() {
        List<Double> fast = new ArrayList<>();
        List<Double> slow = new ArrayList<>();
        Scheduler s = new Scheduler(() -> now, ms -> now += ms);
        assertThrows(IllegalStateException.class, s::runOnce);
        s.add(temps(1.0, 2.0, 3.0), 1, r -> fast.add(r.value()));
        s.add(temps(10.0, 20.0), 2.5, r -> slow.add(r.value()));
        assertEquals(1.0, s.runOnce());
        now = 1000;
        assertEquals(1.0, s.runOnce());
        now = 2000;
        assertEquals(0.5, s.runOnce());
        assertEquals(List.of(1.0, 2.0, 3.0), fast);
        assertEquals(List.of(10.0), slow);
    }

    @Test
    void schedulerRunStopsOnInterrupt() {
        Scheduler s = new Scheduler(() -> now, ms -> {
            throw new InterruptedException();
        });
        s.add(temps(1.0), 1, r -> {});
        s.run();
        assertTrue(Thread.interrupted());
    }
}
