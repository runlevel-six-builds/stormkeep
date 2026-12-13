package units

import (
	"math"
	"testing"
)

func near(got, want, tol float64) bool { return math.Abs(got-want) <= tol }

func TestConversions(t *testing.T) {
	const tol = 1e-9
	for _, c := range []struct {
		name     string
		fn       func(float64) float64
		in, want float64
	}{
		{"FToC freezing", FToC, 32, 0},
		{"FToC boiling", FToC, 212, 100},
		{"FToC crossover", FToC, -40, -40},
		{"FToC body", FToC, 98.6, 37},
		{"CToF freezing", CToF, 0, 32},
		{"CToF boiling", CToF, 100, 212},
		{"CToF crossover", CToF, -40, -40},
		{"CToF body", CToF, 37, 98.6},
		{"MPHToMPS zero", MPHToMPS, 0, 0},
		{"MPHToMPS 1", MPHToMPS, 1, 0.44704},
		{"MPHToMPS 60", MPHToMPS, 60, 26.8224},
		{"MPSToMPH zero", MPSToMPH, 0, 0},
		{"MPSToMPH 0.44704", MPSToMPH, 0.44704, 1},
		{"MPSToMPH 10", MPSToMPH, 10, 22.369362920544},
		{"KMHToMPS zero", KMHToMPS, 0, 0},
		{"KMHToMPS 3.6", KMHToMPS, 3.6, 1},
		{"KMHToMPS 36", KMHToMPS, 36, 10},
		{"InHgToHPa 1", InHgToHPa, 1, 33.8638866667},
		{"InHgToHPa standard", InHgToHPa, 29.92, 1013.207489067664}, // ≈ 1013.2 hPa
		{"InchesToMM 1", InchesToMM, 1, 25.4},
		{"InchesToMM 0.01", InchesToMM, 0.01, 0.254},
		{"CMToMM 1", CMToMM, 1, 10},
		{"CMToMM 2.5", CMToMM, 2.5, 25},
	} {
		if got := c.fn(c.in); !near(got, c.want, tol) {
			t.Errorf("%s: f(%v) = %v, want %v", c.name, c.in, got, c.want)
		}
	}
}

func TestRoundTrips(t *testing.T) {
	for _, v := range []float64{-40, -12.5, 0, 0.1, 21.3, 37, 100} {
		if got := FToC(CToF(v)); !near(got, v, 1e-12) {
			t.Errorf("FToC(CToF(%v)) = %v", v, got)
		}
		if got := MPHToMPS(MPSToMPH(v)); !near(got, v, 1e-12) {
			t.Errorf("MPHToMPS(MPSToMPH(%v)) = %v", v, got)
		}
	}
}

func TestNaN(t *testing.T) {
	for name, fn := range map[string]func(float64) float64{
		"FToC": FToC, "CToF": CToF, "MPHToMPS": MPHToMPS, "MPSToMPH": MPSToMPH,
		"KMHToMPS": KMHToMPS, "InHgToHPa": InHgToHPa, "InchesToMM": InchesToMM, "CMToMM": CMToMM,
	} {
		if got := fn(math.NaN()); !math.IsNaN(got) {
			t.Errorf("%s(NaN) = %v, want NaN", name, got)
		}
	}
}
