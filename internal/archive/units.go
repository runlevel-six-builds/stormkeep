package archive

import "github.com/runlevel-six/stormkeep/internal/units"

// weewx's three unit systems, as stored in the usUnits column.
const (
	US       = 1  // °F, mph, inHg, inches
	Metric   = 16 // °C, km/h, mbar, cm
	MetricWX = 17 // °C, m/s, mbar, mm
)

// unitSys converts from one weewx unit system to °C, m/s, hPa and mm.
type unitSys int64

func (u unitSys) temp(v float64) float64 {
	if u == US {
		return units.FToC(v)
	}
	return v
}

func (u unitSys) speed(v float64) float64 {
	switch u {
	case US:
		return units.MPHToMS(v)
	case Metric:
		return units.KMHToMS(v)
	}
	return v
}

func (u unitSys) press(v float64) float64 {
	if u == US {
		return units.InHgToHPa(v)
	}
	return v
}

func (u unitSys) rain(v float64) float64 {
	switch u {
	case US:
		return units.InchesToMM(v)
	case Metric:
		return units.CMToMM(v)
	}
	return v
}
