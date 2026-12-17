#!/bin/sh
# Builds the library and runs one example, or all three: examples/run.sh [Minimal|Complete|Demo]
# PERIPH_VERSION selects the periph release (default: the one in pom.xml).
set -eu
cd "$(dirname "$0")/.."
opts="${PERIPH_VERSION:+-Dperiph.version=$PERIPH_VERSION}"
mvn -B -q $opts compile dependency:build-classpath -Dmdep.outputFile=target/examples.classpath
cp="target/classes:$(cat target/examples.classpath)"
for name in ${1:-Minimal Complete Demo}; do
    echo "== $name"
    java -cp "$cp" "examples/$name.java"
done
