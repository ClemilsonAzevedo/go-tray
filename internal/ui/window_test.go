package ui

import (
	"image/color"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	fyneTest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestSettingsStayInlineAndAboutWindowUsesAppTitle(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)
	app.Settings().SetTheme(NewTheme())

	settingsView := newSourcesView(app, nil, nil)
	if content := settingsView.content(func() {}, app.Quit); content == nil {
		t.Fatal("settings page content is nil")
	}
	settingsView.refreshTheme(theme.VariantDark)
	wantSettingsColor := color.NRGBAModel.Convert(
		NewTheme().Color(
			articleMetadataSecondaryColorName,
			theme.VariantDark,
		),
	).(color.NRGBA)
	if got := color.NRGBAModel.Convert(settingsView.heading.Color).(color.NRGBA); got != wantSettingsColor {
		t.Errorf("settings heading color = %v, want %v", got, wantSettingsColor)
	}

	showAboutWindow(app)
	if got := aboutWin.Title(); got != appName {
		t.Errorf("about window title = %q, want %q", got, appName)
	}
	if got, want := aboutWin.Canvas().Size(), fyne.NewSize(320, 280); got != want {
		t.Errorf("about window content size = %v, want %v", got, want)
	}
	refreshAuxiliaryWindowsTheme(theme.VariantDark)
	wantColor := color.NRGBAModel.Convert(NewTheme().Color(theme.ColorNameForeground, theme.VariantDark)).(color.NRGBA)
	if got := color.NRGBAModel.Convert(aboutWindowView.name.Color).(color.NRGBA); got != wantColor {
		t.Errorf("about title color = %v, want %v", got, wantColor)
	}
	if got, want := aboutWindowView.icon.Resource.Name(), icEyePeach.Name(); got != want {
		t.Errorf("about window icon = %q, want %q", got, want)
	}

	aboutWin.Close()
}

func TestRemovingSourceUpdatesPreferencesAndNotifies(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)
	app.Preferences().SetStringList(sourcesKey, []string{
		"https://example.com/one.xml",
		"https://example.com/two.xml",
	})

	notifications := 0
	view := newSourcesView(app, nil, func() { notifications++ })
	view.removeSource("https://example.com/one.xml")

	if got, want := loadSources(app), []string{"https://example.com/two.xml"}; !slices.Equal(got, want) {
		t.Errorf("saved sources = %v, want %v", got, want)
	}
	if notifications != 1 {
		t.Errorf("change notifications = %d, want 1", notifications)
	}
}
