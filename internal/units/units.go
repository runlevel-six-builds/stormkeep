// Package units converts weather measurements between the unit systems in
// use: US customary (°F, mph, inHg, inches), weewx metric (km/h, cm) and the
// SI-flavoured units stormkeep works in (°C, m/s, hPa, mm).
package units

// Conversion factors.
const (
	msPerMPH   = 0.44704         // m/s in one mile per hour (exact)
	mphPerMS   = 2.2369362920544 // miles per hour in one m/s
	kmhPerMS   = 3.6             // km/h in one m/s (exact)
	hPaPerInHg = 33.8638866667   // hPa in one inch of mercury
	mmPerInch  = 25.4            // mm in one inch (exact)
	mmPerCM    = 10              // mm in one cm (exact)
)

// FToC converts a temperature in degrees Fahrenheit to degrees Celsius.
func FToC(f float64) float64 { return (f - 32) * 5 / 9 }

// CToF converts a temperature in degrees Celsius to degrees Fahrenheit.
func CToF(c float64) float64 { return c*9/5 + 32 }

// MPHToMS converts a speed in miles per hour to meters per second.
func MPHToMS(mph float64) float64 { return mph * msPerMPH }

// MSToMPH converts a speed in meters per second to miles per hour.
func MSToMPH(ms float64) float64 { return ms * mphPerMS }

// KMHToMS converts a speed in kilometers per hour to meters per second.
func KMHToMS(kmh float64) float64 { return kmh / kmhPerMS }

// InHgToHPa converts a pressure in inches of mercury to hectopascals
// (equivalently, millibars).
func InHgToHPa(inHg float64) float64 { return inHg * hPaPerInHg }

// InchesToMM converts a length (such as a rain amount) in inches to
// millimeters.
func InchesToMM(in float64) float64 { return in * mmPerInch }

// CMToMM converts a length (such as a rain amount) in centimeters to
// millimeters.
func CMToMM(cm float64) float64 { return cm * mmPerCM }
