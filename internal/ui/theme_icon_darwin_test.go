//go:build darwin

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/native"
)

func TestThemeUsesSFSymbolsForStandardIcons(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)
	if _, available := native.RenderSymbolPNG("magnifyingglass"); !available {
		t.Skip("SF Symbols require macOS 11 or newer")
	}

	for name, symbol := range map[fyne.ThemeIconName]string{
		theme.IconNameSearch:             "magnifyingglass",
		theme.IconNameSettings:           "gearshape",
		theme.IconNameContentCopy:        "doc.on.doc",
		theme.IconNameCheckButtonChecked: "checkmark.square",
	} {
		resource := NewTheme().Icon(name)
		if resource == nil {
			t.Fatalf("theme icon %q is nil", name)
		}
		if got, want := resource.Name(), symbol+".png"; got != want {
			t.Errorf("theme icon %q = %q, want SF Symbol resource %q", name, got, want)
		}
	}
}
