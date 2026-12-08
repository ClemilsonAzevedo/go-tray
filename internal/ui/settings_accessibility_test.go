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
		{view.addButton, "Adicionar feed"},
		{view.categoryAddButton, "Nova categoria…"},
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

func TestLargerTextSettingPersistsAndScalesTypography(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	content := view.content(func() {}, func() {})
	if got := app.Settings().Theme().Size(typographyArticleTitleSizeName); got != typographyArticleTitle.size {
		t.Fatalf("default article title size = %v, want %v", got, typographyArticleTitle.size)
	}
	var largerOption *settingsTextSizeSegment
	for _, option := range view.textSizeSelector.segments {
		if option.value == largerTextSize {
			largerOption = option
			break
		}
	}
	if largerOption == nil {
		t.Fatal("text-size selector should expose its larger option")
	}
	largerOption.Tapped(nil)
	if !app.Preferences().Bool(largerTextPreference) {
		t.Fatal("larger-text preference should be persisted")
	}
	if got := findAccessibleSettingsObject(content, "Maior, selecionado"); got == nil {
		t.Errorf("selected text-size option should expose its selected state")
	}
	const largerScale = float32(1.4)
	if got, want := app.Settings().Theme().Size(typographyArticleTitleSizeName), typographyArticleTitle.size*largerScale; got != want {
		t.Errorf("larger article title size = %v, want %v", got, want)
	}

	reopened := newSourcesView(app, nil, nil)
	reopenedContent := reopened.content(func() {}, func() {})
	if got := findAccessibleSettingsObject(reopenedContent, "Maior, selecionado"); got == nil {
		t.Errorf("reopened settings should keep the larger text-size option selected")
	}
	if got, want := app.Settings().Theme().Size(theme.SizeNameText), float32(14)*largerScale; got != want {
		t.Errorf("larger default text size = %v, want %v", got, want)
	}
}
