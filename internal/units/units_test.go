package units

import (
	"math"
	"testing"
)

func TestConversions(t *testing.T) {
	tests := []struct {
		name     string
		fn       func(float64) float64
		in, want float64
	}{
		{"FahrenheitToCelsius freezing", FahrenheitToCelsius, 32, 0},
		{"FahrenheitToCelsius boiling", FahrenheitToCelsius, 212, 100},
		{"FahrenheitToCelsius -40", FahrenheitToCelsius, -40, -40},
		{"CelsiusToFahrenheit freezing", CelsiusToFahrenheit, 0, 32},
		{"CelsiusToFahrenheit boiling", CelsiusToFahrenheit, 100, 212},
		{"CelsiusToFahrenheit -40", CelsiusToFahrenheit, -40, -40},
		{"MphToMS", MphToMS, 10, 4.4704},
		{"MSToMph", MSToMph, 4.4704, 10},
		{"KmhToMS", KmhToMS, 36, 10},
		{"InHgToHPa", InHgToHPa, 29.92, 1013.21},
		{"InchesToMM", InchesToMM, 1, 25.4},
		{"CMToMM", CMToMM, 2.5, 25},
	}
	for _, tt := range tests {
		if got := tt.fn(tt.in); math.Abs(got-tt.want) > 0.01 {
			t.Errorf("%s(%v) = %v, want %v", tt.name, tt.in, got, tt.want)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	for _, v := range []float64{-30, 0, 12.5, 40} {
		if got := FahrenheitToCelsius(CelsiusToFahrenheit(v)); math.Abs(got-v) > 1e-9 {
			t.Errorf("temperature round trip of %v = %v", v, got)
		}
		if got := MSToMph(MphToMS(v)); math.Abs(got-v) > 1e-9 {
			t.Errorf("speed round trip of %v = %v", v, got)
		}
	}
}
