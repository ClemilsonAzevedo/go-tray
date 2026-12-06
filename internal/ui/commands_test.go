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

	content, commands := Content(app, nil, nil)
	if content == nil {
		t.Fatal("content should be returned")
	}
	if commands.Refresh == nil || commands.OpenSettings == nil || commands.ResetTransientState == nil {
		t.Fatal("content should expose refresh, settings, and transient-state reset commands")
	}

	home := content.Objects[0]
	commands.Refresh()
	commands.OpenSettings()
	commands.ResetTransientState()
	if len(content.Objects) != 1 || content.Objects[0] != home {
		t.Fatal("resetting transient state should return the navigator to the news page")
	}
}
