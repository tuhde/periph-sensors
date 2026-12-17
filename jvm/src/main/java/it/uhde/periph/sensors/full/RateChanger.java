package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.ErrorCode;
import it.uhde.periph.sensors.Quality;
import it.uhde.periph.sensors.Reading;
import it.uhde.periph.sensors.ScalarSource;
import it.uhde.periph.sensors.WrappedSource;
import java.util.ArrayList;
import java.util.List;

/**
 * A filter that emits zero or more samples per input. Pending outputs are produced on demand,
 * so a long gap between two samples needs no buffer when the filter wraps a source.
 */
public abstract class RateChanger {
    /**
     * One emitted sample.
     *
     * @param tMs its time in ms
     * @param y   its value
     */
    public record Sample(long tMs, double y) {}

    record Emitted(long tMs, double y, Quality quality) {}

    abstract void feed(double x, long tMs, Quality quality);

    /** @return the next pending output, or null */
    abstract Emitted pop();

    /** Returns to the initial state. */
    public abstract void reset();

    /**
     * Consumes one sample.
     *
     * @param x   the sample; NaN is ignored
     * @param tMs its time in ms
     * @return the emitted samples, possibly none
     */
    public final List<Sample> update(double x, long tMs) {
        List<Sample> out = new ArrayList<>();
        if (!Double.isNaN(x)) {
            feed(x, tMs, Quality.OK);
            for (Emitted e = pop(); e != null; e = pop()) out.add(new Sample(e.tMs, e.y));
        }
        return out;
    }

    /**
     * @param source the source to resample or decimate
     * @return a source that returns one output of this filter per read, or ERROR / NOT_READY
     */
    public final ScalarSource filter(ScalarSource source) {
        return new WrappedSource(source) {
            private Reading emit(Emitted e) {
                return Reading.of(quantities().get(0), e.tMs, e.y).withQuality(e.quality);
            }

            @Override
            protected Reading pending() {
                Emitted e = pop();
                return e == null ? null : emit(e);
            }

            @Override
            protected Reading sample(Reading r) {
                if (r.quality() == Quality.ERROR) return r;
                if (!Double.isNaN(r.value())) {
                    feed(r.value(), r.tMs(), r.quality());
                    Emitted e = pop();
                    if (e != null) return emit(e);
                }
                return Reading.failed(quantities().get(0), r.tMs(), ErrorCode.NOT_READY);
            }
        };
    }
}
