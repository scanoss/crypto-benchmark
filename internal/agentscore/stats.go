package agentscore

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
)

// Ratio is a count over a count. A zero denominator is n/a, never 0.
type Ratio struct{ Num, Den int }

// Value is the ratio, and false when the denominator is zero.
func (r Ratio) Value() (float64, bool) {
	if r.Den == 0 {
		return 0, false
	}
	return float64(r.Num) / float64(r.Den), true
}

// MarshalJSON writes null for n/a.
func (r Ratio) MarshalJSON() ([]byte, error) {
	if v, ok := r.Value(); ok {
		return json.Marshal(v)
	}
	return []byte("null"), nil
}

// Dist is the median and range of a list of values.
type Dist struct {
	N                int
	Median, Min, Max float64
}

// NewDist summarizes vs; the median of an even count is the mean of the two
// middle values. N is 0 for no values.
func NewDist(vs []float64) Dist {
	if len(vs) == 0 {
		return Dist{}
	}
	s := slices.Clone(vs)
	slices.Sort(s)
	d := Dist{N: len(s), Min: s[0], Max: s[len(s)-1]}
	if n := len(s); n%2 == 1 {
		d.Median = s[n/2]
	} else {
		d.Median = (s[n/2-1] + s[n/2]) / 2
	}
	return d
}

func (d Dist) ok() bool { return d.N > 0 }

func fmtF(v float64, dec int) string { return fmt.Sprintf("%.*f", dec, v) }

func fmtRatio(r Ratio) string {
	if v, ok := r.Value(); ok {
		return fmtF(v, 3)
	}
	return "n/a"
}

// fmtDist prints "median [min, max]" or n/a.
func fmtDist(d Dist, dec int) string {
	if !d.ok() {
		return "n/a"
	}
	return fmt.Sprintf("%s [%s, %s]", fmtF(d.Median, dec), fmtF(d.Min, dec), fmtF(d.Max, dec))
}

// fmtDelta prints a signed difference, n/a when either side is.
func fmtDelta(a, b float64, okA, okB bool, dec int) string {
	if !okA || !okB {
		return "n/a"
	}
	return fmt.Sprintf("%+.*f", dec, b-a)
}

func approxEqual(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
