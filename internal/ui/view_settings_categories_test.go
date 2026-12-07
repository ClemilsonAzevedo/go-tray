package ui

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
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
