package ui

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	fyneTest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func TestSettingsSourceRowsOnlyOfferRemoveAction(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)
	sources := []string{"https://example.com/one.xml"}
	app.Preferences().SetStringList(sourcesKey, sources)

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})
	buttons, tappables := sourceRowActions(view.rows.Objects[0])
	if got, want := tappables, 1; got != want {
		t.Fatalf("source row actions = %d, want only the remove action", got)
	}
	if got, want := len(buttons), 1; got != want {
		t.Fatalf("source row toolbar buttons = %d, want %d", got, want)
	}
	if got, symbol, fallback := buttons[0].icon.Resource.Name(), actionIcons[iconDelete].symbol, actionIcons[iconDelete].fallback.Name(); got != symbol+".png" && got != fallback {
		t.Errorf("source row action icon = %q, want SF Symbol %q or SVG fallback %q", got, symbol+".png", fallback)
	}
}

func TestSettingsActionIconsFollowThemeVariants(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)
	app.Preferences().SetStringList(sourcesKey, []string{"https://example.com/feed.xml"})

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})
	if view.title.TextSize != typographyScreenTitle.size || view.title.TextStyle != typographyScreenTitle.style {
		t.Errorf("settings title typography = size %v, style %+v; want %+v", view.title.TextSize, view.title.TextStyle, typographyScreenTitle)
	}
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		view.refreshTheme(variant)
		assertActionIconResource(t, view.addButton.Icon, iconAddFeed, variant)
		assertActionIconResource(t, view.submitButton.Icon, iconAddFeed, variant)
		assertActionIconResource(t, view.cancelButton.Icon, iconClose, variant)
		assertActionIconResource(t, view.backButton.iconResource, iconBack, variant)

		buttons, _ := sourceRowActions(view.rows.Objects[0])
		if len(buttons) != 1 {
			t.Fatalf("source row toolbar buttons for variant %v = %d, want one remove action", variant, len(buttons))
		}
		assertActionIconResource(t, buttons[0].icon.Resource, iconDelete, variant)
	}
}

func TestSettingsExitActionUsesSemanticErrorColor(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	content := view.content(func() {}, func() {})
	exitLabel := findCanvasText(content, "Sair do Look News")
	if exitLabel == nil {
		t.Fatal("settings exit action label was not found")
	}

	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		view.refreshTheme(variant)
		want := color.NRGBAModel.Convert(NewTheme().Color(theme.ColorNameError, variant)).(color.NRGBA)
		if got := color.NRGBAModel.Convert(exitLabel.Color).(color.NRGBA); got != want {
			t.Errorf("exit label color for variant %v = %v, want semantic error color %v", variant, got, want)
		}
	}
}

func TestSettingsErrorStatusUsesSemanticErrorImportance(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)
	view := newSourcesView(app, nil, nil)

	view.setStatus("Não foi possível validar o feed.")
	if got, want := view.status.Importance, widget.DangerImportance; got != want {
		t.Errorf("settings status importance = %v, want semantic error importance %v", got, want)
	}
	if view.status.SizeName != typographyState.sizeName || view.status.TextStyle != typographyState.style {
		t.Errorf("settings status typography = size %q, style %+v; want size %q, style %+v", view.status.SizeName, view.status.TextStyle, typographyState.sizeName, typographyState.style)
	}
}

func TestDeleteIconUsesNeutralStrokeInsteadOfBrightRed(t *testing.T) {
	svg := string(icDelete.Content())
	if strings.Contains(svg, "#FF453A") {
		t.Fatal("delete icon still contains the bright red stroke")
	}
	if !strings.Contains(svg, `stroke="#85858D"`) {
		t.Errorf("delete icon stroke = %q, want the neutral toolbar icon color", svg)
	}
}

func sourceRowActions(object fyne.CanvasObject) ([]*toolbarButton, int) {
	var buttons []*toolbarButton
	tappables := 0
	var walk func(fyne.CanvasObject)
	walk = func(object fyne.CanvasObject) {
		if _, ok := object.(interface{ Tapped(*fyne.PointEvent) }); ok {
			tappables++
		}
		if button, ok := object.(*toolbarButton); ok {
			buttons = append(buttons, button)
		}
		if container, ok := object.(*fyne.Container); ok {
			for _, child := range container.Objects {
				walk(child)
			}
		}
	}
	walk(object)
	return buttons, tappables
}

func TestSettingsSourceListUsesOuterBorderAndBottomDividers(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)
	app.Preferences().SetStringList(sourcesKey, []string{
		"https://example.com/one.xml",
		"https://example.com/two.xml",
	})

	view := newSourcesView(app, nil, nil)
	content := view.content(func() {}, func() {})
	borders := []struct {
		name   string
		border *canvas.Rectangle
		radius float32
	}{
		{name: "source group", border: view.panelBorder, radius: 12},
		{name: "exit control", border: view.exitBackground, radius: 10},
	}

	wantColor := color.NRGBAModel.Convert(lineColor()).(color.NRGBA)
	for _, item := range borders {
		if got := item.border.CornerRadius; got != item.radius {
			t.Errorf("%s corner radius = %v, want %v", item.name, got, item.radius)
		}
		if got := color.NRGBAModel.Convert(item.border.StrokeColor).(color.NRGBA); got != wantColor {
			t.Errorf("%s border color = %v, want %v", item.name, got, wantColor)
		}
	}
	if containsSeparator(content) {
		t.Error("settings content contains a separator above the add-feed area")
	}

	if got, want := len(view.rows.Objects), 3; got != want {
		t.Fatalf("source list items = %d, want %d including the add-feed item", got, want)
	}
	addFeedItem := view.rows.Objects[len(view.rows.Objects)-1]
	if !containsCanvasObject(addFeedItem, view.addButton) {
		t.Fatal("last source-list item does not contain the add-feed button")
	}

	for i, row := range view.rows.Objects[:len(view.rows.Objects)-1] {
		divider := sourceRowDivider(t, row)
		if got := color.NRGBAModel.Convert(divider.FillColor).(color.NRGBA); got != wantColor {
			t.Errorf("source divider %d color = %v, want %v", i, got, wantColor)
		}
		if got := divider.MinSize().Height; got != 1 {
			t.Errorf("source divider %d height = %v, want 1", i, got)
		}
	}
}

func containsCanvasObject(object, target fyne.CanvasObject) bool {
	if object == target {
		return true
	}
	container, ok := object.(*fyne.Container)
	if !ok {
		return false
	}
	for _, child := range container.Objects {
		if containsCanvasObject(child, target) {
			return true
		}
	}
	return false
}

func sourceRowDivider(t *testing.T, object fyne.CanvasObject) *canvas.Rectangle {
	t.Helper()
	row, ok := object.(*fyne.Container)
	if !ok || len(row.Objects) != 2 {
		t.Fatal("source row must contain its content and bottom divider")
	}
	if _, ok := row.Objects[0].(*canvas.Rectangle); ok {
		t.Fatal("source row must not have its own surrounding border")
	}
	divider, ok := row.Objects[1].(*canvas.Rectangle)
	if !ok {
		t.Fatal("source row bottom divider is not a rectangle")
	}
	return divider
}

func containsSeparator(object fyne.CanvasObject) bool {
	if _, ok := object.(*widget.Separator); ok {
		return true
	}
	container, ok := object.(*fyne.Container)
	if !ok {
		return false
	}
	for _, child := range container.Objects {
		if containsSeparator(child) {
			return true
		}
	}
	return false
}
