package units

import (
	"math"
	"testing"
)

func TestConversions(t *testing.T) {
	cases := []struct {
		name    string
		fn      func(float64) float64
		in, out float64
	}{
		{"FToC freezing", FToC, 32, 0},
		{"FToC boiling", FToC, 212, 100},
		{"FToC -40", FToC, -40, -40},
		{"CToF freezing", CToF, 0, 32},
		{"CToF boiling", CToF, 100, 212},
		{"CToF -40", CToF, -40, -40},
		{"MPHToMS", MPHToMS, 1, 0.44704},
		{"MPHToMS 10", MPHToMS, 10, 4.4704},
		{"MSToMPH", MSToMPH, 1, 2.2369362920544},
		{"MSToMPH round trip", MSToMPH, 0.44704, 1},
		{"KMHToMS", KMHToMS, 36, 10},
		{"InHgToHPa", InHgToHPa, 1, 33.8638866667},
		{"InHgToHPa standard", InHgToHPa, 29.92, 1013.21},
		{"InchesToMM", InchesToMM, 1, 25.4},
		{"InchesToMM 0.01", InchesToMM, 0.01, 0.254},
		{"CMToMM", CMToMM, 1.5, 15},
	}
	for _, c := range cases {
		if got := c.fn(c.in); math.Abs(got-c.out) > 0.01 {
			t.Errorf("%s(%v) = %v, want %v", c.name, c.in, got, c.out)
		}
	}
}

func TestNaN(t *testing.T) {
	for _, fn := range []func(float64) float64{FToC, CToF, MPHToMS, MSToMPH, KMHToMS, InHgToHPa, InchesToMM, CMToMM} {
		if !math.IsNaN(fn(math.NaN())) {
			t.Error("NaN in should give NaN out")
		}
	}
}
