package testutil

import (
	"image/color"
	"math"
)

// ContrastRatio returns the WCAG relative contrast ratio for two opaque colors.
func ContrastRatio(first, second color.NRGBA) float64 {
	firstLuminance := relativeLuminance(first)
	secondLuminance := relativeLuminance(second)
	if firstLuminance < secondLuminance {
		firstLuminance, secondLuminance = secondLuminance, firstLuminance
	}
	return (firstLuminance + 0.05) / (secondLuminance + 0.05)
}

func relativeLuminance(value color.NRGBA) float64 {
	linear := func(channel uint8) float64 {
		component := float64(channel) / 0xFF
		if component <= 0.04045 {
			return component / 12.92
		}
		return math.Pow((component+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(value.R) + 0.7152*linear(value.G) + 0.0722*linear(value.B)
}
