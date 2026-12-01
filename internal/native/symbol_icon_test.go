//go:build darwin

package native

import (
	"bytes"
	"image"
	_ "image/png"
	"testing"
)

func TestRenderSymbolPNGUsesAvailableSystemSymbols(t *testing.T) {
	for _, symbol := range []string{
		"arrow.clockwise",
		"plus",
		"gearshape",
		"arrow.up.right.square",
		"chevron.left",
		"xmark",
		"trash",
	} {
		t.Run(symbol, func(t *testing.T) {
			data, available := RenderSymbolPNG(symbol)
			if !available {
				t.Fatalf("SF Symbol %q is unavailable on the current macOS runtime", symbol)
			}
			decoded, format, err := image.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("decode rendered symbol PNG: %v", err)
			}
			if format != "png" {
				t.Errorf("rendered symbol format = %q, want png", format)
			}
			if got, want := decoded.Bounds().Size(), image.Pt(36, 36); got != want {
				t.Errorf("rendered symbol size = %v, want %v for an 18-point icon at 2x", got, want)
			}

			visible := false
			transparent := false
			for y := 0; y < decoded.Bounds().Dy(); y++ {
				for x := 0; x < decoded.Bounds().Dx(); x++ {
					_, _, _, alpha := decoded.At(x, y).RGBA()
					if alpha > 0 {
						visible = true
					} else {
						transparent = true
					}
				}
			}
			if !visible {
				t.Error("rendered PNG is transparent; expected visible symbol pixels")
			}
			if !transparent {
				t.Error("rendered PNG has no transparent pixels; expected an alpha mask without a background")
			}
		})
	}
}
