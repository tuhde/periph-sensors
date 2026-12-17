package full

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	sensors "github.com/tuhde/periph-sensors/go"
)

type vectorFile struct {
	Filter string
	Cases  []struct {
		Name   string
		Params map[string]float64
		Input  []struct {
			T int64
			X *float64
		}
		Output []json.RawMessage
	}
}

type vectorOut struct {
	Y, Mean, Variance, Min, Max *float64
	Count                       *uint64
	Suspect                     bool
}

func number(p *float64) float64 {
	if p == nil {
		return math.NaN()
	}
	return *p
}

func check(t *testing.T, got Float, want *float64, what string) {
	t.Helper()
	g, w := float64(got), number(want)
	if math.IsNaN(w) {
		if !math.IsNaN(g) {
			t.Fatalf("%s: got %v, want NaN", what, g)
		}
		return
	}
	if !(math.Abs(g-w) <= math.Max(tolerance, tolerance*math.Abs(w))) {
		t.Fatalf("%s: got %v, want %v", what, g, w)
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestGoldenVectors(t *testing.T) {
	files := must(filepath.Glob("../../testvectors/filters/*.json"))
	if len(files) == 0 {
		t.Fatal("no vector files")
	}
	for _, path := range files {
		var doc vectorFile
		if err := json.Unmarshal(must(os.ReadFile(path)), &doc); err != nil {
			t.Fatal(path, err)
		}
		for _, c := range doc.Cases {
			t.Run(doc.Filter+"/"+c.Name, func(t *testing.T) {
				if len(c.Input) != len(c.Output) {
					t.Fatal("input and output lengths differ")
				}
				p := func(k string) Float { return Float(c.Params[k]) }
				pOr := func(k string, d Float) Float {
					if v, ok := c.Params[k]; ok {
						return Float(v)
					}
					return d
				}
				n := func(k string) int { return int(c.Params[k]) }
				var f sensors.Filter
				var rate RateChanger
				var fixed FixedFilter
				switch doc.Filter {
				case "ema":
					f = must(sensors.NewEma(p("alpha")))
				case "median":
					f = must(sensors.NewMedian(n("n")))
				case "mean":
					f = must(NewMean(n("n")))
				case "trimmed_mean":
					f = must(NewTrimmedMean(n("n"), n("k")))
				case "hampel":
					f = must(NewHampelWith(n("n"), pOr("n_sigma", 3), pOr("min_sigma", 0)))
				case "rate_limiter":
					f = must(NewRateLimiter(p("max_rate")))
				case "deadband":
					f = must(NewDeadband(p("width")))
				case "hysteresis":
					f = must(NewHysteresis(p("low"), p("high")))
				case "stats":
					f = NewStats()
				case "trend":
					f = must(NewTrend(n("n")))
				case "decimate":
					rate = must(NewDecimate(n("m")))
				case "resample":
					rate = must(NewResample(int64(n("period_ms"))))
				case "ema_fixed":
					fixed = must(NewEmaFixed(int32(n("alpha_q15"))))
				case "mean_fixed":
					fixed = must(NewMeanFixed(n("n")))
				case "median_fixed":
					fixed = must(NewMedianFixed(n("n")))
				case "rate_limiter_fixed":
					fixed = must(NewRateLimiterFixed(int32(n("max_rate"))))
				case "deadband_fixed":
					fixed = must(NewDeadbandFixed(int32(n("width"))))
				default:
					t.Fatalf("filter not implemented: %s", doc.Filter)
				}
				for i, in := range c.Input {
					what := fmt.Sprintf("sample %d", i)
					x := Float(number(in.X))
					if rate != nil {
						var want []struct {
							T int64
							Y *float64
						}
						if err := json.Unmarshal(c.Output[i], &want); err != nil {
							t.Fatal(err)
						}
						rate.Feed(x, in.T, sensors.OK)
						k := 0
						for s, ok := rate.Next(); ok; s, ok = rate.Next() {
							if k >= len(want) || s.TMs != want[k].T {
								t.Fatalf("%s: unexpected output %+v", what, s)
							}
							check(t, s.X, want[k].Y, what)
							k++
						}
						if k != len(want) {
							t.Fatalf("%s: %d outputs, want %d", what, k, len(want))
						}
						continue
					}
					var want vectorOut
					if err := json.Unmarshal(c.Output[i], &want); err != nil {
						t.Fatal(err)
					}
					if fixed != nil {
						if got := fixed.Update(int32(number(in.X)), in.T); got != int32(number(want.Y)) {
							t.Fatalf("%s: got %d, want %v", what, got, number(want.Y))
						}
						continue
					}
					y := f.Update(x, in.T)
					check(t, y, want.Y, what)
					if y == y && f.Suspect() != want.Suspect {
						t.Fatalf("%s: suspect = %v", what, f.Suspect())
					}
					if s, ok := f.(*Stats); ok && want.Count != nil {
						if s.Count() != *want.Count {
							t.Fatalf("%s: count = %d", what, s.Count())
						}
						check(t, s.Mean(), want.Mean, what)
						check(t, s.Variance(), want.Variance, what)
						check(t, s.Min(), want.Min, what)
						check(t, s.Max(), want.Max, what)
					}
				}
			})
		}
	}
}
