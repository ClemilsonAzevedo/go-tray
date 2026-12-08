package ui

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

func TestCategoryEditorSavesSelectedSources(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	sources := []string{"https://aws.example/feed.xml", "https://cloud.example/rss"}
	var saved newsCategory
	editor := newCategoryEditorView(
		app,
		newsCategory{Name: "Cloud", Sources: []string{sources[0]}},
		false,
		sources,
		[]newsCategory{{Name: "Cloud"}, {Name: "Engenharia"}},
		func() {},
		func(category newsCategory) { saved = category },
		func(string) {},
	)

	if !editor.sourceSwitches[sources[0]].checked || editor.sourceSwitches[sources[1]].checked {
		t.Fatal("editor did not initialize switches from the category's saved source list")
	}
	editor.nameEntry.SetText("Cloud e Engenharia")
	editor.sourceSwitches[sources[1]].setChecked(true)
	editor.save()

	if saved.Name != "Cloud e Engenharia" || !slices.Equal(saved.Sources, sources) {
		t.Errorf("saved category = %#v, want both sources in configured order", saved)
	}
}

func TestCategoryEditorDeleteActionUsesAppErrorColor(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	editor := newCategoryEditorView(
		app,
		newsCategory{Name: "Cloud"},
		false,
		nil,
		nil,
		func() {},
		func(newsCategory) {},
		func(string) {},
	)
	editor.content(app.Settings().ThemeVariant())
	settings := newSourcesView(app, nil, nil)
	settings.content(func() {}, func() {})

	for _, tc := range []struct {
		name       string
		action     *settingsAction
		labelColor fyne.ThemeColorName
	}{
		{name: "delete", action: editor.deleteButton, labelColor: theme.ColorNameError},
		{name: "save", action: editor.saveButton, labelColor: theme.ColorNameForeground},
	} {
		if tc.action.labelColor != tc.labelColor {
			t.Errorf("%s label color = %q, want %q", tc.name, tc.action.labelColor, tc.labelColor)
		}
		if !settingsColorsEqual(tc.action.label.Color, systemColorForVariant(tc.labelColor, app.Settings().ThemeVariant())) {
			t.Errorf("%s label color = %v, want the app theme color %q", tc.name, tc.action.label.Color, tc.labelColor)
		}
		if !tc.action.hasSurface {
			t.Errorf("%s action should retain the settings surface", tc.name)
		}
		if !settingsColorsEqual(tc.action.tappable.restColor, settings.exitButton.tappable.restColor) {
			t.Errorf("%s resting surface = %v, want exit-button surface %v", tc.name, tc.action.tappable.restColor, settings.exitButton.tappable.restColor)
		}
		if !settingsColorsEqual(tc.action.tappable.hoverColor(), settings.exitButton.tappable.hoverColor()) {
			t.Errorf("%s hover color = %v, want exit-button hover %v", tc.name, tc.action.tappable.hoverColor(), settings.exitButton.tappable.hoverColor())
		}
	}
}

func TestCategoryEditorActionButtonsFillFooterWidth(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	for _, isNew := range []bool{false, true} {
		t.Run(map[bool]string{false: "existing category", true: "new category"}[isNew], func(t *testing.T) {
			category := newsCategory{Name: "Cloud"}
			if isNew {
				category = newsCategory{}
			}
			editor := newCategoryEditorView(
				app,
				category,
				isNew,
				nil,
				nil,
				func() {},
				func(newsCategory) {},
				func(string) {},
			)
			content := editor.content(theme.VariantLight)
			content.Resize(fyne.NewSize(popoverWidth, popoverHeight))

			if isNew {
				if got, want := editor.saveButton.Size().Width, popoverWidth-float32(28); got != want {
					t.Errorf("new-category save button width = %v, want full footer width %v", got, want)
				}
				return
			}

			if got, want := editor.saveButton.Size().Width, editor.deleteButton.Size().Width; got != want {
				t.Errorf("edit action widths = save %v and delete %v, want equal halves", got, want)
			}
			deletePosition, deleteFound := settingsObjectPosition(content, editor.deleteButton)
			savePosition, saveFound := settingsObjectPosition(content, editor.saveButton)
			if !deleteFound || !saveFound {
				t.Fatal("edit footer should contain both action buttons")
			}
			if deletePosition.X >= savePosition.X {
				t.Errorf("delete button starts at %v, want it before save at %v", deletePosition.X, savePosition.X)
			}
		})
	}
}

func TestCategoryEditorUsesSentenceCaseSourceCount(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	editor := newCategoryEditorView(
		app,
		newsCategory{Name: "Cloud"},
		false,
		[]string{"https://example.com/feed.xml"},
		nil,
		func() {},
		func(newsCategory) {},
		func(string) {},
	)
	if got, want := editor.selectedCount.Text, "Fontes · 0 selecionadas"; got != want {
		t.Errorf("source count heading = %q, want %q", got, want)
	}
}

func TestCategoryEditorSourceDetailsAlignWithSwitch(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	const sourceURL = "https://aws.example/feed.xml"
	for _, isNew := range []bool{true, false} {
		t.Run(map[bool]string{true: "new category", false: "existing category"}[isNew], func(t *testing.T) {
			category := newsCategory{Name: "Cloud"}
			if isNew {
				category = newsCategory{}
			}
			editor := newCategoryEditorView(app, category, isNew, []string{sourceURL}, nil,
				func() {}, func(newsCategory) {}, func(string) {},
			)
			row := editor.sourceRows.Objects[0]
			if got, maximum := row.MinSize().Height, float32(50); got > maximum {
				t.Errorf("source row minimum height = %v, want at most %v points", got, maximum)
			}
			row.Resize(fyne.NewSize(342, row.MinSize().Height))

			nameLabel := findSettingsText(row, "aws.example")
			urlLabel := findSettingsText(row, sourceURL)
			if nameLabel == nil || urlLabel == nil {
				t.Fatal("source row should show both its name and URL")
			}
			namePosition, nameFound := settingsObjectPosition(row, nameLabel)
			urlPosition, urlFound := settingsObjectPosition(row, urlLabel)
			switchPosition, switchFound := settingsObjectPosition(row, editor.sourceSwitches[sourceURL])
			if !nameFound || !urlFound || !switchFound {
				t.Fatal("source name, URL, and switch should have layout positions")
			}
			if namePosition.X != urlPosition.X {
				t.Errorf("source URL begins at x=%v, want it aligned with the name at x=%v", urlPosition.X, namePosition.X)
			}
			if got, want := namePosition.X, float32(8); got != want {
				t.Errorf("source row left padding = %v, want %v", got, want)
			}
			gotVerticalOverlap := namePosition.Y + nameLabel.Size().Height - urlPosition.Y
			if gotVerticalOverlap < 4 {
				t.Errorf("source name and URL overlap vertically by %v px, want at least 4 px", gotVerticalOverlap)
			}
			if got, want := switchPosition.X-(namePosition.X+nameLabel.Size().Width), float32(8); got != want {
				t.Errorf("source label to switch gap = %v, want %v", got, want)
			}
			if got, want := row.Size().Width-(switchPosition.X+editor.sourceSwitches[sourceURL].Size().Width), float32(8); got != want {
				t.Errorf("source row right padding = %v, want %v", got, want)
			}
			for field, object := range map[string]fyne.CanvasObject{"source name": nameLabel, "source URL": urlLabel} {
				label, ok := object.(*widget.Label)
				if !ok {
					t.Fatalf("%s should use a text label, got %T", field, object)
				}
				if label.Wrapping != fyne.TextWrapOff || label.Truncation != fyne.TextTruncateEllipsis {
					t.Errorf("%s wrapping/truncation = %v/%v, want no wrapping and ellipsis", field, label.Wrapping, label.Truncation)
				}
			}

			if got, want := switchPosition.Y+editor.sourceSwitches[sourceURL].Size().Height/2, row.Position().Y+row.Size().Height/2; got != want {
				t.Errorf("switch center Y = %v, want row center %v", got, want)
			}
		})
	}
}

func TestCategorySourceDescriptionShowsNameAndURLOnce(t *testing.T) {
	const sourceURL = "https://aws.example/feed.xml?format=rss"

	t.Run("without cached feed name", func(t *testing.T) {
		app := test.NewApp()
		t.Cleanup(app.Quit)

		name, source := categorySourceDescription(app, sourceURL)
		if name != "aws.example" || source != sourceURL {
			t.Errorf("source description = (%q, %q), want (%q, %q)", name, source, "aws.example", sourceURL)
		}
	})

	t.Run("with cached feed name", func(t *testing.T) {
		app := test.NewApp()
		t.Cleanup(app.Quit)
		if err := saveArticleSnapshot(app.Preferences(), articleSnapshot{Articles: []news.Article{{
			Source:    "AWS Architecture Blog",
			SourceURL: sourceURL,
		}}}); err != nil {
			t.Fatalf("save article snapshot: %v", err)
		}

		name, source := categorySourceDescription(app, sourceURL)
		if name != "AWS Architecture Blog" || source != sourceURL {
			t.Errorf("source description = (%q, %q), want (%q, %q)", name, source, "AWS Architecture Blog", sourceURL)
		}
	})
}

func TestCategorySourceDescriptionUsesArticleNameWhenSourceURLIsMissing(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	const sourceURL = "https://godaily.com/feed.xml"
	if err := saveArticleSnapshot(app.Preferences(), articleSnapshot{Articles: []news.Article{{
		Source: "GODAILY",
		Link:   "https://godaily.com/articles/go-release",
	}}}); err != nil {
		t.Fatalf("save article snapshot: %v", err)
	}

	name, source := categorySourceDescription(app, sourceURL)
	if name != "GODAILY" || source != sourceURL {
		t.Errorf("source description = (%q, %q), want (%q, %q)", name, source, "GODAILY", sourceURL)
	}
}

func TestCategorySourceSwitchUsesCompactDimensions(t *testing.T) {
	switchView := newSourceCategorySwitch("Cloud", "AWS Architecture Blog", false, nil)
	if got, want := switchView.MinSize(), fyne.NewSize(40, 24); got != want {
		t.Errorf("source switch size = %v, want %v", got, want)
	}
}

func TestCategoryRowUsesRightChevronActionIcon(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	row := view.categoryRow(newsCategory{Name: "Cloud"}, theme.VariantDark)
	icon := findSettingsCanvasImage(row)
	if icon == nil {
		t.Fatal("category row should display a themed chevron icon")
	}
	want := iconForAction(iconChevronRight, theme.VariantDark)
	if icon.Resource.Name() != want.Name() {
		t.Errorf("category navigation icon = %q, want right chevron %q", icon.Resource.Name(), want.Name())
	}
}

func TestCategoryRowContentsAreInsetAndVerticallyCentered(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := newSourcesView(app, nil, nil)
	row := view.categoryRow(newsCategory{Name: "Cloud"}, theme.VariantDark).(*tappable)
	row.Resize(fyne.NewSize(342, settingsListRowHeight))

	icon := findSettingsCanvasImage(row)
	if icon == nil {
		t.Fatal("category row should display a themed chevron icon")
	}
	iconPosition, found := settingsObjectPosition(row.content, icon)
	if !found {
		t.Fatal("category chevron should have a layout position")
	}
	if got, want := iconPosition.X+icon.Size().Width, row.content.Size().Width-14; got != want {
		t.Errorf("category chevron right edge = %v, want 14-point inset at %v", got, want)
	}

	for _, text := range []string{"Cloud", "0 fontes"} {
		label := findSettingsText(row, text)
		if label == nil {
			t.Fatalf("category row should display %q", text)
		}
		position, found := settingsObjectPosition(row.content, label)
		if !found {
			t.Fatalf("category label %q should have a layout position", text)
		}
		if got, want := position.Y+label.Size().Height/2, settingsListRowHeight/2; got != want {
			t.Errorf("category label %q center Y = %v, want %v", text, got, want)
		}
	}
	if got, want := iconPosition.Y+icon.Size().Height/2, settingsListRowHeight/2; got != want {
		t.Errorf("category chevron center Y = %v, want %v", got, want)
	}
}

func findSettingsCanvasImage(root fyne.CanvasObject) *canvas.Image {
	switch object := root.(type) {
	case *canvas.Image:
		return object
	case *fyne.Container:
		for _, child := range object.Objects {
			if image := findSettingsCanvasImage(child); image != nil {
				return image
			}
		}
	case *tappable:
		return findSettingsCanvasImage(object.content)
	}
	return nil
}

func TestCategoryEditorRejectsBlankAndDuplicateNames(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	for _, testCase := range []struct {
		name string
		want string
	}{
		{name: "   ", want: "Informe um nome para a categoria."},
		{name: "engenharia", want: "Já existe uma categoria com esse nome."},
	} {
		t.Run(testCase.want, func(t *testing.T) {
			saved := false
			editor := newCategoryEditorView(
				app,
				newsCategory{Name: "Cloud"},
				true,
				nil,
				[]newsCategory{{Name: "Cloud"}, {Name: "Engenharia"}},
				func() {},
				func(newsCategory) { saved = true },
				func(string) {},
			)
			editor.nameEntry.SetText(testCase.name)
			editor.save()

			if saved {
				t.Fatal("editor saved an invalid category name")
			}
			if got := editor.status.Text; got != testCase.want {
				t.Errorf("validation message = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestCategorySourceSwitchHasAccessibleToggleLabel(t *testing.T) {
	switchView := newSourceCategorySwitch("Cloud", "AWS Architecture Blog", true, nil)
	if got, want := switchView.AccessibilityLabel(), "AWS Architecture Blog: ativada na categoria Cloud"; got != want {
		t.Errorf("switch accessibility label = %q, want %q", got, want)
	}
	if got, want := switchView.AccessibilityRole(), fyne.AccessibleRoleButton; got != want {
		t.Errorf("switch accessibility role = %q, want %q", got, want)
	}
	switchView.setChecked(false)
	if got, want := switchView.AccessibilityLabel(), "AWS Architecture Blog: desativada na categoria Cloud"; got != want {
		t.Errorf("updated switch accessibility label = %q, want %q", got, want)
	}
}

func TestRemovingSourceUpdatesCategoryMemberships(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)
	removedSource := "https://aws.example/feed.xml"
	remainingSource := "https://cloud.example/rss"
	app.Preferences().SetStringList(sourcesKey, []string{removedSource, remainingSource})
	if err := saveCategories(app.Preferences(), []newsCategory{
		{Name: "Cloud", Sources: []string{removedSource, remainingSource}},
		{Name: "Engenharia", Sources: []string{removedSource}},
	}); err != nil {
		t.Fatalf("save categories: %v", err)
	}

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})
	view.removeSource(removedSource)

	got := loadCategories(app.Preferences())
	if len(got) != 2 || !slices.Equal(got[0].Sources, []string{remainingSource}) || len(got[1].Sources) != 0 {
		t.Errorf("category memberships after removing source = %#v", got)
	}
}

func TestSettingsCategoryAndSourceGroupsMatchReferenceHeights(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	sources := []string{
		"https://one.example/feed",
		"https://two.example/feed",
		"https://three.example/feed",
		"https://four.example/feed",
	}
	app.Preferences().SetStringList(sourcesKey, sources)
	if err := saveCategories(app.Preferences(), []newsCategory{
		{Name: "Engenharia", Sources: sources[:3]},
		{Name: "Cloud", Sources: sources[:2]},
		{Name: "Go & Dev", Sources: sources[:2]},
	}); err != nil {
		t.Fatalf("save categories: %v", err)
	}

	view := newSourcesView(app, nil, nil)
	view.content(func() {}, func() {})

	categoryCard := view.categoryRows.Objects[0].(*fyne.Container)
	categoryRows := categoryCard.Objects[1]
	if got, want := categoryRows.MinSize().Height, float32(163); got != want {
		t.Errorf("category group height = %v, want %v", got, want)
	}
	sourceCard := view.rows.Objects[0].(*fyne.Container)
	sourceRows := sourceCard.Objects[1]
	if got, want := sourceRows.MinSize().Height, float32(204); got != want {
		t.Errorf("source group height = %v, want %v", got, want)
	}
}

func TestSettingsTextActionsAlignTheirLabels(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	settings := newSourcesView(app, nil, nil)
	settings.content(func() {}, func() {})
	editor := newCategoryEditorView(
		app,
		newsCategory{Name: "Cloud"},
		false,
		nil,
		nil,
		func() {},
		func(newsCategory) {},
		func(string) {},
	)
	editor.content(app.Settings().ThemeVariant())

	for _, tc := range []struct {
		name   string
		action *settingsAction
	}{
		{name: "add feed", action: settings.addButton},
		{name: "add category", action: settings.categoryAddButton},
		{name: "quit", action: settings.exitButton},
		{name: "delete category", action: editor.deleteButton},
		{name: "save category", action: editor.saveButton},
	} {
		content := tc.action.tappable.content
		content.Resize(fyne.NewSize(300, 44))
		position, found := settingsObjectPosition(content, tc.action.label)
		if !found {
			t.Fatalf("%s label should be present in its button", tc.name)
		}
		contentStart := position.X
		contentEnd := position.X + tc.action.label.Size().Width
		if tc.action.icon != nil {
			iconCell, iconFound := settingsObjectParent(content, tc.action.icon)
			if !iconFound {
				t.Fatalf("%s icon cell should be present in its button", tc.name)
			}
			iconPosition, _ := settingsObjectPosition(content, iconCell)
			contentStart = min(contentStart, iconPosition.X)
			contentEnd = max(contentEnd, iconPosition.X+iconCell.Size().Width)
		}
		if tc.name == "quit" {
			if got, want := contentStart, settingsActionHorizontalPadding; got != want {
				t.Errorf("quit label starts at x=%v, want left padding %v", got, want)
			}
			continue
		}
		center := (contentStart + contentEnd) / 2
		if difference := center - content.Size().Width/2; difference < -0.5 || difference > 0.5 {
			t.Errorf("%s content center = %v, want button center %v", tc.name, center, content.Size().Width/2)
		}
	}
}
