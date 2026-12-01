package app

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	fyneTest "fyne.io/fyne/v2/test"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/ui"
)

func TestHidePopoverResetsStateBeforeHidingWindow(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)
	window := fyneTest.NewTempWindow(t, container.NewVBox())
	window.Show()

	resetCalled := false
	hidePopover(window, func() { resetCalled = true })
	if !resetCalled {
		t.Error("transient state reset callback should run when hiding the window")
	}
}

func TestTrayMenuExposesNewsCommandsAndQuit(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)

	var refreshed, openedSettings bool
	menu := newTrayMenu(app, ui.Commands{
		Refresh:      func() { refreshed = true },
		OpenSettings: func() { openedSettings = true },
	})
	if len(menu.Items) != 4 {
		t.Fatalf("tray menu has %d items, want refresh, settings, separator, and quit", len(menu.Items))
	}
	if got, want := menu.Items[0].Label, "Atualizar notícias"; got != want {
		t.Errorf("refresh menu label = %q, want %q", got, want)
	}
	if got, want := menu.Items[1].Label, "Configurações"; got != want {
		t.Errorf("settings menu label = %q, want %q", got, want)
	}
	if !menu.Items[2].IsSeparator {
		t.Error("tray menu should separate app commands from quit")
	}
	if got, want := menu.Items[3].Label, "Sair do Look News"; got != want {
		t.Errorf("quit menu label = %q, want %q", got, want)
	}
	if !menu.Items[3].IsQuit {
		t.Error("quit menu item should retain Fyne's quit behavior")
	}

	menu.Items[0].Action()
	menu.Items[1].Action()
	if !refreshed || !openedSettings {
		t.Errorf("menu actions refreshed=%v settings=%v, want both callbacks", refreshed, openedSettings)
	}
}

func TestWindowShortcutBindingsUseConventionalCommands(t *testing.T) {
	var actions []string
	bindings := windowShortcutBindings(ui.Commands{
		Refresh:            func() { actions = append(actions, "refresh") },
		OpenSettings:       func() { actions = append(actions, "settings") },
		CopyHoveredArticle: func() { actions = append(actions, "copy") },
	}, func() { actions = append(actions, "quit") }, fyne.KeyModifierSuper)

	wantKeys := []fyne.KeyName{fyne.KeyR, fyne.KeyComma, fyne.KeyC, fyne.KeyQ}
	if len(bindings) != len(wantKeys) {
		t.Fatalf("shortcut binding count = %d, want %d", len(bindings), len(wantKeys))
	}
	for index, binding := range bindings {
		if got := binding.shortcut.KeyName; got != wantKeys[index] {
			t.Errorf("shortcut %d key = %q, want %q", index, got, wantKeys[index])
		}
		if got := binding.shortcut.Modifier; got != fyne.KeyModifierSuper {
			t.Errorf("shortcut %d modifier = %v, want Super/Command", index, got)
		}
		binding.action()
	}
	if got, want := actions, []string{"refresh", "settings", "copy", "quit"}; !slices.Equal(got, want) {
		t.Errorf("shortcut actions = %v, want %v", got, want)
	}
	if _, ok := any(bindings[0].shortcut).(fyne.Shortcut); !ok {
		t.Error("shortcut bindings should use Fyne's shortcut contract")
	}
}
