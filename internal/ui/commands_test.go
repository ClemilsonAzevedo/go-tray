package ui

import (
	"testing"

	fyneTest "fyne.io/fyne/v2/test"
)

func TestContentExposesRefreshAndSettingsCommands(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)
	app.Preferences().SetStringList(sourcesKey, []string{})

	content, commands := Content(app, nil)
	if content == nil {
		t.Fatal("content should be returned")
	}
	if commands.Refresh == nil || commands.OpenSettings == nil {
		t.Fatal("content should expose refresh and settings commands")
	}

	commands.Refresh()
	commands.OpenSettings()
}
