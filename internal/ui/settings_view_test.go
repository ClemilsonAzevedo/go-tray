package ui

import (
	"image/color"
	"runtime"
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

func TestSettingsSourceRowsOfferAccessibleDeleteActions(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)
	sources := []string{"https://one.example/feed.xml"}
	app.Preferences().SetStringList(sourcesKey, sources)

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})
	if row := findAccessibleSettingsObject(view.rows, "Editar fonte one.example"); row != nil {
		t.Fatal("source list should not expose an edit action")
	}
	deleteButton := findAccessibleSettingsObject(view.rows, "Remover fonte one.example")
	if deleteButton == nil {
		t.Fatal("source list should expose an accessible delete action")
	}
	if label := findSettingsWidgetLabel(view.rows, "one.example"); label == nil {
		t.Error("source row should display the hostname one.example")
	}
	buttons, tappables := sourceRowActions(deleteButton)
	if got, want := tappables, 1; got != want {
		t.Fatalf("source delete action taps = %d, want one", got)
	}
	if got, want := len(buttons), 1; got != want {
		t.Errorf("source row exposes %d toolbar actions, want one delete action", got)
	}
}

func findSettingsWidgetLabel(root fyne.CanvasObject, text string) *widget.Label {
	if label, ok := root.(*widget.Label); ok && label.Text == text {
		return label
	}
	switch object := root.(type) {
	case *fyne.Container:
		for _, child := range object.Objects {
			if label := findSettingsWidgetLabel(child, text); label != nil {
				return label
			}
		}
	case *tappable:
		return findSettingsWidgetLabel(object.content, text)
	}
	return nil
}

func TestSettingsActionIconsFollowThemeVariants(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)
	app.Preferences().SetStringList(sourcesKey, []string{"https://example.com/feed.xml"})

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})
	if view.title.TextSize != typographySettingsTitle.size || view.title.TextStyle != typographySettingsTitle.style {
		t.Errorf("settings title typography = size %v, style %+v; want %+v", view.title.TextSize, view.title.TextStyle, typographySettingsTitle)
	}
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		view.refreshTheme(variant)
		assertActionIconResource(t, view.addButton.icon.Resource, iconAddFeed, variant)
		assertActionIconResource(t, view.categoryAddButton.icon.Resource, iconAddFeed, variant)
		assertActionIconResource(t, view.submitButton.icon.Resource, iconAddFeed, variant)
		assertActionIconResource(t, view.cancelButton.icon.Resource, iconClose, variant)
		assertActionIconResource(t, view.backButton.iconResource, iconBack, variant)
		if got := view.backButton.backgroundColor(false, false); !settingsColorsEqual(got, color.Transparent) {
			t.Errorf("back button resting background in %v = %v, want transparent", variant, got)
		}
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
	if got, want := action.MinSize().Height, float32(40); got != want {
		t.Errorf("add-feed action height = %v, want a 40-point grouped row", got)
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

func TestSettingsExitActionUsesForegroundColor(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})

	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		view.refreshTheme(variant)
		want := color.NRGBAModel.Convert(NewTheme().Color(theme.ColorNameForeground, variant)).(color.NRGBA)
		if got := color.NRGBAModel.Convert(view.exitButton.label.Color).(color.NRGBA); got != want {
			t.Errorf("exit label color for variant %v = %v, want neutral foreground color %v", variant, got, want)
		}
	}
}

func TestSettingsExitActionUsesSubtleNeutralHover(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})
	view.exitButton.motionReduced = func() bool { return true }
	view.exitButton.MouseIn(nil)

	want := color.NRGBAModel.Convert(mixSettingsColors(
		systemColor(theme.ColorNameInputBackground),
		systemColor(theme.ColorNameForeground),
		0.06,
	)).(color.NRGBA)
	if got := color.NRGBAModel.Convert(view.exitButton.background.FillColor).(color.NRGBA); !colorsNearlyEqual(got, want, 4) {
		t.Errorf("exit hover color = %v, want subtle neutral tint %v", got, want)
	}

	view.addButton.motionReduced = func() bool { return true }
	view.addButton.MouseIn(nil)
	want = color.NRGBAModel.Convert(settingsHoverColor(currentThemeVariant())).(color.NRGBA)
	if got := color.NRGBAModel.Convert(view.addButton.background.FillColor).(color.NRGBA); !colorsNearlyEqual(got, want, 4) {
		t.Errorf("regular settings action hover color = %v, want shared neutral hover %v", got, want)
	}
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

func TestSettingsSourceListUsesGroupedCardAndTrailingAddAction(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)
	app.Preferences().SetBool(largerTextPreference, false)
	app.Preferences().SetString(textSizePreference, standardTextSize)
	app.Preferences().SetStringList(sourcesKey, []string{
		"https://one.example/feed.xml",
		"https://two.example/feed.xml",
	})
	app.Preferences().SetString(categoriesPreferenceKey, `[{"name":"Tecnologia","sources":["https://one.example/feed.xml"]}]`)

	view := newSourcesView(app, nil, nil)
	content := view.content(func() {}, func() {})
	wantColor := color.NRGBAModel.Convert(lineColor()).(color.NRGBA)
	if !hasRoundedSettingsSurface(view.rows) {
		t.Fatal("source list should be placed inside a rounded group surface")
	}
	if containsSeparator(content) {
		t.Error("settings content should use its themed canvas dividers, not default separators")
	}

	if got, want := len(view.rows.Objects), 1; got != want {
		t.Fatalf("source list card roots = %d, want one grouped card", got)
	}
	group, ok := view.rows.Objects[0].(*fyne.Container)
	if !ok || len(group.Objects) != 2 {
		t.Fatal("source group should stack a background and its rows")
	}
	rows, ok := group.Objects[1].(*fyne.Container)
	if !ok || len(rows.Objects) != 5 {
		t.Fatalf("source card rows = %#v, want two rows, dividers, and the add action", group.Objects[1])
	}
	if _, ok := rows.Objects[0].(*canvas.Rectangle); ok {
		t.Fatal("source list should not start with a divider")
	}
	for i, index := range []int{1, 3} {
		divider, ok := rows.Objects[index].(*canvas.Rectangle)
		if !ok {
			t.Fatalf("source divider %d = %#v, want a themed canvas rectangle", i, rows.Objects[index])
		}
		if got := color.NRGBAModel.Convert(divider.FillColor).(color.NRGBA); got != wantColor {
			t.Errorf("source divider %d color = %v, want %v", i, got, wantColor)
		}
		if got := divider.MinSize().Height; got != 1 {
			t.Errorf("source divider %d height = %v, want 1", i, got)
		}
	}
	firstSource := findAccessibleSettingsObject(view.rows, "Remover fonte one.example")
	secondSource := findAccessibleSettingsObject(view.rows, "Remover fonte two.example")
	addFeed := findAccessibleSettingsObject(view.rows, "Adicionar feed")
	if firstSource == nil || secondSource == nil || addFeed == nil {
		t.Fatal("source group should contain an accessible source row and add action")
	}
	if got, want := view.addButton.label.Text, "Adicionar feed"; got != want {
		t.Errorf("add-feed action label = %q, want %q without an ellipsis", got, want)
	}
	if got, want := rows.Objects[0].MinSize().Height, float32(40); got != want {
		t.Errorf("source row height = %v, want %v points", got, want)
	}
	if sourcePosition, sourceFound := canvasObjectPosition(view.rows, firstSource); !sourceFound {
		t.Fatal("source row is missing from its group")
	} else if addPosition, addFound := canvasObjectPosition(view.rows, addFeed); !addFound || addPosition <= sourcePosition {
		t.Errorf("add-feed action position = %d (found=%v), source row position = %d; want add action after rows", addPosition, addFound, sourcePosition)
	}
	view.rows.Resize(fyne.NewSize(342, view.rows.MinSize().Height))
	sourceLabel := findSettingsText(view.rows, "one.example")
	if sourceLabel == nil {
		t.Fatal("source group should contain the source hostname label")
	}
	labelParent := settingsLabelParent(view.rows, sourceLabel)
	if labelParent == nil {
		t.Fatal("source label should be inside a layout container")
	}
	if got, want := sourceLabel.Size().Width, labelParent.Size().Width; got != want {
		t.Errorf("source label width = %v, want the available row width %v", got, want)
	}
	wantLabelY := (labelParent.Size().Height - sourceLabel.Size().Height) / 2
	if got := sourceLabel.Position().Y; got != wantLabelY {
		t.Errorf("source label vertical position = %v, want centered at %v", got, wantLabelY)
	}
	categoryLabel := findSettingsText(view.rows, "Tecnologia")
	if categoryLabel == nil {
		t.Fatal("source group should show the source's category summary")
	}
	sourceRow := rows.Objects[0]
	categoryPosition, categoryFound := settingsObjectPosition(view.rows, categoryLabel)
	rowPosition, rowFound := settingsObjectPosition(view.rows, sourceRow)
	if !categoryFound || !rowFound {
		t.Fatal("category summary and source row should both have a layout position")
	}
	categoryCenterY := categoryPosition.Y + categoryLabel.Size().Height/2
	rowCenterY := rowPosition.Y + sourceRow.Size().Height/2
	if categoryCenterY != rowCenterY {
		t.Errorf("source category center Y = %v, want source row center Y %v", categoryCenterY, rowCenterY)
	}
	for _, sourceRow := range []struct {
		button fyne.CanvasObject
		index  int
	}{
		{button: firstSource, index: 0},
		{button: secondSource, index: 2},
	} {
		buttonPosition, buttonFound := settingsObjectPosition(view.rows, sourceRow.button)
		row := rows.Objects[sourceRow.index]
		rowPosition, rowFound := settingsObjectPosition(view.rows, row)
		if !buttonFound || !rowFound {
			t.Fatal("source delete button and row should both have a layout position")
		}
		buttonCenterY := buttonPosition.Y + sourceRow.button.Size().Height/2
		rowCenterY := rowPosition.Y + row.Size().Height/2
		if buttonCenterY != rowCenterY {
			t.Errorf("source delete button center Y = %v, want source row center Y %v", buttonCenterY, rowCenterY)
		}
		deleteButton, ok := sourceRow.button.(*toolbarButton)
		if !ok {
			t.Fatalf("source delete action = %T, want toolbar button", sourceRow.button)
		}
		iconPosition, iconFound := settingsObjectPosition(deleteButton.content, deleteButton.icon)
		if !iconFound {
			t.Fatal("source delete button should contain its icon")
		}
		iconCenterY := buttonPosition.Y + iconPosition.Y + deleteButton.icon.Size().Height/2
		if iconCenterY != rowCenterY {
			t.Errorf("source delete icon center Y = %v, want source row center Y %v", iconCenterY, rowCenterY)
		}
	}
	if got, want := view.addButton.MinSize().Height, float32(40); got != want {
		t.Errorf("add-feed action height = %v, want 40-point grouped row", got)
	}
}

func TestSettingsEmptySourceListAddsDividerAboveAddActionOnly(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})
	group := view.rows.Objects[0].(*fyne.Container)
	rows := group.Objects[1].(*fyne.Container)
	if got, want := len(rows.Objects), 3; got != want {
		t.Fatalf("empty source card rows = %d, want empty state, divider, and add action", got)
	}
	if _, ok := rows.Objects[0].(*canvas.Rectangle); ok {
		t.Fatal("empty source list should not start with a divider")
	}
	if _, ok := rows.Objects[1].(*canvas.Rectangle); !ok {
		t.Fatalf("divider above add action = %T, want themed canvas rectangle", rows.Objects[1])
	}
	if findSettingsText(view.rows, "Nenhuma fonte cadastrada.") == nil {
		t.Error("empty source list should retain its empty-state message")
	}
	if findAccessibleSettingsObject(view.rows, "Adicionar feed") == nil {
		t.Error("empty source list should retain the add-feed action")
	}
}

func settingsObjectPosition(root, target fyne.CanvasObject) (fyne.Position, bool) {
	if root == target {
		return root.Position(), true
	}
	container, ok := root.(*fyne.Container)
	if !ok {
		return fyne.Position{}, false
	}
	for _, child := range container.Objects {
		position, found := settingsObjectPosition(child, target)
		if found {
			return container.Position().Add(position), true
		}
	}
	return fyne.Position{}, false
}

func settingsObjectParent(root, target fyne.CanvasObject) (fyne.CanvasObject, bool) {
	container, ok := root.(*fyne.Container)
	if !ok {
		return nil, false
	}
	for _, child := range container.Objects {
		if child == target {
			return container, true
		}
		if parent, found := settingsObjectParent(child, target); found {
			return parent, true
		}
	}
	return nil, false
}

func settingsLabelParent(root, target fyne.CanvasObject) *fyne.Container {
	container, ok := root.(*fyne.Container)
	if !ok {
		return nil
	}
	for _, child := range container.Objects {
		if child == target {
			return container
		}
		if parent := settingsLabelParent(child, target); parent != nil {
			return parent
		}
	}
	return nil
}

func TestSettingsExitActionShowsPlatformShortcut(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)
	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})

	want := "Ctrl+Q"
	if runtime.GOOS == "darwin" {
		want = "⌘Q"
	}
	if got := view.exitButton.accessory.Text; got != want {
		t.Errorf("exit shortcut label = %q, want %q for %s", got, want, runtime.GOOS)
	}
	if got, want := view.exitButton.MinSize().Height, float32(40); got < want || got > want+0.5 {
		t.Errorf("exit action height = %v, want about %v points", got, want)
	}
	if got, want := view.exitButton.background.CornerRadius, float32(12); got != want {
		t.Errorf("exit action corner radius = %v, want %v points", got, want)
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

func TestSettingsAddFormInsetsAndVerticallyCentersControls(t *testing.T) {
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
	formPosition, found := settingsObjectPosition(view.rows, view.addForm)
	if !found {
		t.Fatal("add-feed form should be laid out inside the source card")
	}
	formSize := view.addForm.Size()
	controls := []struct {
		name   string
		object fyne.CanvasObject
	}{
		{"entry", view.entry},
		{"cancel", view.cancelButton},
		{"submit", view.submitButton},
	}
	var centerY float32
	for i, control := range controls {
		position, found := settingsObjectPosition(view.rows, control.object)
		if !found {
			t.Fatalf("add-feed %s control should be laid out", control.name)
		}
		size := control.object.Size()
		if position.X < formPosition.X+8 || position.X+size.Width > formPosition.X+formSize.Width-8 {
			t.Errorf("add-feed %s control bounds = [%v, %v], want at least 8 points of horizontal inset within the form", control.name, position.X, position.X+size.Width)
		}
		controlCenterY := position.Y + size.Height/2
		if i == 0 {
			centerY = controlCenterY
		} else if controlCenterY != centerY {
			t.Errorf("add-feed %s center Y = %v, want the entry center Y %v", control.name, controlCenterY, centerY)
		}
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
