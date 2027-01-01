//go:build darwin

package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/native"
)

func TestThemeRendersWithMacOSSystemFontResources(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	for name, style := range map[string]fyne.TextStyle{
		"regular":     {},
		"bold":        {Bold: true},
		"italic":      {Italic: true},
		"bold italic": {Bold: true, Italic: true},
		"monospaced":  {Monospace: true},
	} {
		t.Run(
			name, func(t *testing.T) {
				resource := native.SystemFontResource(style)
				if resource == nil {
					if style.Monospace {
						if got, want := NewTheme().Font(style).Name(), theme.DefaultTheme().Font(style).Name(); got != want {
							t.Errorf("monospaced fallback font = %q, want Fyne default %q", got, want)
						}
						return
					}
					t.Fatal("macOS system font resource is nil")
				}
				if got := NewTheme().Font(style).Name(); got != resource.Name() {
					t.Fatalf("theme font = %q, want macOS system resource %q", got, resource.Name())
				}

				textColor := color.NRGBA{R: 220, G: 25, B: 35, A: 255}
				text := canvas.NewText("System Font · Look News", textColor)
				text.TextStyle = style
				window := test.NewTempWindow(t, text)
				window.Resize(fyne.NewSize(240, 40))
				window.Show()
				rendered := window.Canvas().Capture()
				foundText := false
				for y := rendered.Bounds().Min.Y; y < rendered.Bounds().Max.Y && !foundText; y++ {
					for x := rendered.Bounds().Min.X; x < rendered.Bounds().Max.X; x++ {
						pixel := color.NRGBAModel.Convert(rendered.At(x, y)).(color.NRGBA)
						if int(pixel.R) > int(pixel.G)+25 && int(pixel.R) > int(pixel.B)+25 {
							foundText = true
							break
						}
					}
				}
				if !foundText {
					t.Fatal("rendered image contains no visible system-font text")
				}
			},
		)
	}
}
