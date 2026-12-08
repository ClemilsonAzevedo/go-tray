package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	fyneContainer "fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func TestSettingsTextSizeSelectorOffersThreeAccessibleChoices(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	content := view.content(func() {}, func() {})
	for _, choice := range []struct {
		label string
		value string
		scale float32
	}{
		{label: "Padrão", value: "standard", scale: 1},
		{label: "Grande", value: "large", scale: largerTextScale},
		{label: "Maior", value: "larger", scale: 1.4},
	} {
		label := choice.label
		if view.textSizeSelector.selected == choice.value {
			label += ", selecionado"
		}
		object := findAccessibleSettingsObject(content, label)
		if object == nil {
			t.Errorf("text-size selector is missing the %q option", label)
			continue
		}
		accessible := object.(fyne.Accessible)
		if got := accessible.AccessibilityRole(); got != fyne.AccessibleRoleButton {
			t.Errorf("%q role = %q, want button", choice.label, got)
		}
		tappable, ok := object.(interface{ Tapped(*fyne.PointEvent) })
		if !ok {
			t.Errorf("%q option is not actionable", choice.label)
			continue
		}
		tappable.Tapped(nil)
		if got := app.Preferences().String("text-size"); got != choice.value {
			t.Errorf("persisted text size = %q, want %q", got, choice.value)
		}
		if got, want := app.Settings().Theme().Size(typographyArticleTitleSizeName), typographyArticleTitle.size*choice.scale; got != want {
			t.Errorf("article title scale for %q = %v, want %v", choice.label, got, want)
		}
	}
}

func TestSettingsTextSizeSelectorSizesSegmentsToTheirLabels(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	selector := newSettingsTextSizeSelector(app, standardTextSize, nil)
	var expectedWidth float32
	for _, segment := range selector.segments {
		labelWidth := measuredTextWidth(segment.label.Text, segment.label.TextSize, segment.label.TextStyle)
		want := labelWidth + 2*settingsTextSizeSegmentHorizontalPadding
		if got := segment.MinSize().Width; got != want {
			t.Errorf("%q segment width = %v, want intrinsic width %v", segment.label.Text, got, want)
		}
		expectedWidth += want
	}
	expectedWidth += float32(len(selector.segments)-1)*settingsTextSizeSegmentGap + 2*settingsTextSizeTrackInset
	if got := selector.MinSize().Width; got != expectedWidth {
		t.Errorf("selector width = %v, want content-sized width %v", got, expectedWidth)
	}
}

func TestSettingsHeaderMatchesReferenceHeight(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})
	root := view.categoryRoot.(*fyne.Container)
	header := root.Objects[1]
	if got, want := header.MinSize().Height, float32(60); got != want {
		t.Errorf("settings header height = %v, want %v", got, want)
	}
}

func TestSettingsAddActionMatchesReferenceIconSpacing(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})
	action := view.categoryAddButton
	content := action.tappable.content
	content.Resize(fyne.NewSize(342, settingsListRowHeight))
	iconCell, iconFound := settingsObjectParent(content, action.icon)
	if !iconFound {
		t.Fatal("add-action icon should be inside a fixed-size cell")
	}
	if got, want := iconCell.MinSize().Width, float32(20); got != want {
		t.Errorf("add-action icon width = %v, want %v", got, want)
	}
	iconPosition, _ := settingsObjectPosition(content, iconCell)
	labelPosition, labelFound := settingsObjectPosition(content, action.label)
	if !labelFound {
		t.Fatal("add-action icon and label should have layout positions")
	}
	if got, want := labelPosition.X-iconPosition.X-iconCell.Size().Width, float32(10); got != want {
		t.Errorf("add-action icon-to-label gap = %v, want %v", got, want)
	}
}

func TestSettingsTextSizeSelectorHighlightsOnlyTheSelectedSegment(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	selector := newSettingsTextSizeSelector(app, standardTextSize, nil)
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		selector.refreshTheme(variant)
		foreground := systemColorForVariant(theme.ColorNameForeground, variant)
		for _, segment := range selector.segments {
			selected := segment.value == standardTextSize
			if selected {
				if settingsColorsEqual(segment.background.FillColor, color.Transparent) {
					t.Errorf("%s selected segment has no background", segment.value)
				}
				if !settingsColorsEqual(segment.label.Color, foreground) {
					t.Errorf("%s selected label color = %v, want foreground %v", segment.value, segment.label.Color, foreground)
				}
			} else {
				if !settingsColorsEqual(segment.background.FillColor, color.Transparent) {
					t.Errorf("%s inactive segment has highlighted background %v", segment.value, segment.background.FillColor)
				}
				if settingsColorsEqual(segment.label.Color, foreground) {
					t.Errorf("%s inactive label should be visually secondary", segment.value)
				}
			}
			if hoverColor := segment.tappable.hoverColor(); !settingsColorsEqual(hoverColor, expectedSettingsHoverColor(variant)) {
				t.Errorf("%s hover color = %v, want shared settings hover color %v", segment.value, hoverColor, expectedSettingsHoverColor(variant))
			}
		}
	}
}

func TestSettingsRowsAndDeleteActionsUseExitHoverColor(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)
	const source = "https://example.com/feed.xml"
	app.Preferences().SetStringList(sourcesKey, []string{source})
	if err := saveCategories(app.Preferences(), []newsCategory{{Name: "Cloud", Sources: []string{source}}}); err != nil {
		t.Fatalf("save categories: %v", err)
	}

	view := newSourcesView(app, nil, nil)
	content := view.content(func() {}, func() {})
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		view.refreshTheme(variant)
		want := expectedSettingsHoverColor(variant)
		for name, control := range map[string]*tappable{
			"exit":         view.exitButton.tappable,
			"add category": view.categoryAddButton.tappable,
			"text size":    view.textSizeSelector.segments[0].tappable,
		} {
			if got := control.hoverColor(); !settingsColorsEqual(got, want) {
				t.Errorf("%s hover color in %v = %v, want %v", name, variant, got, want)
			}
		}
		category := findAccessibleSettingsObject(content, "Editar categoria Cloud, 1 fonte").(*tappable)
		if got := category.hoverColor(); !settingsColorsEqual(got, want) {
			t.Errorf("category hover color in %v = %v, want %v", variant, got, want)
		}
		deleteButton := findAccessibleSettingsObject(content, "Remover fonte example.com").(*toolbarButton)
		if got := deleteButton.backgroundColor(true, false); !settingsColorsEqual(got, want) {
			t.Errorf("source delete hover color in %v = %v, want %v", variant, got, want)
		}
		view.showAddForm()
		if got := view.addButton.tappable.hoverColor(); !settingsColorsEqual(got, want) {
			t.Errorf("add source hover color in %v = %v, want %v", variant, got, want)
		}
		view.hideAddForm()
	}
}

func expectedSettingsHoverColor(variant fyne.ThemeVariant) color.Color {
	return mixSettingsColors(
		systemColorForVariant(theme.ColorNameInputBackground, variant),
		systemColorForVariant(theme.ColorNameForeground, variant),
		0.06,
	)
}

func TestSettingsTextSizeSelectorUsesContentSizedSegments(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	selector := newSettingsTextSizeSelector(app, standardTextSize, nil)
	const segmentHorizontalPadding = float32(10)
	const trackHorizontalPadding = float32(2)
	const segmentGap = float32(2)
	wantWidth := 2 * trackHorizontalPadding
	for index, segment := range selector.segments {
		wantSegmentWidth := segment.label.MinSize().Width + 2*segmentHorizontalPadding
		if got := segment.MinSize().Width; got != wantSegmentWidth {
			t.Errorf("%s segment width = %v, want text width plus horizontal insets %v", segment.value, got, wantSegmentWidth)
		}
		if segment.label.TextStyle.Bold {
			t.Errorf("%s segment label should use the same weight as the other options", segment.value)
		}
		wantWidth += wantSegmentWidth
		if index > 0 {
			wantWidth += segmentGap
		}
	}
	if got := selector.MinSize().Width; got != wantWidth {
		t.Errorf("selector width = %v, want content-sized segments and track insets totaling %v", got, wantWidth)
	}
}

func TestSettingsLayoutMatchesReferenceTypographyAndGroupedRows(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	sources := []string{
		"https://one.example/feed.xml",
		"https://two.example/feed.xml",
		"https://three.example/feed.xml",
		"https://four.example/feed.xml",
	}
	app.Preferences().SetStringList(sourcesKey, sources)
	if err := saveCategories(app.Preferences(), []newsCategory{
		{Name: "Cloud", Sources: []string{sources[0]}},
		{Name: "Engenharia"},
		{Name: "Go & Dev"},
	}); err != nil {
		t.Fatalf("save categories: %v", err)
	}

	view := newSourcesView(app, nil, nil)
	content := view.content(func() {}, func() {})
	for _, text := range []*canvas.Text{view.title} {
		if got, want := text.TextSize, float32(20); got != want {
			t.Errorf("%q size = %v, want %v", text.Text, got, want)
		}
	}
	for _, heading := range []*canvas.Text{view.accessibilityHeading, view.categoryHeading, view.heading} {
		if got, want := heading.TextSize, float32(12); got != want {
			t.Errorf("%q heading size = %v, want %v", heading.Text, got, want)
		}
	}
	for _, label := range []struct {
		root fyne.CanvasObject
		text string
		size float32
	}{
		{root: view.categoryRows, text: "Engenharia", size: 14},
		{root: view.categoryRows, text: "1 fonte", size: 13},
		{root: view.rows, text: "one.example", size: 14},
		{root: view.rows, text: "Cloud", size: 13},
	} {
		textObject := findSettingsText(label.root, label.text)
		if textObject == nil {
			t.Errorf("settings view is missing %q", label.text)
			continue
		}
		var got float32
		switch text := textObject.(type) {
		case *canvas.Text:
			got = text.TextSize
		case *widget.Label:
			got = app.Settings().Theme().Size(text.SizeName)
		}
		if got != label.size {
			t.Errorf("%q size = %v, want %v", label.text, got, label.size)
		}
	}
	if got, want := view.categoryRows.MinSize().Height, float32(163); got != want {
		t.Errorf("category group height = %v, want %v", got, want)
	}
	if got, want := view.rows.MinSize().Height, float32(204); got != want {
		t.Errorf("source group height = %v, want %v", got, want)
	}
	if content == nil {
		t.Fatal("settings content should be available")
	}
}

func findSettingsText(root fyne.CanvasObject, text string) fyne.CanvasObject {
	switch object := root.(type) {
	case *canvas.Text:
		if object.Text == text {
			return object
		}
	case *widget.Label:
		if object.Text == text {
			return object
		}
	case *fyne.Container:
		for _, child := range object.Objects {
			if label := findSettingsText(child, text); label != nil {
				return label
			}
		}
	case *fyneContainer.Scroll:
		return findSettingsText(object.Content, text)
	case *tappable:
		return findSettingsText(object.content, text)
	case *settingsAction:
		return findSettingsText(object.tappable.content, text)
	}
	return nil
}

func TestSettingsAccessibilityTextSizeUsesThemeAwareInsetCard(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	content := view.content(func() {}, func() {})
	card, background := findSettingsCardContaining(content, view.textSizeSelector)
	if card == nil {
		t.Fatal("accessibility label and text-size selector should share a rounded card")
	}
	if label := findSettingsWidgetLabel(card.Objects[1], "Tamanho do texto"); label == nil {
		t.Fatal("text-size label should be inside the card with the selector")
	}

	cardContent := card.Objects[1].(*fyne.Container)
	row := cardContent.Objects[0]
	if got, want := cardContent.MinSize().Width-row.MinSize().Width, float32(28); got != want {
		t.Errorf("card horizontal insets = %v, want %v", got, want)
	}

	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		view.refreshTheme(variant)
		want := mixSettingsColors(
			systemColorForVariant(theme.ColorNameBackground, variant),
			systemColorForVariant(theme.ColorNameForeground, variant),
			0.08,
		)
		if !settingsColorsEqual(background.FillColor, want) {
			t.Errorf("card background for variant %v = %v, want %v", variant, background.FillColor, want)
		}
	}
}

func findSettingsCardContaining(root, target fyne.CanvasObject) (*fyne.Container, *canvas.Rectangle) {
	switch object := root.(type) {
	case *fyne.Container:
		if len(object.Objects) == 2 && settingsTreeContains(object.Objects[1], target) {
			if background, ok := object.Objects[0].(*canvas.Rectangle); ok && background.CornerRadius > 0 {
				return object, background
			}
		}
		for _, child := range object.Objects {
			if card, background := findSettingsCardContaining(child, target); card != nil {
				return card, background
			}
		}
	case *fyneContainer.Scroll:
		return findSettingsCardContaining(object.Content, target)
	}
	return nil, nil
}

func settingsTreeContains(root, target fyne.CanvasObject) bool {
	if root == target {
		return true
	}
	switch object := root.(type) {
	case *fyne.Container:
		for _, child := range object.Objects {
			if settingsTreeContains(child, target) {
				return true
			}
		}
	case *fyneContainer.Scroll:
		return settingsTreeContains(object.Content, target)
	}
	return false
}

func settingsColorsEqual(first, second color.Color) bool {
	return color.NRGBAModel.Convert(first).(color.NRGBA) == color.NRGBAModel.Convert(second).(color.NRGBA)
}

func TestSettingsSourceRowsOnlyExposeAccessibleDeleteActions(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)
	const source = "https://example.com/feed.xml"
	app.Preferences().SetStringList(sourcesKey, []string{source})
	if err := saveCategories(app.Preferences(), []newsCategory{{Name: "Cloud", Sources: []string{source}}}); err != nil {
		t.Fatalf("save categories: %v", err)
	}

	view := newSourcesView(app, nil, nil)
	content := view.content(func() {}, func() {})
	if got := findAccessibleSettingsObject(content, "Editar fonte example.com"); got != nil {
		t.Fatal("source list should not expose an edit action")
	}
	deleteButton := findAccessibleSettingsObject(content, "Remover fonte example.com")
	if deleteButton == nil {
		t.Fatal("source list is missing an accessible delete action")
	}
	if got := deleteButton.(fyne.Accessible).AccessibilityRole(); got != fyne.AccessibleRoleButton {
		t.Fatalf("source delete role = %q, want button", got)
	}
	button, ok := deleteButton.(*toolbarButton)
	if !ok {
		t.Fatal("source delete action should use an accessible icon button")
	}
	button.Tapped(nil)
	if got := app.Preferences().StringList(sourcesKey); len(got) != 0 {
		t.Errorf("sources after deleting the feed = %v, want none", got)
	}
	if got := loadCategories(app.Preferences()); len(got) != 1 || len(got[0].Sources) != 0 {
		t.Errorf("category memberships after deleting the feed = %#v, want the category without feeds", got)
	}
}

func TestSettingsTextSizeKeepsPopoverSizeFixed(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	content := view.content(func() {}, func() {})
	window := test.NewTempWindow(t, content)
	window.Resize(fyne.NewSize(popoverWidth, popoverHeight))
	window.SetFixedSize(true)
	window.Show()
	want := fyne.NewSize(popoverWidth, popoverHeight)
	for _, size := range []string{largeTextSize, largerTextSize, standardTextSize} {
		view.setTextSize(size)
		view.refreshTypography()
		if got := content.MinSize().Width; got > popoverWidth {
			t.Errorf("popover content minimum width for text size %q = %v, want at most %v", size, got, popoverWidth)
		}
		if got := window.Canvas().Size(); got != want {
			t.Errorf("popover size for text size %q = %v, want fixed size %v", size, got, want)
		}
	}
}

func TestSettingsSourceListAndCategoryListUseGroupedCards(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)
	app.Preferences().SetStringList(sourcesKey, []string{"https://example.com/feed.xml"})
	if err := saveCategories(app.Preferences(), []newsCategory{{Name: "Cloud"}}); err != nil {
		t.Fatalf("save categories: %v", err)
	}

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})
	for name, group := range map[string]fyne.CanvasObject{
		"categories": view.categoryRows,
		"sources":    view.rows,
	} {
		if !hasRoundedSettingsSurface(group) {
			t.Errorf("%s list is not placed inside a rounded group surface", name)
		}
	}
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		view.refreshTheme(variant)
		want := mixSettingsColors(
			systemColorForVariant(theme.ColorNameBackground, variant),
			systemColorForVariant(theme.ColorNameForeground, variant),
			0.08,
		)
		for name, group := range map[string]fyne.CanvasObject{
			"categories": view.categoryRows,
			"sources":    view.rows,
		} {
			card := group.(*fyne.Container).Objects[0].(*fyne.Container)
			background := card.Objects[0].(*canvas.Rectangle)
			if !settingsColorsEqual(background.FillColor, want) {
				t.Errorf("%s surface for variant %v = %v, want contrasting color %v", name, variant, background.FillColor, want)
			}
			if settingsColorsEqual(background.FillColor, systemColorForVariant(theme.ColorNameBackground, variant)) {
				t.Errorf("%s surface for variant %v should differ from the main settings background", name, variant)
			}
		}
	}
	if findAccessibleSettingsObject(view.categoryRows, "Nova categoria") == nil {
		t.Error("category group should contain its add-category action")
	}
	if findAccessibleSettingsObject(view.rows, "Adicionar feed") == nil {
		t.Error("source group should contain its add-feed action")
	}
}

func findAccessibleSettingsObject(root fyne.CanvasObject, label string) fyne.CanvasObject {
	if accessible, ok := root.(fyne.Accessible); ok && accessible.AccessibilityLabel() == label {
		return root
	}
	switch object := root.(type) {
	case *fyne.Container:
		for _, child := range object.Objects {
			if found := findAccessibleSettingsObject(child, label); found != nil {
				return found
			}
		}
	case *fyneContainer.Scroll:
		return findAccessibleSettingsObject(object.Content, label)
	case *settingsTextSizeSelector:
		for _, segment := range object.segments {
			if found := findAccessibleSettingsObject(segment, label); found != nil {
				return found
			}
		}
	case *settingsTextSizeSegment:
		return findAccessibleSettingsObject(object.tappable.content, label)
	case *settingsAction:
		return findAccessibleSettingsObject(object.tappable.content, label)
	case *tappable:
		return findAccessibleSettingsObject(object.content, label)
	}
	return nil
}

func hasRoundedSettingsSurface(root fyne.CanvasObject) bool {
	group, ok := root.(*fyne.Container)
	if !ok {
		return false
	}
	for _, child := range group.Objects {
		stack, ok := child.(*fyne.Container)
		if !ok || len(stack.Objects) < 2 {
			continue
		}
		background, ok := stack.Objects[0].(*canvas.Rectangle)
		if ok && background.CornerRadius > 0 {
			return true
		}
	}
	return false
}
