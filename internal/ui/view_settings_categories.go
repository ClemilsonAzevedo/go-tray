package ui

import (
	"image/color"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type categoryEditorView struct {
	originalName   string
	isNew          bool
	nameEntry      *widget.Entry
	status         *widget.Label
	selectedCount  *canvas.Text
	sourceRows     *fyne.Container
	sourceOrder    []string
	sourceDomains  map[string]string
	sourceSwitches map[string]*sourceCategorySwitch
	deleteButton   *widget.Button
	saveButton     *widget.Button
	backButton     *toolbarButton
	categories     []newsCategory
	onBack         func()
	onSave         func(newsCategory)
	onDelete       func(string)
}

func newCategoryEditorView(
	app fyne.App,
	category newsCategory,
	isNew bool,
	sources []string,
	categories []newsCategory,
	onBack func(),
	onSave func(newsCategory),
	onDelete func(string),
) *categoryEditorView {
	editor := &categoryEditorView{
		originalName:   category.Name,
		isNew:          isNew,
		nameEntry:      widget.NewEntry(),
		status:         widget.NewLabel(""),
		selectedCount:  canvas.NewText("", systemColor(theme.ColorNameDisabled)),
		sourceRows:     container.NewVBox(),
		sourceOrder:    append([]string(nil), sources...),
		sourceDomains:  make(map[string]string, len(sources)),
		sourceSwitches: make(map[string]*sourceCategorySwitch, len(sources)),
		categories:     categories,
		onBack:         onBack,
		onSave:         onSave,
		onDelete:       onDelete,
	}
	editor.nameEntry.SetText(category.Name)
	editor.nameEntry.SetPlaceHolder("Nome da categoria")
	editor.nameEntry.OnChanged = func(name string) {
		editor.setStatus("")
		for _, sourceSwitch := range editor.sourceSwitches {
			sourceSwitch.categoryName = name
			sourceSwitch.Refresh()
		}
	}
	editor.status.Importance = widget.DangerImportance
	editor.status.Hide()
	selectedSources := make(map[string]struct{}, len(category.Sources))
	for _, source := range category.Sources {
		selectedSources[source] = struct{}{}
	}
	for _, source := range sources {
		_, checked := selectedSources[source]
		sourceName, domain := categorySourceDescription(app, source)
		editor.sourceDomains[source] = domain
		sourceSwitch := newSourceCategorySwitch(category.Name, sourceName, checked, func(bool) { editor.updateSelectedCount() })
		editor.sourceSwitches[source] = sourceSwitch
	}
	editor.rebuildSourceRows(currentThemeVariant())
	editor.updateSelectedCount()
	return editor
}

func (v *categoryEditorView) content(variant fyne.ThemeVariant) fyne.CanvasObject {
	titleText := "Editar categoria"
	if v.isNew {
		titleText = "Nova categoria"
	}
	title := canvas.NewText(titleText, systemColorForVariant(theme.ColorNameForeground, variant))
	applyTypography(title, typographyScreenTitle)
	v.backButton = newToolbarButton(iconForAction(iconBack, variant), false, v.onBack, "Voltar às categorias")
	header := container.New(
		layout.NewCustomPaddedLayout(8, 8, 14, 14),
		container.New(layout.NewCustomPaddedHBoxLayout(10), v.backButton, title),
	)

	nameHeading := categorySectionHeading("NOME", variant)
	v.selectedCount.Color = systemColorForVariant(articleMetadataSecondaryColorName, variant)
	v.selectedCount.Refresh()
	sourcesHeading := container.NewBorder(nil, nil, nil, nil, v.selectedCount)
	v.rebuildSourceRows(variant)
	sourceCard := categoryCard(v.sourceRows, variant)
	bodyContent := container.New(layout.NewCustomPaddedVBoxLayout(8),
		nameHeading,
		v.nameEntry,
		sourcesHeading,
		sourceCard,
		v.status,
	)
	body := container.NewVScroll(container.New(layout.NewCustomPaddedLayout(4, 4, 14, 14), bodyContent))

	v.deleteButton = widget.NewButton("Excluir", func() { v.delete() })
	v.deleteButton.Importance = widget.LowImportance
	if v.isNew {
		v.deleteButton.Hide()
	}
	v.saveButton = widget.NewButton("Salvar categoria", v.save)
	v.saveButton.Importance = widget.HighImportance
	footer := container.New(
		layout.NewCustomPaddedLayout(14, 14, 14, 14),
		container.NewHBox(v.deleteButton, layout.NewSpacer(), v.saveButton),
	)
	return container.NewBorder(header, footer, nil, nil, body)
}

func (v *categoryEditorView) rebuildSourceRows(variant fyne.ThemeVariant) {
	v.sourceRows.Objects = nil
	for _, source := range v.sourceOrder {
		sourceSwitch := v.sourceSwitches[source]
		sourceSwitch.refreshVisuals()
		sourceSwitch.Refresh()
		v.sourceRows.Add(v.sourceRow(sourceSwitch.sourceName, v.sourceDomains[source], sourceSwitch, variant))
	}
	if len(v.sourceOrder) == 0 {
		v.sourceRows.Add(v.emptySourcesMessage(variant))
	}
	v.sourceRows.Refresh()
}

func (v *categoryEditorView) sourceRow(name, domain string, sourceSwitch *sourceCategorySwitch, variant fyne.ThemeVariant) fyne.CanvasObject {
	nameLabel := labelWithTypography(name, fyne.TextAlignLeading, typographyState)
	domainLabel := labelWithTypography(domain, fyne.TextAlignLeading, typographyMetadata)
	text := container.NewVBox(nameLabel, domainLabel)
	row := container.NewBorder(nil, nil, nil, sourceSwitch, container.New(layout.NewCustomPaddedLayout(8, 8, 14, 14), text))
	if len(v.sourceRows.Objects) == 0 {
		return row
	}
	return container.NewVBox(categoryDivider(variant), row)
}

func (v *categoryEditorView) emptySourcesMessage(variant fyne.ThemeVariant) fyne.CanvasObject {
	message := canvas.NewText("Nenhuma fonte cadastrada.", systemColorForVariant(articleMetadataSecondaryColorName, variant))
	applyTypography(message, typographyState)
	return container.NewPadded(message)
}

func (v *categoryEditorView) updateSelectedCount() {
	count := 0
	for _, sourceSwitch := range v.sourceSwitches {
		if sourceSwitch.checked {
			count++
		}
	}
	selectedLabel := "selecionadas"
	if count == 1 {
		selectedLabel = "selecionada"
	}
	v.selectedCount.Text = "FONTES · " + strconv.Itoa(count) + " " + selectedLabel
	applyTypography(v.selectedCount, typographyMetadata)
	v.selectedCount.Refresh()
}

func (v *categoryEditorView) save() {
	name := strings.TrimSpace(v.nameEntry.Text)
	if name == "" {
		v.setStatus("Informe um nome para a categoria.")
		return
	}
	for _, category := range v.categories {
		if category.Name != v.originalName && strings.EqualFold(strings.TrimSpace(category.Name), name) {
			v.setStatus("Já existe uma categoria com esse nome.")
			return
		}
	}

	sources := make([]string, 0, len(v.sourceSwitches))
	for _, source := range v.sourceOrder {
		sourceSwitch := v.sourceSwitches[source]
		if sourceSwitch.checked {
			sources = append(sources, source)
		}
	}
	if v.onSave != nil {
		v.onSave(newsCategory{Name: name, Sources: sources})
	}
}

func (v *categoryEditorView) delete() {
	if v.isNew || v.onDelete == nil {
		return
	}
	v.onDelete(v.originalName)
}

func (v *categoryEditorView) setStatus(message string) {
	v.status.SetText(message)
	if message == "" {
		v.status.Hide()
		return
	}
	v.status.Show()
}

func categorySectionHeading(text string, variant fyne.ThemeVariant) *canvas.Text {
	heading := canvas.NewText(text, systemColorForVariant(articleMetadataSecondaryColorName, variant))
	applyTypography(heading, typographyMetadata)
	return heading
}

func categoryCard(content fyne.CanvasObject, variant fyne.ThemeVariant) fyne.CanvasObject {
	background := canvas.NewRectangle(systemColorForVariant(theme.ColorNameInputBackground, variant))
	background.CornerRadius = 12
	return container.NewStack(background, content)
}

func (v *sourcesView) rebuildCategories() {
	if v.app == nil {
		return
	}
	v.rebuildCategoriesForVariant(v.app.Settings().ThemeVariant())
}

func (v *sourcesView) rebuildCategoriesForVariant(variant fyne.ThemeVariant) {
	if v.categoryRows == nil || v.categoryAddButton == nil {
		return
	}
	rows := container.NewVBox()
	for index, category := range loadCategories(v.app.Preferences()) {
		if index > 0 {
			rows.Add(categoryDivider(variant))
		}
		rows.Add(v.categoryRow(category, variant))
	}
	if len(rows.Objects) > 0 {
		rows.Add(categoryDivider(variant))
	}
	rows.Add(v.categoryAddButton)
	background := canvas.NewRectangle(systemColorForVariant(theme.ColorNameInputBackground, variant))
	background.CornerRadius = 12
	v.categoryRows.Objects = []fyne.CanvasObject{container.NewStack(background, rows)}
	v.categoryRows.Refresh()
}

func (v *sourcesView) categoryRow(category newsCategory, variant fyne.ThemeVariant) fyne.CanvasObject {
	name := labelWithTypography(category.Name, fyne.TextAlignLeading, typographyState)
	count := canvas.NewText(formatSourceCount(len(category.Sources)), systemColorForVariant(articleMetadataSecondaryColorName, variant))
	applyTypography(count, typographyMetadata)
	accessibilityLabel := "Editar categoria " + category.Name + ", " + formatSourceCount(len(category.Sources))
	icon := widget.NewIcon(theme.DefaultTheme().Icon(theme.IconNameNavigateNext))
	trailing := container.New(layout.NewCustomPaddedHBoxLayout(6), count, icon)
	content := container.NewBorder(nil, nil, nil, trailing, container.New(layout.NewCustomPaddedLayout(12, 12, 14, 14), name))
	background := canvas.NewRectangle(color.Transparent)
	background.CornerRadius = 8
	row := newTappable(container.NewStack(background, content), background, func() {
		v.openCategoryEditor(category, false)
	}, accessibilityLabel)
	return row
}

func categoryDivider(variant fyne.ThemeVariant) fyne.CanvasObject {
	divider := canvas.NewRectangle(systemColorForVariant(theme.ColorNameSeparator, variant))
	divider.SetMinSize(fyne.NewSize(0, 1))
	return divider
}

func (v *sourcesView) openCategoryEditor(category newsCategory, isNew bool) {
	if v.categoryNavigator == nil || v.categoryRoot == nil {
		return
	}
	var editor *categoryEditorView
	editor = newCategoryEditorView(
		v.app,
		category,
		isNew,
		loadSources(v.app),
		loadCategories(v.app.Preferences()),
		func() { v.showCategoryList() },
		func(updated newsCategory) { v.saveCategory(editor, updated) },
		func(name string) { v.deleteCategory(editor, name) },
	)
	v.categoryEditor = editor
	v.categoryNavigator.navigate(editor.content(v.app.Settings().ThemeVariant()), true)
}

func (v *sourcesView) saveCategory(editor *categoryEditorView, updated newsCategory) {
	categories := loadCategories(v.app.Preferences())
	if editor.isNew {
		categories = append(categories, updated)
	} else {
		index := slices.IndexFunc(categories, func(category newsCategory) bool { return category.Name == editor.originalName })
		if index < 0 {
			categories = append(categories, updated)
		} else {
			categories[index] = updated
		}
	}
	if err := saveCategories(v.app.Preferences(), categories); err != nil {
		editor.setStatus("Não foi possível salvar a categoria.")
		return
	}
	v.categoriesChanged()
	v.showCategoryList()
}

func (v *sourcesView) deleteCategory(editor *categoryEditorView, name string) {
	categories := slices.DeleteFunc(loadCategories(v.app.Preferences()), func(category newsCategory) bool {
		return category.Name == name
	})
	if err := saveCategories(v.app.Preferences(), categories); err != nil {
		editor.setStatus("Não foi possível excluir a categoria.")
		return
	}
	v.categoriesChanged()
	v.showCategoryList()
}

func (v *sourcesView) showCategoryList() {
	v.categoryEditor = nil
	if v.categoryNavigator != nil && v.categoryRoot != nil {
		v.categoryNavigator.navigate(v.categoryRoot, false)
	}
}

func (v *sourcesView) categoriesChanged() {
	v.rebuildCategories()
	if v.onCategoriesChanged != nil {
		v.onCategoriesChanged()
	}
}

func categorySourceDescription(app fyne.App, sourceURL string) (string, string) {
	host := sourceURL
	if parsed, err := url.Parse(sourceURL); err == nil && parsed.Hostname() != "" {
		host = parsed.Hostname()
	}
	if app != nil {
		for _, article := range loadArticleSnapshot(app.Preferences()).Articles {
			if article.SourceURL == sourceURL && strings.TrimSpace(article.Source) != "" {
				return article.Source, host
			}
		}
	}
	return host, host
}

func formatSourceCount(count int) string {
	if count == 1 {
		return "1 fonte"
	}
	return strconv.Itoa(count) + " fontes"
}
