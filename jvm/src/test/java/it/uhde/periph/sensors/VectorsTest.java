package it.uhde.periph.sensors;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.junit.jupiter.api.Assertions.fail;

import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import it.uhde.periph.sensors.full.*;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.List;
import java.util.stream.Stream;
import org.junit.jupiter.api.DynamicTest;
import org.junit.jupiter.api.TestFactory;

/** Every file in testvectors/filters/ against the implementation. */
class VectorsTest {
    private static final Path DIR = Path.of("..", "testvectors", "filters");

    private static Object make(String filter, JsonNode p) {
        return switch (filter) {
            case "ema" -> new Ema(p.get("alpha").asDouble());
            case "median" -> new Median(p.get("n").asInt());
            case "mean" -> new Mean(p.get("n").asInt());
            case "trimmed_mean" -> new TrimmedMean(p.get("n").asInt(), p.get("k").asInt());
            case "hampel" -> new Hampel(p.get("n").asInt(), p.path("n_sigma").asDouble(3), p.path("min_sigma").asDouble(0));
            case "rate_limiter" -> new RateLimiter(p.get("max_rate").asDouble());
            case "deadband" -> new Deadband(p.get("width").asDouble());
            case "hysteresis" -> new Hysteresis(p.get("low").asDouble(), p.get("high").asDouble());
            case "decimate" -> new Decimate(p.get("m").asInt());
            case "resample" -> new Resample(p.get("period_ms").asLong());
            case "stats" -> new Stats();
            case "trend" -> new Trend(p.get("n").asInt());
            case "ema_fixed" -> new EmaFixed(p.get("alpha_q15").asInt());
            case "mean_fixed" -> new MeanFixed(p.get("n").asInt());
            case "median_fixed" -> new MedianFixed(p.get("n").asInt());
            case "rate_limiter_fixed" -> new RateLimiterFixed(p.get("max_rate").asInt());
            case "deadband_fixed" -> new DeadbandFixed(p.get("width").asInt());
            default -> fail("filter " + filter + " is not implemented");
        };
    }

    private static void close(double actual, JsonNode expected, String what) {
        if (expected.isNull()) {
            assertTrue(Double.isNaN(actual), what + ": expected NaN, got " + actual);
            return;
        }
        double e = expected.asDouble();
        assertEquals(e, actual, Math.max(1e-9, 1e-9 * Math.abs(e)), what);
    }

    @TestFactory
    Stream<DynamicTest> goldenVectors() throws IOException {
        List<Path> files;
        try (Stream<Path> s = Files.list(DIR)) {
            files = s.filter(f -> f.toString().endsWith(".json")).sorted().toList();
        }
        assertFalse(files.isEmpty(), "no vector files found");
        return files.stream().map(f -> DynamicTest.dynamicTest(f.getFileName().toString(), () -> run(f)));
    }

    private void run(Path file) throws IOException {
        JsonNode data = new ObjectMapper().readTree(file.toFile());
        String name = data.get("filter").asText();
        assertFalse(data.get("cases").isEmpty());
        for (JsonNode c : data.get("cases")) {
            Object filter = make(name, c.get("params"));
            // The second pass checks that reset() restores the initial state.
            for (String pass : List.of("fresh", "after reset")) {
                JsonNode input = c.get("input");
                JsonNode output = c.get("output");
                assertEquals(input.size(), output.size());
                for (int i = 0; i < input.size(); i++) {
                    String what = c.get("name").asText() + " #" + i + " (" + pass + ")";
                    JsonNode x = input.get(i).get("x");
                    long t = input.get(i).get("t").asLong();
                    JsonNode want = output.get(i);
                    switch (filter) {
                        case FixedFilter fx -> assertEquals(want.get("y").asInt(), fx.update(x.asInt(), t), what);
                        case RateChanger rc -> {
                            var got = rc.update(x.isNull() ? Double.NaN : x.asDouble(), t);
                            assertEquals(want.size(), got.size(), what);
                            for (int k = 0; k < got.size(); k++) {
                                assertEquals(want.get(k).get("t").asLong(), got.get(k).tMs(), what);
                                close(got.get(k).y(), want.get(k).get("y"), what);
                            }
                        }
                        case Filter fl -> {
                            close(fl.update(x.isNull() ? Double.NaN : x.asDouble(), t), want.get("y"), what);
                            if (want.has("suspect") && !x.isNull()) assertEquals(want.get("suspect").asBoolean(), fl.suspect(), what);
                            if (fl instanceof Stats s && want.has("count")) {
                                assertEquals(want.get("count").asLong(), s.count(), what);
                                close(s.mean(), want.get("mean"), what + " mean");
                                close(s.variance(), want.get("variance"), what + " variance");
                                if (s.count() == 0) {
                                    assertTrue(Double.isNaN(s.min()) && Double.isNaN(s.max()), what);
                                } else {
                                    close(s.min(), want.get("min"), what + " min");
                                    close(s.max(), want.get("max"), what + " max");
                                }
                            }
                        }
                        default -> fail("unknown filter type");
                    }
                }
                switch (filter) {
                    case FixedFilter fx -> fx.reset();
                    case RateChanger rc -> rc.reset();
                    case Filter fl -> fl.reset();
                    default -> fail("unknown filter type");
                }
            }
        }
    }
}
