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
	sourceURLs     map[string]string
	sourceSwitches map[string]*sourceCategorySwitch
	deleteButton   *settingsAction
	saveButton     *settingsAction
	backButton     *toolbarButton
	categories     []newsCategory
	onBack         func()
	onSave         func(newsCategory)
	onDelete       func(string)
}

type categorySourceRowLayout struct{}

func (categorySourceRowLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) != 3 {
		return
	}

	const (
		columnGap   float32 = designSpaceLarge
		verticalGap float32 = -designSpaceSection
	)
	nameLabel, sourceLabel, sourceSwitch := objects[0], objects[1], objects[2]
	switchSize := sourceSwitch.MinSize()
	labelsWidth := max(0, size.Width-switchSize.Width-columnGap)

	nameHeight := min(nameLabel.MinSize().Height, size.Height)
	sourceHeight := min(sourceLabel.MinSize().Height, max(0, size.Height-nameHeight-verticalGap))
	labelsHeight := nameHeight + verticalGap + sourceHeight
	labelsY := max(0, (size.Height-labelsHeight)/2)
	nameLabel.Resize(fyne.NewSize(labelsWidth, nameHeight))
	nameLabel.Move(fyne.NewPos(0, labelsY))

	sourceLabel.Resize(fyne.NewSize(labelsWidth, sourceHeight))
	sourceLabel.Move(fyne.NewPos(0, labelsY+nameHeight+verticalGap))

	switchWidth := min(switchSize.Width, size.Width)
	switchHeight := min(switchSize.Height, size.Height)
	sourceSwitch.Resize(fyne.NewSize(switchWidth, switchHeight))
	sourceSwitch.Move(fyne.NewPos(size.Width-switchWidth, max(0, (size.Height-switchHeight)/2)))
}

func (categorySourceRowLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) != 3 {
		return fyne.NewSize(0, 0)
	}
	const (
		columnGap        float32 = designSpaceLarge
		verticalGap      float32 = -designSpaceSection
		minimumTextWidth float32 = 32
	)
	nameSize, sourceSize, switchSize := objects[0].MinSize(), objects[1].MinSize(), objects[2].MinSize()
	labelsHeight := nameSize.Height + verticalGap + sourceSize.Height
	return fyne.NewSize(minimumTextWidth+switchSize.Width+columnGap, max(labelsHeight, switchSize.Height))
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
		sourceURLs:     make(map[string]string, len(sources)),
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
		sourceName, sourceURL := categorySourceDescription(app, source)
		editor.sourceURLs[source] = sourceURL
		sourceSwitch := newSourceCategorySwitch(
			category.Name,
			sourceName,
			checked,
			func(bool) { editor.updateSelectedCount() },
		)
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
	styleSettingsToolbarButton(v.backButton, variant)
	header := container.New(
		layout.NewCustomPaddedLayout(designSpaceLarge, designSpaceLarge, designSpaceSection, designSpaceSection),
		container.New(layout.NewCustomPaddedHBoxLayout(designSpaceWide), v.backButton, title),
	)

	nameHeading := categorySectionHeading("Nome", variant)
	nameField := categoryCard(v.nameEntry, variant)
	v.selectedCount.Color = systemColorForVariant(articleMetadataSecondaryColorName, variant)
	v.selectedCount.Refresh()
	sourcesHeading := container.NewBorder(nil, nil, nil, nil, v.selectedCount)
	v.rebuildSourceRows(variant)
	sourceCard := categoryCard(v.sourceRows, variant)
	bodyContent := container.New(
		layout.NewCustomPaddedVBoxLayout(designSpaceLarge),
		nameHeading,
		nameField,
		sourcesHeading,
		sourceCard,
		v.status,
	)
	body := container.NewVScroll(container.New(layout.NewCustomPaddedLayout(designSpaceSmall, designSpaceSmall, designSpaceSection, designSpaceSection), bodyContent))

	v.saveButton = newSettingsActionWithTrailing("Salvar categoria", "", nil, theme.ColorNameForeground, true, v.save)
	var actions fyne.CanvasObject
	if v.isNew {
		actions = container.NewStack(v.saveButton)
	} else {
		v.deleteButton = newSettingsActionWithTrailing("Excluir", "", nil, theme.ColorNameError, true, v.delete)
		actions = container.NewGridWithColumns(2, v.deleteButton, v.saveButton)
	}
	footer := container.New(
		layout.NewCustomPaddedLayout(designSpaceSection, designSpaceSection, designSpaceSection, designSpaceSection),
		actions,
	)
	return container.NewBorder(header, footer, nil, nil, body)
}

func (v *categoryEditorView) rebuildSourceRows(variant fyne.ThemeVariant) {
	v.sourceRows.Objects = nil
	for _, source := range v.sourceOrder {
		sourceSwitch := v.sourceSwitches[source]
		sourceSwitch.refreshVisuals()
		sourceSwitch.Refresh()
		v.sourceRows.Add(v.sourceRow(sourceSwitch.sourceName, v.sourceURLs[source], sourceSwitch, variant))
	}
	if len(v.sourceOrder) == 0 {
		v.sourceRows.Add(v.emptySourcesMessage(variant))
	}
	v.sourceRows.Refresh()
}

func (v *categoryEditorView) sourceRow(name, sourceURL string, sourceSwitch *sourceCategorySwitch, variant fyne.ThemeVariant) fyne.CanvasObject {
	nameLabel := labelWithTypography(name, fyne.TextAlignLeading, typographyState)
	nameLabel.Wrapping = fyne.TextWrapOff
	nameLabel.Truncation = fyne.TextTruncateEllipsis
	sourceLabel := labelWithTypography(sourceURL, fyne.TextAlignLeading, typographyMetadata)
	sourceLabel.Wrapping = fyne.TextWrapOff
	sourceLabel.Truncation = fyne.TextTruncateEllipsis
	rowContent := container.New(categorySourceRowLayout{}, nameLabel, sourceLabel, sourceSwitch)
	row := container.New(layout.NewCustomPaddedLayout(0, 0, 8, 8), rowContent)
	if len(v.sourceRows.Objects) == 0 {
		return row
	}
	return container.NewVBox(categoryDivider(variant), row)
}

func (v *categoryEditorView) emptySourcesMessage(variant fyne.ThemeVariant) fyne.CanvasObject {
	message := canvas.NewText(
		"Nenhuma fonte cadastrada.",
		systemColorForVariant(articleMetadataSecondaryColorName, variant),
	)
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
	v.selectedCount.Text = "Fontes · " + strconv.Itoa(count) + " " + selectedLabel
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
	background := canvas.NewRectangle(settingsSurfaceColor(variant))
	background.CornerRadius = designRadiusSurface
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
	rows := container.New(layout.NewCustomPaddedVBoxLayout(0))
	for index, category := range loadCategories(v.app.Preferences()) {
		if index > 0 {
			rows.Add(categoryDivider(variant))
		}
		rows.Add(v.categoryRow(category, variant))
	}
	if len(rows.Objects) > 0 {
		rows.Add(categoryDivider(variant))
	}
	rows.Add(settingsListRow(v.categoryAddButton))
	background := canvas.NewRectangle(settingsSurfaceColor(variant))
	background.CornerRadius = designRadiusSurface
	v.categoryRows.Objects = []fyne.CanvasObject{container.NewStack(background, rows)}
	v.categoryRows.Refresh()
}

func (v *sourcesView) categoryRow(category newsCategory, variant fyne.ThemeVariant) fyne.CanvasObject {
	name := labelWithTypography(category.Name, fyne.TextAlignLeading, typographySettingsRow)
	count := canvas.NewText(
		formatSourceCount(len(category.Sources)),
		systemColorForVariant(articleMetadataSecondaryColorName, variant),
	)
	applyTypography(count, typographySettingsMetadata)
	accessibilityLabel := "Editar categoria " + category.Name + ", " + formatSourceCount(len(category.Sources))
	chevronImage := canvas.NewImageFromResource(iconForAction(iconChevronRight, variant))
	chevronImage.FillMode = canvas.ImageFillContain
	icon := container.NewGridWrap(fyne.NewSize(18, 18), chevronImage)
	trailingContent := container.New(
		layout.NewCustomPaddedHBoxLayout(designSpaceWide),
		settingsFixedHeightRow(container.NewCenter(count), settingsListRowHeight),
		settingsFixedHeightRow(container.NewCenter(icon), settingsListRowHeight),
	)
	trailing := container.New(layout.NewCustomPaddedLayout(0, 0, 0, designSpaceSection), trailingContent)
	content := container.NewBorder(
		nil,
		nil,
		nil,
		trailing,
		container.New(layout.NewCustomPaddedLayout(0, 0, designSpaceSection, designSpaceSection), name),
	)
	background := canvas.NewRectangle(color.Transparent)
	background.CornerRadius = designRadiusControl
	row := newTappable(
		container.NewStack(background, content), background, func() {
			v.openCategoryEditor(category, false)
		}, accessibilityLabel,
	)
	row.setHoverColor(func() color.Color { return settingsHoverColor(variant) })
	return settingsListRow(row)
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
		index := slices.IndexFunc(
			categories,
			func(category newsCategory) bool { return category.Name == editor.originalName },
		)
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
	categories := slices.DeleteFunc(
		loadCategories(v.app.Preferences()), func(category newsCategory) bool {
			return category.Name == name
		},
	)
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

func sourceHostname(sourceURL string) string {
	if parsed, err := url.Parse(sourceURL); err == nil && parsed.Hostname() != "" {
		return parsed.Hostname()
	}
	return "Fonte RSS"
}

func categorySourceDescription(app fyne.App, sourceURL string) (string, string) {
	host := sourceHostname(sourceURL)
	if app != nil {
		matcher := newCategorySourceMatcher([]string{sourceURL})
		for _, article := range loadArticleSnapshot(app.Preferences()).Articles {
			if matcher.matches(article) && strings.TrimSpace(article.Source) != "" {
				return article.Source, sourceURL
			}
		}
	}
	return host, sourceURL
}

func formatSourceCount(count int) string {
	if count == 1 {
		return "1 fonte"
	}
	return strconv.Itoa(count) + " fontes"
}
