package archive

import "github.com/runlevel-six/stormkeep/internal/units"

// weewx's three unit systems, as stored in the usUnits column.
const (
	US       = 1  // °F, mph, inHg, inches
	Metric   = 16 // °C, km/h, mbar, cm
	MetricWX = 17 // °C, m/s, mbar, mm
)

// weewxUnits converts from one weewx unit system to °C, m/s, hPa and mm,
// delegating the arithmetic to package units.
type weewxUnits int64

func (u weewxUnits) temp(v float64) float64 {
	if u == US {
		return units.FToC(v)
	}
	return v
}

func (u weewxUnits) speed(v float64) float64 {
	switch u {
	case US:
		return units.MPHToMPS(v)
	case Metric:
		return units.KMHToMPS(v)
	}
	return v
}

func (u weewxUnits) press(v float64) float64 {
	if u == US {
		return units.InHgToHPa(v)
	}
	return v
}

func (u weewxUnits) rain(v float64) float64 {
	switch u {
	case US:
		return units.InchesToMM(v)
	case Metric:
		return units.CMToMM(v)
	}
	return v
}
