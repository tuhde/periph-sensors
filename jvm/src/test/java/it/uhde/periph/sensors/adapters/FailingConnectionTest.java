package it.uhde.periph.sensors.adapters;

import static org.junit.jupiter.api.Assertions.*;

import it.uhde.periph.sensors.Quality;
import it.uhde.periph.sensors.Reading;
import it.uhde.periph.sensors.Sensor;
import java.io.IOException;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.lang.reflect.Modifier;
import java.lang.reflect.Proxy;
import java.net.URISyntaxException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.time.Duration;
import java.util.Arrays;
import java.util.Comparator;
import java.util.List;
import java.util.stream.Stream;
import org.junit.jupiter.api.DynamicTest;
import org.junit.jupiter.api.TestFactory;

/**
 * Constructs every source on the real periph driver and a connection that fails every
 * transfer. Construction must either throw or give a source that reports only errors.
 */
class FailingConnectionTest {
    private static Object failing(Class<?> type) {
        return Proxy.newProxyInstance(type.getClassLoader(), new Class<?>[]{type}, (proxy, method, args) -> {
            if (Arrays.asList(method.getExceptionTypes()).contains(IOException.class)) {
                throw new IOException("no chip");
            }
            Class<?> r = method.getReturnType();
            if (r == boolean.class) return false;
            if (r == int.class) return method.getName().equals("regBytes") ? 1 : 0;
            return null;
        });
    }

    @TestFactory
    Stream<DynamicTest> everySource() throws IOException, URISyntaxException {
        Path classes = Path.of(ChipSource.class.getProtectionDomain().getCodeSource().getLocation().toURI());
        List<String> names;
        try (Stream<Path> files = Files.walk(classes.resolve("it/uhde/periph/sensors/adapters"))) {
            names = files.map(classes::relativize).map(Path::toString)
                    .filter(f -> f.endsWith("Source.class") && !f.contains("$") && !f.endsWith("ChipSource.class"))
                    .map(f -> f.replace(".class", "").replace('/', '.')).sorted().toList();
        }
        assertEquals(97, names.size(), "number of adapter classes");
        return names.stream().map(n -> DynamicTest.dynamicTest(n.substring(n.lastIndexOf('.') + 1), () -> run(n)));
    }

    private void run(String name) throws Exception {
        Method create = Arrays.stream(Class.forName(name).getMethods())
                .filter(m -> m.getName().equals("create") && Modifier.isStatic(m.getModifiers()))
                .filter(m -> Arrays.stream(m.getParameterTypes()).allMatch(t -> t.isInterface() || t == double.class))
                .min(Comparator.comparingInt(Method::getParameterCount))
                .orElseThrow(() -> new AssertionError(name + " has no create()"));
        Object[] args = Arrays.stream(create.getParameterTypes())
                .map(t -> t == double.class ? (Object) 1.0 : failing(t)).toArray();
        assertTimeoutPreemptively(Duration.ofSeconds(60), () -> {
            Sensor source;
            try {
                source = (Sensor) create.invoke(null, args);
            } catch (InvocationTargetException e) {
                assertInstanceOf(IOException.class, e.getCause());
                return;
            }
            List<Reading> readings = source.read();
            assertFalse(readings.isEmpty());
            for (Reading r : readings) assertEquals(Quality.ERROR, r.quality(), r.toString());
        });
    }
}
