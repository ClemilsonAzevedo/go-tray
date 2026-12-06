package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	fyneTest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func TestAboutScreenUsesOriginalCenteredHierarchy(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := aboutContent(app)
	if view.name.TextSize != typographyScreenTitle.size || view.name.TextStyle != typographyScreenTitle.style {
		t.Errorf("about title typography = size %v, style %+v; want %+v", view.name.TextSize, view.name.TextStyle, typographyScreenTitle)
	}
	if view.version.TextSize != typographyMetadata.size || view.version.TextStyle != typographyMetadata.style {
		t.Errorf("about version typography = size %v, style %+v; want %+v", view.version.TextSize, view.version.TextStyle, typographyMetadata)
	}
	if view.description.SizeName != typographyArticleSummary.sizeName || view.creator.SizeName != typographyMetadata.sizeName {
		t.Errorf("about description/creator size roles = %q/%q, want summary/metadata", view.description.SizeName, view.creator.SizeName)
	}
	for name, alignment := range map[string]fyne.TextAlign{
		"description":    view.description.Alignment,
		"creator":        view.creator.Alignment,
		"portfolio link": view.portfolioLink.Alignment,
		"project link":   view.projectLink.Alignment,
	} {
		if alignment != fyne.TextAlignCenter {
			t.Errorf("about %s alignment = %v, want centered", name, alignment)
		}
	}
}

func TestAboutScreenShowsOnlyRelevantAppAndCreatorInfo(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := aboutContent(app)
	if got, want := view.description.Text, "Agregador de feeds RSS e Atom para a barra de menus. Reúne notícias recentes e abre artigos no navegador."; got != want {
		t.Errorf("about description = %q, want %q", got, want)
	}
	if got, want := view.creator.Text, "Clemilson Azevedo · Engenheiro de software"; got != want {
		t.Errorf("about creator info = %q, want %q", got, want)
	}
	for _, test := range []struct {
		link *widget.Hyperlink
		text string
		url  string
	}{
		{view.portfolioLink, "Portfólio", "https://clema.dev"},
		{view.projectLink, "Site do Look News", "https://look-news.clema.dev"},
	} {
		if test.link.Text != test.text || test.link.URL.String() != test.url {
			t.Errorf("about link = %q (%v), want %q (%s)", test.link.Text, test.link.URL, test.text, test.url)
		}
	}
}

func TestAboutScreenRefreshesColorsForBothThemes(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := aboutContent(app)
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		view.refreshTheme(variant)
		want := systemColorForVariant(theme.ColorNameForeground, variant)
		if got := view.name.Color; got != want {
			t.Errorf("about title color for theme %v = %v, want %v", variant, got, want)
		}
		if got, want := view.icon.Resource.Name(), themeIcon(variant, icEyePeachLight, icEyePeach).Name(); got != want {
			t.Errorf("about icon for theme %v = %q, want %q", variant, got, want)
		}
	}
}
