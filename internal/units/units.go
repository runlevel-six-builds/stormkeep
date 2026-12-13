// Package units converts weather quantities between unit systems. Stormkeep
// works internally in °C, m/s, hPa and mm; these functions convert to and from
// the US customary and other metric units that stations and archives use.
package units

// FahrenheitToCelsius converts a temperature in °F to °C.
func FahrenheitToCelsius(f float64) float64 { return (f - 32) * 5 / 9 }

// CelsiusToFahrenheit converts a temperature in °C to °F.
func CelsiusToFahrenheit(c float64) float64 { return c*9/5 + 32 }

// MphToMS converts a speed in miles per hour to metres per second.
func MphToMS(mph float64) float64 { return mph * 0.44704 }

// MSToMph converts a speed in metres per second to miles per hour.
func MSToMph(ms float64) float64 { return ms * 2.2369362920544 }

// KmhToMS converts a speed in kilometres per hour to metres per second.
func KmhToMS(kmh float64) float64 { return kmh / 3.6 }

// InHgToHPa converts a pressure in inches of mercury to hectopascals (mbar).
func InHgToHPa(inHg float64) float64 { return inHg * 33.8638866667 }

// InchesToMM converts a length (such as rainfall) in inches to millimetres.
func InchesToMM(in float64) float64 { return in * 25.4 }

// CMToMM converts a length (such as rainfall) in centimetres to millimetres.
func CMToMM(cm float64) float64 { return cm * 10 }
