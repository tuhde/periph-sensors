#!/usr/bin/env bash
# Build and run the C++ tests on the host.
#
#   cpp/tests/run.sh                      core tests and golden vectors, float64 and float32
#   PERIPH_DIR=~/Periph cpp/tests/run.sh  additionally the adapters against the periph drivers
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
cpp="$(dirname "$here")"
build="${BUILD_DIR:-$cpp/build}"
CXX="${CXX:-g++}"
flags=(-std=c++14 -O1 -Wall -Wextra -I"$cpp/src")
mkdir -p "$build"

python3 "$here/gen_vectors.py" "$cpp/../testvectors/filters" "$build/vectors.h"

echo "== core, float64"
"$CXX" "${flags[@]}" -I"$build" "$here/test_core.cpp" -o "$build/test_core"
"$build/test_core"

echo "== core, float32"
"$CXX" "${flags[@]}" -DPERIPH_SENSORS_FLOAT32 -I"$build" "$here/test_core.cpp" -o "$build/test_core_f32"
"$build/test_core_f32"

example() {  # name [extra compiler flags...]
    local name="$1"
    shift
    "$CXX" "${flags[@]}" -Werror "$@" "$cpp/examples/$name.cpp" -o "$build/$name"
    "$build/$name" > /dev/null
    echo "ok   $name"
}

echo "== examples"
example minimal

if [ -z "${PERIPH_DIR:-}" ]; then
    echo "== adapters: skipped (set PERIPH_DIR to a checkout of github.com/tuhde/Periph)"
    exit 0
fi

echo "== adapters, against $PERIPH_DIR"
periph="$PERIPH_DIR/cpp/src"
example complete -isystem "$periph"
example demo -isystem "$periph"
rm -rf "$build/periph"
mkdir -p "$build/periph"
for category in accelerometer environmental gas gyroscope humidity imu light magnetometer power pressure temperature tof; do
    for file in "$periph/chips/$category"/*.cpp; do
        printf '%s\0' "$file"
    done
done | xargs -0 -P "$(nproc)" -I{} sh -c \
    '"$1" -std=c++14 -w -DNDEBUG -include "$2" -I"$3" -c "$4" -o "$5/$(basename "$4" .cpp).o"' \
    sh "$CXX" "$here/no_abort.h" "$periph" {} "$build/periph"
"$CXX" -std=c++14 -Wall -I"$cpp/src" -I"$periph" "$here/test_periph.cpp" "$build/periph"/*.o -o "$build/test_periph"
"$build/test_periph"
