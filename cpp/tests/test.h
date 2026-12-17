// Minimal test harness: TEST(name) { CHECK(...); }
#pragma once
#include <stdio.h>
#include <functional>
#include <string>
#include <vector>

struct TestCase {
    const char* name;
    void (*fn)();
};
inline std::vector<TestCase>& tests() {
    static std::vector<TestCase> t;
    return t;
}
inline int& failures() {
    static int n = 0;
    return n;
}
struct Register {
    Register(const char* name, void (*fn)()) { tests().push_back({name, fn}); }
};
#define TEST(name)                               \
    static void name();                          \
    static Register register_##name(#name, name); \
    static void name()
#define CHECK(cond)                                                    \
    do {                                                               \
        if (!(cond)) {                                                 \
            printf("  %s:%d: CHECK failed: %s\n", __FILE__, __LINE__, #cond); \
            failures()++;                                              \
        }                                                              \
    } while (0)
#define CHECK_THROWS(expr)                                                    \
    do {                                                                      \
        bool threw_ = false;                                                  \
        try {                                                                 \
            expr;                                                             \
        } catch (const std::invalid_argument&) {                              \
            threw_ = true;                                                    \
        }                                                                     \
        if (!threw_) {                                                        \
            printf("  %s:%d: expected a throw: %s\n", __FILE__, __LINE__, #expr); \
            failures()++;                                                     \
        }                                                                     \
    } while (0)

inline int run_tests() {
    int failed = 0;
    for (auto& t : tests()) {
        int before = failures();
        t.fn();
        bool ok = failures() == before;
        failed += !ok;
        printf("%s %s\n", ok ? "ok  " : "FAIL", t.name);
    }
    printf("%zu tests, %d failed\n", tests().size(), failed);
    return failed ? 1 : 0;
}
