package ui

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	fyneContainer "fyne.io/fyne/v2/container"
	fyneTest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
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
		assertActionIconResource(t, view.addButton.icon.Resource, iconAddFeed, variant)
		assertActionIconResource(t, view.submitButton.icon.Resource, iconAddFeed, variant)
		assertActionIconResource(t, view.cancelButton.icon.Resource, iconClose, variant)
		assertActionIconResource(t, view.backButton.iconResource, iconBack, variant)

		buttons, _ := sourceRowActions(view.rows.Objects[0])
		if len(buttons) != 1 {
			t.Fatalf("source row toolbar buttons for variant %v = %d, want one remove action", variant, len(buttons))
		}
		assertActionIconResource(t, buttons[0].icon.Resource, iconDelete, variant)
	}
}

func TestSettingsAddFeedActionUsesCompactAccessibleStyle(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})
	var action fyne.CanvasObject = view.addButton
	if _, ok := action.(*widget.Button); ok {
		t.Fatal("add-feed action should not use the oversized default button widget")
	}
	if got := action.MinSize().Height; got > 34 {
		t.Errorf("add-feed action height = %v, want a compact row no taller than 34 points", got)
	}
	accessible, ok := action.(fyne.Accessible)
	if !ok {
		t.Fatal("add-feed action should expose an accessible name")
	}
	if got, want := accessible.AccessibilityLabel(), "Adicionar feed"; got != want {
		t.Errorf("add-feed action accessible name = %q, want %q", got, want)
	}
}

func TestSettingsSectionHeadingsFollowSemanticColorsAcrossVariants(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		view.refreshTheme(variant)
		want := color.NRGBAModel.Convert(systemColorForVariant(articleMetadataSecondaryColorName, variant)).(color.NRGBA)
		for _, heading := range []*canvas.Text{view.heading, view.accessibilityHeading} {
			if got := color.NRGBAModel.Convert(heading.Color).(color.NRGBA); got != want {
				t.Errorf("section heading %q color for variant %v = %v, want semantic secondary color %v", heading.Text, variant, got, want)
			}
		}
	}
}

func TestSettingsExitActionUsesSemanticErrorColor(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})

	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		view.refreshTheme(variant)
		want := color.NRGBAModel.Convert(NewTheme().Color(theme.ColorNameError, variant)).(color.NRGBA)
		if got := color.NRGBAModel.Convert(view.exitButton.label.Color).(color.NRGBA); got != want {
			t.Errorf("exit label color for variant %v = %v, want semantic error color %v", variant, got, want)
		}
	}
}

func TestSettingsExitActionUsesSubtleSemanticHover(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})
	view.exitButton.MouseIn(nil)
	view.exitButton.animation.Tick(1)

	want := color.NRGBAModel.Convert(systemColor(theme.ColorNameError)).(color.NRGBA)
	want.A = 0x24
	if got := color.NRGBAModel.Convert(view.exitButton.background.FillColor).(color.NRGBA); !colorsNearlyEqual(got, want, 4) {
		t.Errorf("exit hover color = %v, want subtle semantic error tint %v", got, want)
	}
	view.exitButton.animation.Stop()

	view.addButton.MouseIn(nil)
	view.addButton.animation.Tick(1)
	if got, want := color.NRGBAModel.Convert(view.addButton.background.FillColor).(color.NRGBA), color.NRGBAModel.Convert(cardHoverColor()).(color.NRGBA); !colorsNearlyEqual(got, want, 4) {
		t.Errorf("regular settings action hover color = %v, want shared brand hover %v", got, want)
	}
	view.addButton.animation.Stop()
}

func colorsNearlyEqual(first, second color.NRGBA, tolerance int) bool {
	if first.A != second.A {
		return false
	}
	for _, channels := range [][2]uint8{{first.R, second.R}, {first.G, second.G}, {first.B, second.B}} {
		difference := int(channels[0]) - int(channels[1])
		if difference < -tolerance || difference > tolerance {
			return false
		}
	}
	return true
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

func TestSourcesViewResetClearsTransientFormStateAndPreservesPreferences(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)

	const existingSource = "https://example.com/kept.xml"
	app.Preferences().SetStringList(sourcesKey, []string{existingSource})
	app.Preferences().SetBool(largerTextPreference, true)
	snapshot := articleSnapshot{Articles: []news.Article{{Title: "Saved article"}}, Total: 1}
	if err := saveArticleSnapshot(app.Preferences(), snapshot); err != nil {
		t.Fatalf("save article snapshot: %v", err)
	}

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})
	view.showAddForm()
	view.entry.SetText("https://example.com/draft.xml")
	view.setStatus("Feed inválido")
	view.resetTransientState()

	if !view.addForm.Hidden || view.addButton.Hidden {
		t.Error("reset should close the add-feed form and show its action")
	}
	if view.entry.Text != "" || view.status.Text != "" || !view.status.Hidden {
		t.Errorf("reset left form text or status behind: entry=%q status=%q hidden=%v", view.entry.Text, view.status.Text, view.status.Hidden)
	}
	if got := loadSources(app); len(got) != 1 || got[0] != existingSource {
		t.Errorf("saved sources after reset = %v, want the existing source", got)
	}
	if !largerTextEnabled(app) {
		t.Error("reset should preserve the accessibility text-size preference")
	}
	if got := loadArticleSnapshot(app.Preferences()); !sameArticles(got.Articles, snapshot.Articles) || got.Total != snapshot.Total {
		t.Errorf("saved article snapshot after reset = %+v, want %+v", got, snapshot)
	}
}

func TestSourcesViewResetDoesNotCancelFeedValidation(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)

	const pendingSource = "https://example.com/pending.xml"
	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})
	view.showAddForm()
	view.entry.SetText(pendingSource)
	view.setBusy(true)
	view.resetTransientState()

	if !view.busy {
		t.Fatal("reset should leave the in-flight validation running")
	}
	view.finishAddingSource(pendingSource, nil)
	if got := loadSources(app); len(got) != 1 || got[0] != pendingSource {
		t.Fatalf("validated source after reset = %v, want %q", got, pendingSource)
	}
	if !view.addForm.Hidden {
		t.Error("completed validation should not reopen the add-feed form after reset")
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

func TestSettingsSourceListUsesFlatRowsAndBottomDividers(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)
	app.Preferences().SetStringList(sourcesKey, []string{
		"https://example.com/one.xml",
		"https://example.com/two.xml",
	})

	view := newSourcesView(app, nil, nil)
	content := view.content(func() {}, func() {})
	wantColor := color.NRGBAModel.Convert(lineColor()).(color.NRGBA)
	for _, action := range []*settingsAction{view.addButton, view.textSizeButton, view.exitButton} {
		if action.background.StrokeWidth != 0 {
			t.Errorf("settings action %q has a persistent border of %v points", action.AccessibilityLabel(), action.background.StrokeWidth)
		}
		if _, _, _, alpha := action.background.FillColor.RGBA(); alpha != 0 {
			t.Errorf("settings action %q has a persistent filled background", action.AccessibilityLabel())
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
	if got, want := view.addButton.MinSize().Height, float32(30); got != want {
		t.Errorf("add-feed action height = %v, want compact %v-point row", got, want)
	}
}

func TestSettingsAccessibilitySectionPrecedesSourceList(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	content := view.content(func() {}, func() {})

	accessibilityPosition, accessibilityFound := canvasObjectPosition(content, view.accessibilityHeading)
	sourcesPosition, sourcesFound := canvasObjectPosition(content, view.rows)
	if !accessibilityFound || !sourcesFound {
		t.Fatal("settings content should contain the accessibility heading and source list")
	}
	if accessibilityPosition >= sourcesPosition {
		t.Errorf("accessibility section position = %d, source list position = %d; want accessibility first", accessibilityPosition, sourcesPosition)
	}
}

func TestSettingsErrorStatusWrapsLongURLs(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	view.setStatus("Não foi possível validar https://example.com/" + strings.Repeat("feed-segment-", 24))

	if got, want := view.status.Wrapping, fyne.TextWrapBreak; got != want {
		t.Errorf("settings status wrapping = %v, want long URLs to break within the popover", got)
	}
}

func TestSettingsAddFormKeepsEntryWidthDuringFeedValidation(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	content := view.content(func() {}, func() {})
	window := fyneTest.NewTempWindow(t, content)
	window.Resize(fyne.NewSize(popoverWidth, popoverHeight))
	window.Show()

	view.showAddForm()
	content.Resize(fyne.NewSize(popoverWidth, popoverHeight))
	entryWidth := view.entry.Size().Width
	submitButtonWidth := view.submitButton.MinSize().Width
	view.setBusy(true)
	content.Resize(fyne.NewSize(popoverWidth, popoverHeight))
	busyEntryWidth := view.entry.Size().Width
	busySubmitButtonWidth := view.submitButton.MinSize().Width

	if entryWidth <= 0 {
		t.Fatal("visible add-feed form should lay out the entry with a positive width")
	}
	if busyEntryWidth != entryWidth {
		t.Errorf("entry width while validating = %v, want unchanged width %v", busyEntryWidth, entryWidth)
	}
	if busySubmitButtonWidth != submitButtonWidth {
		t.Errorf("submit button width while validating = %v, want unchanged width %v", busySubmitButtonWidth, submitButtonWidth)
	}
}

func TestSettingsAddFormUsesCompactAccessibleToolbarActions(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})
	for _, action := range []struct {
		object fyne.CanvasObject
		label  string
	}{
		{view.submitButton, "Adicionar fonte"},
		{view.cancelButton, "Cancelar adição de fonte"},
	} {
		button, ok := action.object.(*toolbarButton)
		if !ok {
			t.Fatalf("settings form action %q should use a compact toolbar button", action.label)
		}
		if got, want := button.MinSize().Height, float32(28); got != want {
			t.Errorf("settings form action %q height = %v, want %v", action.label, got, want)
		}
		if got := button.AccessibilityLabel(); got != action.label {
			t.Errorf("settings form action accessible label = %q, want %q", got, action.label)
		}
	}
}

func TestOpeningSettingsAddFormStopsHiddenButtonFeedback(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})
	t.Cleanup(func() {
		if view.addButton.pressTimer != nil {
			view.addButton.pressTimer.Stop()
		}
		if view.addButton.animation != nil {
			view.addButton.animation.Stop()
		}
	})

	view.addButton.Tapped(nil)

	if !view.addButton.Hidden || view.addForm.Hidden {
		t.Fatal("tapping add-feed should switch from the action to the form")
	}
	if view.addButton.pressed || view.addButton.pressTimer != nil || view.addButton.animation != nil {
		t.Error("hidden add-feed action should not keep press feedback, a timer, or an animation running")
	}
}

func canvasObjectPosition(root, target fyne.CanvasObject) (int, bool) {
	position := 0
	foundPosition := -1
	var walk func(fyne.CanvasObject)
	walk = func(object fyne.CanvasObject) {
		if object == target {
			foundPosition = position
		}
		position++
		if node, ok := object.(*fyne.Container); ok {
			for _, child := range node.Objects {
				walk(child)
			}
		} else if scroll, ok := object.(*fyneContainer.Scroll); ok {
			walk(scroll.Content)
		}
	}
	walk(root)
	return foundPosition, foundPosition >= 0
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
