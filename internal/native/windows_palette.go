package native

import "image/color"

func windowsAccentColor(value uintptr) color.NRGBA {
	return color.NRGBA{R: uint8(value), G: uint8(value >> 8), B: uint8(value >> 16), A: 0xFF}
}

func windowsSemanticPalette(dark bool, accent color.Color) SemanticPalette {
	if accent == nil {
		accent = color.NRGBA{R: 0x00, G: 0x78, B: 0xD4, A: 0xFF}
	}
	if dark {
		return SemanticPalette{
			Background:          color.NRGBA{R: 0x20, G: 0x20, B: 0x20, A: 0xFF},
			ControlBackground:   color.NRGBA{R: 0x2C, G: 0x2C, B: 0x2C, A: 0xFF},
			Foreground:          color.NRGBA{R: 0xF3, G: 0xF3, B: 0xF3, A: 0xFF},
			SecondaryForeground: color.NRGBA{R: 0xC7, G: 0xC7, B: 0xC7, A: 0xFF},
			TertiaryForeground:  color.NRGBA{R: 0x9B, G: 0x9B, B: 0x9B, A: 0xFF},
			Disabled:            color.NRGBA{R: 0x6B, G: 0x6B, B: 0x6B, A: 0xFF},
			Separator:           color.NRGBA{R: 0x41, G: 0x41, B: 0x41, A: 0xFF},
			Selection:           accent,
			Success:             color.NRGBA{R: 0x6C, G: 0xCB, B: 0x5F, A: 0xFF},
			Warning:             color.NRGBA{R: 0xFC, G: 0xE1, B: 0x00, A: 0xFF},
			Error:               color.NRGBA{R: 0xFF, G: 0x99, B: 0xA4, A: 0xFF},
		}
	}
	return SemanticPalette{
		Background:          color.NRGBA{R: 0xF3, G: 0xF3, B: 0xF3, A: 0xFF},
		ControlBackground:   color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF},
		Foreground:          color.NRGBA{R: 0x1A, G: 0x1A, B: 0x1A, A: 0xFF},
		SecondaryForeground: color.NRGBA{R: 0x5D, G: 0x5D, B: 0x5D, A: 0xFF},
		TertiaryForeground:  color.NRGBA{R: 0x6D, G: 0x6D, B: 0x6D, A: 0xFF},
		Disabled:            color.NRGBA{R: 0x9C, G: 0x9C, B: 0x9C, A: 0xFF},
		Separator:           color.NRGBA{R: 0xD1, G: 0xD1, B: 0xD1, A: 0xFF},
		Selection:           accent,
		Success:             color.NRGBA{R: 0x10, G: 0x7C, B: 0x10, A: 0xFF},
		Warning:             color.NRGBA{R: 0x8A, G: 0x4F, B: 0x00, A: 0xFF},
		Error:               color.NRGBA{R: 0xB4, G: 0x23, B: 0x18, A: 0xFF},
	}
}
