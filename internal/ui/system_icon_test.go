package ui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

func TestActionIconsUseCanonicalSymbolsAndSemanticColors(t *testing.T) {
	want := map[iconAction]iconDefinition{
		iconRefresh:                 {symbol: "arrow.clockwise", color: articleMetadataSecondaryColorName},
		iconAddFeed:                 {symbol: "plus", color: theme.ColorNamePrimary},
		iconSettings:                {symbol: "gearshape", color: articleMetadataSecondaryColorName},
		iconExternalLink:            {symbol: "arrow.up.right", color: articleMetadataSecondaryColorName},
		iconCopyLink:                {symbol: "doc.on.doc", color: articleMetadataSecondaryColorName},
		iconReadState:               {symbol: "checkmark.circle", color: articleMetadataSecondaryColorName},
		iconBack:                    {symbol: "chevron.left", color: articleMetadataSecondaryColorName},
		iconAction("chevron-right"): {symbol: "chevron.right", color: articleMetadataSecondaryColorName},
		iconInfo:                    {symbol: "info.circle", color: articleMetadataSecondaryColorName},
		iconClose:                   {symbol: "xmark", color: articleMetadataSecondaryColorName},
		iconDelete:                  {symbol: "trash", color: theme.ColorNameError},
		iconWarning:                 {symbol: "exclamationmark.triangle", color: theme.ColorNameWarning},
		iconOffline:                 {symbol: "wifi.slash", color: articleMetadataSecondaryColorName},
	}
	if len(actionIcons) != len(want) {
		t.Fatalf("configured action symbols = %d, want the explicit set of %d", len(actionIcons), len(want))
	}
	for action, expected := range want {
		got, ok := actionIcons[action]
		if !ok {
			t.Errorf("action %q has no SF Symbol definition", action)
			continue
		}
		if got.symbol != expected.symbol || got.color != expected.color || got.fallback == nil {
			t.Errorf("action %q definition = %+v, want symbol %q, color role %q, and SVG fallback", action, got, expected.symbol, expected.color)
		}
	}
}

func TestSymbolIconProviderCachesRenderedResourcesBySymbolAndTint(t *testing.T) {
	calls := 0
	provider := newSymbolIconProvider(func(string, color.NRGBA) ([]byte, bool) {
		calls++
		return []byte("rendered png"), true
	})
	fallback := smallSVGIcon("fallback", "#000000", `<path d="M1 1"/>`)
	tint := color.NRGBA{R: 0xED, G: 0xB2, B: 0x99, A: 0xFF}

	first := provider.icon("plus", fallback, tint)
	second := provider.icon("plus", fallback, tint)
	if first != second {
		t.Fatal("identical symbol and tint should return the cached resource")
	}
	if got, want := calls, 1; got != want {
		t.Errorf("symbol render calls = %d, want %d for a cached resource", got, want)
	}
	if got, want := first.Name(), "plus.png"; got != want {
		t.Errorf("rendered resource name = %q, want %q", got, want)
	}
	if !bytes.Equal(first.Content(), []byte("rendered png")) {
		t.Errorf("rendered resource content = %q, want the renderer output", first.Content())
	}

	provider.icon("plus", fallback, color.NRGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xFF})
	if got, want := calls, 2; got != want {
		t.Errorf("symbol render calls after changing tint = %d, want %d", got, want)
	}
}

func TestSymbolIconProviderCachesSVGFallbackWhenUnavailable(t *testing.T) {
	calls := 0
	provider := newSymbolIconProvider(func(string, color.NRGBA) ([]byte, bool) {
		calls++
		return nil, false
	})
	fallback := smallSVGIcon("fallback", "#000000", `<path d="M1 1"/>`)
	tint := color.NRGBA{R: 0xA1, G: 0xB2, B: 0xC3, A: 0xFF}

	first := provider.icon("missing.symbol", fallback, tint)
	second := provider.icon("missing.symbol", fallback, tint)
	if first != second {
		t.Fatal("unavailable symbol should return the cached SVG fallback")
	}
	if got, want := first.Name(), fallback.Name(); got != want {
		t.Errorf("fallback resource name = %q, want %q", got, want)
	}
	if !strings.Contains(string(first.Content()), `stroke="#A1B2C3"`) {
		t.Errorf("fallback SVG does not use the semantic tint: %s", first.Content())
	}
	if got, want := calls, 1; got != want {
		t.Errorf("unavailable symbol lookup calls = %d, want %d after caching", got, want)
	}
}

func TestTintSymbolPNGUsesSourceAlphaAndRequestedColor(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	source.SetNRGBA(0, 0, color.NRGBA{A: 0x80})
	source.SetNRGBA(1, 0, color.NRGBA{A: 0xFF})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatalf("encode source mask: %v", err)
	}

	tint := color.NRGBA{R: 0xED, G: 0xB2, B: 0x99, A: 0xFF}
	data, err := tintSymbolPNG(encoded.Bytes(), tint)
	if err != nil {
		t.Fatalf("tint source mask: %v", err)
	}
	got, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode tinted PNG: %v", err)
	}
	for x, want := range []color.NRGBA{
		{R: tint.R, G: tint.G, B: tint.B, A: 0x80},
		{R: tint.R, G: tint.G, B: tint.B, A: 0xFF},
	} {
		if pixel := color.NRGBAModel.Convert(got.At(x, 0)).(color.NRGBA); pixel != want {
			t.Errorf("tinted pixel at x=%d = %v, want %v", x, pixel, want)
		}
	}
}

func TestIconForActionReturnsNilForUnknownAction(t *testing.T) {
	if got := iconForAction("unknown", theme.VariantLight); got != nil {
		t.Errorf("unknown action resource = %v, want nil", got)
	}
}

func assertActionIconResource(t *testing.T, got fyne.Resource, action iconAction, variant fyne.ThemeVariant) {
	t.Helper()
	definition := actionIcons[action]
	if got.Name() == definition.symbol+".png" {
		return
	}
	if got.Name() != definition.fallback.Name() {
		t.Fatalf("action %q icon = %q, want %q or fallback %q", action, got.Name(), definition.symbol+".png", definition.fallback.Name())
	}
	tint := color.NRGBAModel.Convert(systemColorForVariant(definition.color, variant)).(color.NRGBA)
	want := tintSVGIcon(definition.fallback, tint)
	if !bytes.Equal(got.Content(), want.Content()) {
		t.Errorf("action %q fallback tint for variant %v = %s, want %s", action, variant, got.Content(), want.Content())
	}
}
