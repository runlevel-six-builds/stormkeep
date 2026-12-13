// Package units converts weather quantities between US customary and metric
// units. Stormkeep works in °C, m/s, hPa and mm internally; these functions
// bring other units into that system and, where a formula is defined in US
// units (such as the NWS heat index), back out of it.
package units

// Exact conversion factors, by definition unless noted.
const (
	mpsPerMPH  = 0.44704         // 1 mph = 1609.344 m / 3600 s
	mphPerMPS  = 2.2369362920544 // 1 / 0.44704, to 14 significant figures
	kmhPerMPS  = 3.6             // 1 m/s = 3.6 km/h
	hPaPerInHg = 33.8638866667   // conventional inch of mercury, at 0 °C (rounded)
	mmPerInch  = 25.4
	mmPerCM    = 10
)

// FToC converts a temperature in degrees Fahrenheit to degrees Celsius.
func FToC(f float64) float64 { return (f - 32) * 5 / 9 }

// CToF converts a temperature in degrees Celsius to degrees Fahrenheit.
func CToF(c float64) float64 { return c*9/5 + 32 }

// MPHToMPS converts a speed in miles per hour to meters per second.
func MPHToMPS(mph float64) float64 { return mph * mpsPerMPH }

// MPSToMPH converts a speed in meters per second to miles per hour.
func MPSToMPH(mps float64) float64 { return mps * mphPerMPS }

// KMHToMPS converts a speed in kilometers per hour to meters per second.
func KMHToMPS(kmh float64) float64 { return kmh / kmhPerMPS }

// InHgToHPa converts a pressure in inches of mercury to hectopascals
// (equivalently, millibars).
func InHgToHPa(inHg float64) float64 { return inHg * hPaPerInHg }

// InchesToMM converts a length, such as a rain amount, in inches to
// millimeters.
func InchesToMM(in float64) float64 { return in * mmPerInch }

// CMToMM converts a length, such as a rain amount, in centimeters to
// millimeters.
func CMToMM(cm float64) float64 { return cm * mmPerCM }
