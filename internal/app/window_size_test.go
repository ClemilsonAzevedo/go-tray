package app

import (
	"testing"

	"fyne.io/fyne/v2"
	fyneTest "fyne.io/fyne/v2/test"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/ui"
)

func TestPopoverSizeStaysPreferredOrFitsAvailableArea(t *testing.T) {
	preferred := fyne.NewSize(380, 520)
	tests := []struct {
		name      string
		available fyne.Size
		want      fyne.Size
	}{
		{name: "larger display keeps preferred size", available: fyne.NewSize(1280, 900), want: preferred},
		{name: "smaller display clamps both dimensions", available: fyne.NewSize(320, 420), want: fyne.NewSize(320, 420)},
		{name: "short display keeps narrow width and scrollable height", available: fyne.NewSize(340, 250), want: fyne.NewSize(340, 250)},
		{name: "tiny positive display area remains bounded", available: fyne.NewSize(24, 18), want: fyne.NewSize(24, 18)},
		{name: "missing native metrics use preferred size", available: fyne.Size{}, want: preferred},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := popoverSizeWithin(preferred, test.available); got != test.want {
				t.Errorf("popover size = %v, want %v", got, test.want)
			}
		})
	}
}

func TestPopoverContentMinimumFitsCompactDisplay(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(ui.NewTheme())
	t.Cleanup(app.Quit)

	content, _ := ui.Content(app, nil, nil)
	available := fyne.NewSize(340, 250)
	if minimum := content.MinSize(); minimum.Width > available.Width || minimum.Height > available.Height {
		t.Fatalf("content minimum %v exceeds compact available area %v", minimum, available)
	}
}
