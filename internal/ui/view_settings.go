package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

const (
	settingsActionVerticalPadding   float32 = 6
	settingsActionHorizontalPadding float32 = 10
	settingsActionIconSize          float32 = 18
	settingsExitHoverAlpha          uint8   = 0x24
)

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
	categoryHeading      *canvas.Text
	categoryAddButton    *settingsAction
	categoryRoot         fyne.CanvasObject
	categoryNavigator    *pageNavigator
	categoryEditor       *categoryEditorView
	footerDivider        *canvas.Rectangle
	exitButton           *settingsAction
	entry                *widget.Entry
	status               *widget.Label
	addButton            *settingsAction
	textSizeButton       *settingsAction
	textSizeStatus       *widget.Label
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
	labelColor fyne.ThemeColorName
}

func newSettingsAction(label string, icon fyne.Resource, labelColor fyne.ThemeColorName, onTap func()) *settingsAction {
	background := canvas.NewRectangle(color.Transparent)
	background.CornerRadius = 8

	text := canvas.NewText(label, systemColor(labelColor))
	applyTypography(text, typographyState)
	objects := make([]fyne.CanvasObject, 0, 3)
	action := &settingsAction{label: text, labelColor: labelColor}
	if icon != nil {
		action.icon = canvas.NewImageFromResource(icon)
		action.icon.FillMode = canvas.ImageFillContain
		objects = append(
			objects,
			container.NewGridWrap(fyne.NewSize(settingsActionIconSize, settingsActionIconSize), action.icon),
		)
	}
	objects = append(objects, text, layout.NewSpacer())
	row := container.New(layout.NewCustomPaddedHBoxLayout(8), objects...)
	row = container.New(
		layout.NewCustomPaddedLayout(
			settingsActionVerticalPadding,
			settingsActionVerticalPadding,
			settingsActionHorizontalPadding,
			settingsActionHorizontalPadding,
		), row,
	)
	content := container.NewStack(background, row)
	action.tappable = newTappable(content, background, onTap, label)
	return action
}

func settingsExitHoverColor() color.Color {
	fill := color.NRGBAModel.Convert(systemColor(theme.ColorNameError)).(color.NRGBA)
	fill.A = settingsExitHoverAlpha
	return fill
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
}

func newSourcesView(app fyne.App, client news.Service, onChange func()) *sourcesView {
	view := &sourcesView{
		app:            app,
		client:         client,
		onChange:       onChange,
		rows:           container.NewVBox(),
		categoryRows:   container.NewVBox(),
		entry:          widget.NewEntry(),
		status:         labelWithTypography("", fyne.TextAlignLeading, typographyState),
		textSizeStatus: labelWithTypography("", fyne.TextAlignLeading, typographyMetadata),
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
	view.textSizeButton = newSettingsAction(
		"Aumentar texto", nil, theme.ColorNameForeground, func() {
			view.setLargerText(!largerTextEnabled(view.app))
		},
	)
	view.updateTextSizeControls(largerTextEnabled(app))
	view.cancelButton = newToolbarButton(
		iconForAction(iconClose, variant),
		false,
		view.hideAddForm,
		"Cancelar adição de fonte",
	)
	view.submitButton = newToolbarButton(
		iconForAction(iconAddFeed, variant),
		false,
		view.addSource,
		"Adicionar fonte",
	)
	view.submitButton.Disable()
	view.addForm = container.NewVBox(
		container.NewBorder(nil, nil, nil, container.NewHBox(view.cancelButton, view.submitButton), view.entry),
		view.status,
	)
	view.addForm.Hide()
	view.entry.OnSubmitted = func(string) { view.addSource() }
	view.entry.OnChanged = view.handleEntryChange
	return view
}

func (v *sourcesView) content(onBack, onQuit func()) fyne.CanvasObject {
	variant := v.app.Settings().ThemeVariant()
	v.title = canvas.NewText("Configurações", systemColorForVariant(theme.ColorNameForeground, variant))
	applyTypography(v.title, typographyScreenTitle)
	v.heading = canvas.NewText("FONTES", systemColorForVariant(articleMetadataSecondaryColorName, variant))
	applyTypography(v.heading, typographyMetadata)
	v.accessibilityHeading = canvas.NewText(
		"ACESSIBILIDADE",
		systemColorForVariant(articleMetadataSecondaryColorName, variant),
	)
	applyTypography(v.accessibilityHeading, typographyMetadata)
	v.categoryHeading = canvas.NewText("CATEGORIAS", systemColorForVariant(articleMetadataSecondaryColorName, variant))
	applyTypography(v.categoryHeading, typographyMetadata)
	v.categoryAddButton = newSettingsAction("Nova categoria...", iconForAction(iconAddFeed, variant), theme.ColorNameForeground, func() {
		v.openCategoryEditor(newsCategory{}, true)
	})

	v.backButton = newToolbarButton(iconForAction(iconBack, variant), false, onBack, "Voltar às notícias")
	header := container.New(
		layout.NewCustomPaddedLayout(8, 8, 14, 14),
		container.New(layout.NewCustomPaddedHBoxLayout(10), v.backButton, v.title),
	)

	sourcesSection := container.New(layout.NewCustomPaddedVBoxLayout(8), v.heading, v.rows)
	categoriesSection := container.New(layout.NewCustomPaddedVBoxLayout(8), v.categoryHeading, v.categoryRows)
	textSection := container.New(
		layout.NewCustomPaddedVBoxLayout(8),
		v.accessibilityHeading,
		container.NewBorder(nil, nil, nil, v.textSizeButton, v.textSizeStatus),
	)
	section := container.New(layout.NewCustomPaddedVBoxLayout(16), textSection, categoriesSection, sourcesSection)
	body := container.NewVScroll(container.New(layout.NewCustomPaddedLayout(4, 4, 6, 6), section))

	v.exitButton = newSettingsAction("Sair do Look News", nil, theme.ColorNameError, onQuit)
	v.exitButton.setHoverColor(settingsExitHoverColor)
	v.footerDivider = canvas.NewRectangle(systemColorForVariant(theme.ColorNameSeparator, variant))
	v.footerDivider.SetMinSize(fyne.NewSize(1, 1))
	footer := container.NewVBox(
		v.footerDivider,
		container.New(layout.NewCustomPaddedLayout(6, 6, 14, 14), v.exitButton),
	)

	v.rebuildSources()
	v.rebuildCategoriesForVariant(variant)
	v.categoryRoot = container.NewBorder(header, footer, nil, nil, body)
	v.categoryNavigator = newPageNavigator(v.categoryRoot)
	return v.categoryNavigator.content
}

func (v *sourcesView) refreshTheme(variant fyne.ThemeVariant) {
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
	if v.footerDivider != nil {
		v.footerDivider.FillColor = systemColorForVariant(theme.ColorNameSeparator, variant)
		v.footerDivider.Refresh()
	}
	if v.backButton != nil {
		v.backButton.setIcon(iconForAction(iconBack, variant))
		v.backButton.refreshVisualState()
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
	if v.textSizeButton != nil {
		v.textSizeButton.refreshTheme(variant)
	}
	if v.addButton != nil {
		v.addButton.refreshTheme(variant)
	}
	if v.submitButton != nil {
		v.submitButton.setIcon(iconForAction(iconAddFeed, variant))
	}
	if v.cancelButton != nil {
		v.cancelButton.setIcon(iconForAction(iconClose, variant))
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

func (v *sourcesView) updateTextSizeControls(enabled bool) {
	if v.textSizeButton == nil || v.textSizeStatus == nil {
		return
	}
	if enabled {
		v.textSizeButton.setLabel("Usar tamanho padrão")
		v.textSizeStatus.SetText("Tamanho do texto: maior")
		return
	}
	v.textSizeButton.setLabel("Aumentar texto")
	v.textSizeStatus.SetText("Tamanho do texto: padrão")
}

func (v *sourcesView) setLargerText(enabled bool) {
	if v.app == nil {
		return
	}
	if largerTextEnabled(v.app) == enabled {
		return
	}
	v.app.Preferences().SetBool(largerTextPreference, enabled)
	v.updateTextSizeControls(enabled)
	if v.onTextSizeChanged != nil {
		v.onTextSizeChanged()
	}
	refreshApplicationCanvases(v.app)
}

func (v *sourcesView) refreshTypography() {
	if v.title != nil {
		applyTypography(v.title, typographyScreenTitle)
		v.title.Refresh()
	}
	for _, text := range []*canvas.Text{v.heading, v.accessibilityHeading, v.categoryHeading} {
		if text != nil {
			applyTypography(text, typographyMetadata)
			text.Refresh()
		}
	}
	if v.exitButton != nil {
		applyTypography(v.exitButton.label, typographyState)
		v.exitButton.label.Refresh()
	}
	if v.addButton != nil {
		applyTypography(v.addButton.label, typographyState)
		v.addButton.label.Refresh()
	}
	if v.textSizeButton != nil {
		applyTypography(v.textSizeButton.label, typographyState)
		v.textSizeButton.label.Refresh()
	}
	if v.textSizeStatus != nil {
		v.textSizeStatus.Refresh()
	}
	if v.categoryAddButton != nil {
		applyTypography(v.categoryAddButton.label, typographyState)
		v.categoryAddButton.label.Refresh()
	}
	v.rebuildSources()
	v.rebuildCategories()
	if v.categoryEditor != nil && v.categoryNavigator != nil {
		v.categoryNavigator.reset(v.categoryEditor.content(v.app.Settings().ThemeVariant()))
	}
}

func largerTextEnabled(app fyne.App) bool {
	return app != nil && app.Preferences().Bool(largerTextPreference)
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
