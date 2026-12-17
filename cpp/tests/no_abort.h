// Force-included when compiling periph drivers for test_periph: many constructors call abort()
// if the chip does not answer, which would end the dead-bus tests before they start.
#pragma once
#include <assert.h>
#include <stdlib.h>
#include <cstdlib>
inline void periph_test_abort() {}
#define abort() periph_test_abort()
