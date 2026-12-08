package ui

import (
	"image/color"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

const (
	settingsActionVerticalPadding   float32 = designSpaceRoomy
	settingsActionHorizontalPadding float32 = designSpaceSection
	settingsActionIconSize          float32 = 20
	settingsListRowHeight           float32 = 40
	settingsSectionSpacing          float32 = designSpaceMedium
	settingsGroupSpacing            float32 = designSpaceSection
)

func settingsSection(heading, content fyne.CanvasObject) *fyne.Container {
	return container.New(
		layout.NewCustomPaddedVBoxLayout(settingsSectionSpacing),
		container.New(layout.NewCustomPaddedLayout(0, 0, 33, 19), heading),
		container.New(layout.NewCustomPaddedLayout(0, 0, 18, 18), content),
	)
}

func settingsHoverColor(variant fyne.ThemeVariant) color.Color {
	return mixSettingsColors(
		systemColorForVariant(theme.ColorNameInputBackground, variant),
		systemColorForVariant(theme.ColorNameForeground, variant),
		0.06,
	)
}

func settingsListRow(content fyne.CanvasObject) fyne.CanvasObject {
	if row, ok := content.(*tappable); ok {
		row.content = settingsFixedHeightRow(row.content, settingsListRowHeight)
		return row
	}
	return settingsFixedHeightRow(content, settingsListRowHeight)
}

func settingsFixedHeightRow(content fyne.CanvasObject, height float32) fyne.CanvasObject {
	return container.New(settingsFixedHeightLayout{height: height}, content)
}

type settingsFixedHeightLayout struct {
	height float32
}

func (l settingsFixedHeightLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, object := range objects {
		object.Resize(size)
	}
}

func (l settingsFixedHeightLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) == 0 {
		return fyne.NewSize(0, l.height)
	}
	return fyne.NewSize(objects[0].MinSize().Width, l.height)
}

func settingsQuitShortcut() string {
	if runtime.GOOS == "darwin" {
		return "⌘Q"
	}
	return "Ctrl+Q"
}

type sourcesView struct {
	app                  fyne.App
	client               news.Service
	onChange             func()
	onCategoriesChanged  func()
	onTextSizeChanged    func()
	rows                 *fyne.Container
	categoryRows         *fyne.Container
	title                *canvas.Text
	heading              *canvas.Text
	accessibilityHeading *canvas.Text
	accessibilityCard    *canvas.Rectangle
	categoryHeading      *canvas.Text
	categoryAddButton    *settingsAction
	categoryRoot         fyne.CanvasObject
	categoryNavigator    *pageNavigator
	categoryEditor       *categoryEditorView
	exitButton           *settingsAction
	entry                *widget.Entry
	status               *widget.Label
	addButton            *settingsAction
	textSizeSelector     *settingsTextSizeSelector
	submitButton         *toolbarButton
	cancelButton         *toolbarButton
	backButton           *toolbarButton
	addForm              *fyne.Container
	busy                 bool
}

type settingsAction struct {
	*tappable
	icon       *canvas.Image
	label      *canvas.Text
	accessory  *canvas.Text
	background *canvas.Rectangle
	labelColor fyne.ThemeColorName
	hasSurface bool
}

func newSettingsAction(label string, icon fyne.Resource, labelColor fyne.ThemeColorName, onTap func()) *settingsAction {
	return newSettingsActionWithTrailing(label, "", icon, labelColor, false, onTap)
}

func newSettingsActionWithTrailing(label, trailing string, icon fyne.Resource, labelColor fyne.ThemeColorName, hasSurface bool, onTap func()) *settingsAction {
	return newSettingsActionWithTrailingAlignment(label, trailing, icon, labelColor, hasSurface, false, onTap)
}

func newSettingsActionWithTrailingAlignment(label, trailing string, icon fyne.Resource, labelColor fyne.ThemeColorName, hasSurface, alignLeading bool, onTap func()) *settingsAction {
	background := canvas.NewRectangle(color.Transparent)
	background.CornerRadius = designRadiusControl
	verticalPadding := settingsActionVerticalPadding
	if hasSurface {
		background.CornerRadius = designRadiusSurface
		background.FillColor = settingsSurfaceColor(currentThemeVariant())
	}

	text := canvas.NewText(label, systemColor(labelColor))
	applyTypography(text, typographySettingsRow)
	textHeight := text.MinSize().Height
	if textHeight+2*verticalPadding > settingsListRowHeight {
		verticalPadding = max(float32(0), (settingsListRowHeight-textHeight)/2)
	}
	centeredObjects := make([]fyne.CanvasObject, 0, 2)
	action := &settingsAction{label: text, labelColor: labelColor, background: background, hasSurface: hasSurface}
	if icon != nil {
		action.icon = canvas.NewImageFromResource(icon)
		action.icon.FillMode = canvas.ImageFillContain
		centeredObjects = append(
			centeredObjects,
			container.NewGridWrap(fyne.NewSize(settingsActionIconSize, settingsActionIconSize), action.icon),
		)
	}
	centeredObjects = append(centeredObjects, text)
	if trailing != "" {
		action.accessory = canvas.NewText(trailing, systemColor(theme.ColorNameDisabled))
		applyTypography(action.accessory, typographySettingsMetadata)
	}
	centeredContent := container.New(layout.NewCustomPaddedHBoxLayout(designSpaceWide), centeredObjects...)
	var row fyne.CanvasObject
	if alignLeading {
		rowContent := container.NewBorder(nil, nil, centeredContent, action.accessory)
		row = container.New(
			layout.NewCustomPaddedLayout(verticalPadding, verticalPadding, settingsActionHorizontalPadding, settingsActionHorizontalPadding),
			rowContent,
		)
	} else {
		rowObjects := []fyne.CanvasObject{layout.NewSpacer()}
		if action.accessory != nil {
			rowObjects = append(rowObjects, action.accessory)
		}
		trailingRow := container.New(layout.NewCustomPaddedHBoxLayout(designSpaceWide), rowObjects...)
		trailingRow = container.New(
			layout.NewCustomPaddedLayout(
				verticalPadding,
				verticalPadding,
				settingsActionHorizontalPadding,
				settingsActionHorizontalPadding,
			), trailingRow,
		)
		row = container.NewStack(trailingRow, container.NewCenter(centeredContent))
	}
	content := container.NewStack(background, settingsFixedHeightRow(row, settingsListRowHeight))
	action.tappable = newTappable(content, background, onTap, label)
	action.setHoverColor(func() color.Color { return settingsHoverColor(currentThemeVariant()) })
	return action
}

func (a *settingsAction) setIcon(icon fyne.Resource) {
	if a.icon == nil {
		return
	}
	a.icon.Resource = icon
	a.icon.Refresh()
}

func (a *settingsAction) setLabel(label string) {
	a.label.Text = label
	a.label.Refresh()
	a.setAccessibilityLabel(label)
}

func (a *settingsAction) OnTapped() { a.Tapped(nil) }

func (a *settingsAction) refreshTheme(variant fyne.ThemeVariant) {
	a.label.Color = systemColorForVariant(a.labelColor, variant)
	a.label.Refresh()
	if a.accessory != nil {
		a.accessory.Color = systemColorForVariant(theme.ColorNameDisabled, variant)
		a.accessory.Refresh()
	}
	if a.hasSurface {
		fill := settingsSurfaceColor(variant)
		a.background.FillColor = fill
		a.background.Refresh()
		a.setRestColors(fill, color.Transparent)
	}
	a.setHoverColor(func() color.Color { return settingsHoverColor(variant) })
}

func newSourcesView(app fyne.App, client news.Service, onChange func()) *sourcesView {
	view := &sourcesView{
		app:          app,
		client:       client,
		onChange:     onChange,
		rows:         container.NewVBox(),
		categoryRows: container.NewVBox(),
		entry:        widget.NewEntry(),
		status:       labelWithTypography("", fyne.TextAlignLeading, typographyState),
	}
	view.status.Wrapping = fyne.TextWrapBreak
	variant := app.Settings().ThemeVariant()
	view.entry.SetPlaceHolder("https://site.com/feed.xml")
	view.status.Hide()
	view.addButton = newSettingsAction(
		"Adicionar feed",
		iconForAction(iconAddFeed, variant),
		theme.ColorNameForeground,
		view.showAddForm,
	)
	view.addButton.setAccessibilityLabel("Adicionar feed")
	view.cancelButton = newToolbarButton(
		iconForAction(iconClose, variant),
		false,
		view.hideAddForm,
		"Cancelar adição de fonte",
	)
	styleSettingsToolbarButton(view.cancelButton, variant)
	view.submitButton = newToolbarButton(
		iconForAction(iconAddFeed, variant),
		false,
		view.addSource,
		"Adicionar fonte",
	)
	styleSettingsToolbarButton(view.submitButton, variant)
	view.submitButton.Disable()
	formContent := container.NewVBox(
		container.NewBorder(nil, nil, nil, container.NewHBox(view.cancelButton, view.submitButton), view.entry),
		view.status,
	)
	view.addForm = container.New(
		layout.NewCustomPaddedLayout(4, 4, 12, 12),
		formContent,
	)
	view.addForm.Hide()
	view.entry.OnSubmitted = func(string) { view.addSource() }
	view.entry.OnChanged = view.handleEntryChange
	return view
}

func (v *sourcesView) content(onBack, onQuit func()) fyne.CanvasObject {
	variant := v.app.Settings().ThemeVariant()
	v.title = canvas.NewText("Configurações", systemColorForVariant(theme.ColorNameForeground, variant))
	applyTypography(v.title, typographySettingsTitle)
	v.heading = canvas.NewText("Fontes", systemColorForVariant(articleMetadataSecondaryColorName, variant))
	applyTypography(v.heading, typographySettingsHeading)
	v.accessibilityHeading = canvas.NewText(
		"Acessibilidade",
		systemColorForVariant(articleMetadataSecondaryColorName, variant),
	)
	applyTypography(v.accessibilityHeading, typographySettingsHeading)
	v.categoryHeading = canvas.NewText("Categorias", systemColorForVariant(articleMetadataSecondaryColorName, variant))
	applyTypography(v.categoryHeading, typographySettingsHeading)
	v.categoryAddButton = newSettingsAction("Nova categoria", iconForAction(iconAddFeed, variant), theme.ColorNameForeground, func() {
		v.openCategoryEditor(newsCategory{}, true)
	})
	v.textSizeSelector = newSettingsTextSizeSelector(v.app, textSizePreferenceValue(v.app), v.setTextSize)

	v.backButton = newToolbarButton(iconForAction(iconBack, variant), false, onBack, "Voltar às notícias")
	styleSettingsToolbarButton(v.backButton, variant)
	header := container.New(
		layout.NewCustomPaddedLayout(designSpacePage, designSpacePage, designSpaceSpacious, designSpaceSpacious),
		container.New(layout.NewCustomPaddedHBoxLayout(designSpaceWide), v.backButton, v.title),
	)

	sourcesSection := settingsSection(v.heading, v.rows)
	categoriesSection := settingsSection(v.categoryHeading, v.categoryRows)
	textSizeLabel := labelWithTypography("Tamanho do texto", fyne.TextAlignLeading, typographySettingsRow)
	textSizeLabel.Wrapping = fyne.TextWrapWord
	textSizeRow := container.NewBorder(nil, nil, nil, v.textSizeSelector,
		textSizeLabel,
	)
	textSizeCard := categoryCard(
		container.New(layout.NewCustomPaddedLayout(7, 7, designSpaceSection, designSpaceSection), textSizeRow),
		variant,
	).(*fyne.Container)
	v.accessibilityCard = textSizeCard.Objects[0].(*canvas.Rectangle)
	textSection := settingsSection(v.accessibilityHeading, textSizeCard)
	section := container.New(
		layout.NewCustomPaddedVBoxLayout(settingsGroupSpacing),
		textSection,
		categoriesSection,
		sourcesSection,
	)
	body := container.NewVScroll(container.New(layout.NewCustomPaddedLayout(designSpaceSection, designSpaceSmall, 0, 0), section))

	v.exitButton = newSettingsActionWithTrailingAlignment(
		"Sair do Look News", settingsQuitShortcut(), nil, theme.ColorNameForeground, true, true, onQuit,
	)
	footer := container.New(layout.NewCustomPaddedLayout(0, designSpaceSpacious, designSpaceSpacious, designSpaceSpacious), v.exitButton)

	v.rebuildSources()
	v.rebuildCategoriesForVariant(variant)
	v.categoryRoot = container.NewBorder(header, footer, nil, nil, body)
	v.categoryNavigator = newPageNavigator(v.categoryRoot)
	return v.categoryNavigator.content
}

func (v *sourcesView) refreshTheme(variant fyne.ThemeVariant) {
	if v.accessibilityCard != nil {
		v.accessibilityCard.FillColor = settingsSurfaceColor(variant)
		v.accessibilityCard.Refresh()
	}
	if v.title != nil {
		v.title.Color = systemColorForVariant(theme.ColorNameForeground, variant)
		v.title.Refresh()
	}
	if v.heading != nil {
		v.heading.Color = systemColorForVariant(articleMetadataSecondaryColorName, variant)
		v.heading.Refresh()
	}
	if v.accessibilityHeading != nil {
		v.accessibilityHeading.Color = systemColorForVariant(articleMetadataSecondaryColorName, variant)
		v.accessibilityHeading.Refresh()
	}
	if v.categoryHeading != nil {
		v.categoryHeading.Color = systemColorForVariant(articleMetadataSecondaryColorName, variant)
		v.categoryHeading.Refresh()
	}
	if v.backButton != nil {
		v.backButton.setIcon(iconForAction(iconBack, variant))
		styleSettingsToolbarButton(v.backButton, variant)
	}
	if v.addButton != nil {
		v.addButton.setIcon(iconForAction(iconAddFeed, variant))
	}
	if v.categoryAddButton != nil {
		v.categoryAddButton.setIcon(iconForAction(iconAddFeed, variant))
		v.categoryAddButton.refreshTheme(variant)
	}
	if v.exitButton != nil {
		v.exitButton.refreshTheme(variant)
	}
	if v.textSizeSelector != nil {
		v.textSizeSelector.refreshTheme(variant)
	}
	if v.addButton != nil {
		v.addButton.refreshTheme(variant)
	}
	if v.submitButton != nil {
		v.submitButton.setIcon(iconForAction(iconAddFeed, variant))
		styleSettingsToolbarButton(v.submitButton, variant)
	}
	if v.cancelButton != nil {
		v.cancelButton.setIcon(iconForAction(iconClose, variant))
		styleSettingsToolbarButton(v.cancelButton, variant)
	}
	v.entry.Refresh()
	v.status.Refresh()
	v.addButton.Refresh()
	v.submitButton.Refresh()
	v.cancelButton.Refresh()
	v.rebuildSourcesForVariant(variant)
	v.rebuildCategoriesForVariant(variant)
	if v.categoryEditor != nil && v.categoryNavigator != nil {
		v.categoryNavigator.reset(v.categoryEditor.content(variant))
	}
}

func (v *sourcesView) setTextSize(value string) {
	if v.app == nil {
		return
	}
	previous := textSizePreferenceValue(v.app)
	v.app.Preferences().SetString(textSizePreference, value)
	v.app.Preferences().SetBool(largerTextPreference, value != standardTextSize)
	if v.onTextSizeChanged != nil {
		if previous != value {
			v.onTextSizeChanged()
		}
	}
	if previous != value {
		refreshApplicationCanvases(v.app)
	}
}

func (v *sourcesView) refreshTypography() {
	if v.title != nil {
		applyTypography(v.title, typographySettingsTitle)
		v.title.Refresh()
	}
	for _, text := range []*canvas.Text{v.heading, v.accessibilityHeading, v.categoryHeading} {
		if text != nil {
			applyTypography(text, typographySettingsHeading)
			text.Refresh()
		}
	}
	if v.exitButton != nil {
		applyTypography(v.exitButton.label, typographySettingsRow)
		v.exitButton.label.Refresh()
		if v.exitButton.accessory != nil {
			applyTypography(v.exitButton.accessory, typographySettingsMetadata)
			v.exitButton.accessory.Refresh()
		}
	}
	if v.addButton != nil {
		applyTypography(v.addButton.label, typographySettingsRow)
		v.addButton.label.Refresh()
	}
	if v.textSizeSelector != nil {
		v.textSizeSelector.refreshTypography()
	}
	if v.categoryAddButton != nil {
		applyTypography(v.categoryAddButton.label, typographySettingsRow)
		v.categoryAddButton.label.Refresh()
	}
	v.rebuildSources()
	v.rebuildCategories()
	if v.categoryEditor != nil && v.categoryNavigator != nil {
		v.categoryNavigator.reset(v.categoryEditor.content(v.app.Settings().ThemeVariant()))
	}
}

func styleSettingsToolbarButton(button *toolbarButton, variant fyne.ThemeVariant) {
	button.setTransparentRestingBackground()
	button.setHoverColor(func() color.Color { return settingsHoverColor(variant) })
}

func largerTextEnabled(app fyne.App) bool {
	return typographyScaleForApp(app) > 1
}

func refreshApplicationCanvases(app fyne.App) {
	if app == nil {
		return
	}
	for _, window := range app.Driver().AllWindows() {
		if window.Canvas() != nil {
			window.Canvas().Refresh(window.Content())
		}
	}
}
