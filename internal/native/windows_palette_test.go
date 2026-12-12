package native

import (
	"image/color"
	"testing"

	"github.com/clemilsonazevedo/look-news/go-tray/internal/testutil"
)

func TestWindowsSemanticPaletteProvidesLightAndDarkTokens(t *testing.T) {
	accent := color.NRGBA{R: 0x20, G: 0x60, B: 0xA0, A: 0xFF}
	for _, test := range []struct {
		name       string
		dark       bool
		background color.NRGBA
		control    color.NRGBA
		foreground color.NRGBA
	}{
		{
			name:       "light",
			background: color.NRGBA{R: 0xF3, G: 0xF3, B: 0xF3, A: 0xFF},
			control:    color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF},
			foreground: color.NRGBA{R: 0x1A, G: 0x1A, B: 0x1A, A: 0xFF},
		},
		{
			name:       "dark",
			dark:       true,
			background: color.NRGBA{R: 0x20, G: 0x20, B: 0x20, A: 0xFF},
			control:    color.NRGBA{R: 0x2C, G: 0x2C, B: 0x2C, A: 0xFF},
			foreground: color.NRGBA{R: 0xF3, G: 0xF3, B: 0xF3, A: 0xFF},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			palette := windowsSemanticPalette(test.dark, accent)
			if palette.Background == nil || palette.ControlBackground == nil || palette.Foreground == nil || palette.Selection == nil {
				t.Fatal("required semantic palette colors are missing")
			}
			if got := color.NRGBAModel.Convert(palette.Background).(color.NRGBA); got != test.background {
				t.Errorf("background = %v, want %v", got, test.background)
			}
			if got := color.NRGBAModel.Convert(palette.ControlBackground).(color.NRGBA); got != test.control {
				t.Errorf("control background = %v, want %v", got, test.control)
			}
			if got := color.NRGBAModel.Convert(palette.Foreground).(color.NRGBA); got != test.foreground {
				t.Errorf("foreground = %v, want %v", got, test.foreground)
			}
			if got := color.NRGBAModel.Convert(palette.Selection).(color.NRGBA); got != accent {
				t.Errorf("selection = %v, want system accent %v", got, accent)
			}
			for role, value := range map[string]color.Color{
				"secondary foreground": palette.SecondaryForeground,
				"tertiary foreground":  palette.TertiaryForeground,
				"disabled":             palette.Disabled,
				"separator":            palette.Separator,
				"success":              palette.Success,
				"warning":              palette.Warning,
				"error":                palette.Error,
			} {
				if value == nil {
					t.Errorf("%s semantic color is nil", role)
				}
			}
		})
	}
}

func TestWindowsSemanticPaletteTextContrast(t *testing.T) {
	for _, dark := range []bool{false, true} {
		palette := windowsSemanticPalette(dark, nil)
		background := color.NRGBAModel.Convert(palette.Background).(color.NRGBA)
		for role, value := range map[string]color.Color{
			"foreground":           palette.Foreground,
			"secondary foreground": palette.SecondaryForeground,
			"tertiary foreground":  palette.TertiaryForeground,
		} {
			foreground := color.NRGBAModel.Convert(value).(color.NRGBA)
			if ratio := testutil.ContrastRatio(foreground, background); ratio < 4.5 {
				t.Errorf("dark=%v %s contrast = %.2f:1, want at least 4.5:1", dark, role, ratio)
			}
		}
	}
}

func TestWindowsSemanticPaletteUsesAFluentAccentFallback(t *testing.T) {
	palette := windowsSemanticPalette(false, nil)
	if palette.Selection == nil {
		t.Fatal("fallback selection color is missing")
	}
	if got, want := color.NRGBAModel.Convert(palette.Selection).(color.NRGBA), (color.NRGBA{R: 0x00, G: 0x78, B: 0xD4, A: 0xFF}); got != want {
		t.Errorf("fallback selection = %v, want %v", got, want)
	}
}

func TestWindowsSemanticPalettePreservesBlackSystemAccent(t *testing.T) {
	palette := windowsSemanticPalette(false, windowsAccentColor(0))
	if got, want := color.NRGBAModel.Convert(palette.Selection).(color.NRGBA), (color.NRGBA{A: 0xFF}); got != want {
		t.Errorf("black system accent = %v, want %v", got, want)
	}
}

func TestWindowsAccentColorDecodesCOLORREF(t *testing.T) {
	if got, want := windowsAccentColor(0x00332211), (color.NRGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xFF}); got != want {
		t.Errorf("COLORREF = %v, want %v", got, want)
	}
}
