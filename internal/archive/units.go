package archive

import "github.com/runlevel-six/stormkeep/internal/units"

// weewx's three unit systems, as stored in the usUnits column.
const (
	US       = 1  // °F, mph, inHg, inches
	Metric   = 16 // °C, km/h, mbar, cm
	MetricWX = 17 // °C, m/s, mbar, mm
)

// unitSystem converts from one weewx unit system to °C, m/s, hPa and mm.
type unitSystem int64

func (u unitSystem) temp(v float64) float64 {
	if u == US {
		return units.FahrenheitToCelsius(v)
	}
	return v
}

func (u unitSystem) speed(v float64) float64 {
	switch u {
	case US:
		return units.MphToMS(v)
	case Metric:
		return units.KmhToMS(v)
	}
	return v
}

func (u unitSystem) press(v float64) float64 {
	if u == US {
		return units.InHgToHPa(v)
	}
	return v
}

func (u unitSystem) rain(v float64) float64 {
	switch u {
	case US:
		return units.InchesToMM(v)
	case Metric:
		return units.CMToMM(v)
	}
	return v
}
