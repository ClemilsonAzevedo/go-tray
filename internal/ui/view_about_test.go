package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	fyneTest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestAboutScreenUsesSemanticTypographyRoles(t *testing.T) {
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

	content, ok := view.content.Objects[0].(*fyne.Container)
	if !ok || len(content.Objects) < 6 {
		t.Fatalf("about content = %#v, want the expected vertical content", view.content)
	}
	description, ok := content.Objects[4].(*widget.Label)
	if !ok {
		t.Fatalf("about description = %#v, want a label", content.Objects[4])
	}
	if description.Text != "Agregador de notícias direto na sua barra de menu." || description.SizeName != typographyArticleSummary.sizeName {
		t.Errorf("about description = %q with size role %q, want preserved Portuguese text and summary role", description.Text, description.SizeName)
	}
	credit, ok := content.Objects[5].(*widget.Label)
	if !ok {
		t.Fatalf("about credit = %#v, want a label", content.Objects[5])
	}
	if credit.SizeName != typographyMetadata.sizeName || credit.TextStyle != typographyMetadata.style {
		t.Errorf("about credit typography = size %q, style %+v; want size %q, style %+v", credit.SizeName, credit.TextStyle, typographyMetadata.sizeName, typographyMetadata.style)
	}
}
