package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	fyneTest "fyne.io/fyne/v2/test"
)

func TestSettingsIconButtonsHaveLocalizedAccessibleNames(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})
	buttons := []struct {
		button fyne.CanvasObject
		name   string
	}{
		{view.submitButton, "Adicionar fonte"},
		{view.cancelButton, "Cancelar adição de fonte"},
		{view.backButton, "Voltar às notícias"},
		{view.exitButton, "Sair do Look News"},
	}
	for _, test := range buttons {
		accessible, ok := test.button.(fyne.Accessible)
		if !ok {
			t.Errorf("button %q should expose an accessible label", test.name)
			continue
		}
		if got := accessible.AccessibilityLabel(); got != test.name {
			t.Errorf("accessible name = %q, want %q", got, test.name)
		}
	}
	if got, want := view.backButton.MinSize(), fyne.NewSize(28, 28); got != want {
		t.Errorf("back button size = %v, want the shared toolbar target %v", got, want)
	}
	if got, want := view.submitButton.MinSize(), view.cancelButton.MinSize(); got != want {
		t.Errorf("source form icon button sizes differ: confirm %v, cancel %v", got, want)
	}
}
