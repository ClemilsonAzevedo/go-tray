package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	fyneTest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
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
		{view.textSizeButton, "Aumentar texto"},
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

func TestLargerTextSettingPersistsAndScalesTypography(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	if got := app.Settings().Theme().Size(typographyArticleTitleSizeName); got != typographyArticleTitle.size {
		t.Fatalf("default article title size = %v, want %v", got, typographyArticleTitle.size)
	}
	view.textSizeButton.OnTapped()
	if !app.Preferences().Bool(largerTextPreference) {
		t.Fatal("larger-text preference should be persisted")
	}
	if got, want := view.textSizeButton.AccessibilityLabel(), "Usar tamanho padrão"; got != want {
		t.Errorf("updated text-size control name = %q, want %q", got, want)
	}
	if got, want := app.Settings().Theme().Size(typographyArticleTitleSizeName), typographyArticleTitle.size*largerTextScale; got != want {
		t.Errorf("larger article title size = %v, want %v", got, want)
	}

	reopened := newSourcesView(app, nil, nil)
	if got, want := reopened.textSizeButton.label.Text, "Usar tamanho padrão"; got != want {
		t.Errorf("restored text-size action = %q, want %q", got, want)
	}
	if got, want := reopened.textSizeStatus.Text, "Tamanho do texto: maior"; got != want {
		t.Errorf("restored text-size status = %q, want %q", got, want)
	}
	if got, want := app.Settings().Theme().Size(theme.SizeNameText), float32(14)*largerTextScale; got != want {
		t.Errorf("larger default text size = %v, want %v", got, want)
	}
}
