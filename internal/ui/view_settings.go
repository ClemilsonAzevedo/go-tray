package ui

import (
	"context"
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

const (
	settingsSourcesPanelCornerRadius float32 = 12
	settingsExitControlCornerRadius  float32 = 10
)

type sourcesView struct {
	app            fyne.App
	client         news.Service
	onChange       func()
	rows           *fyne.Container
	title          *canvas.Text
	heading        *canvas.Text
	panelBorder    *canvas.Rectangle
	exitBackground *canvas.Rectangle
	exitLabel      *canvas.Text
	exitButton     *tappable
	entry          *widget.Entry
	status         *widget.Label
	addButton      *widget.Button
	submitButton   *namedIconButton
	cancelButton   *namedIconButton
	backButton     *toolbarButton
	addForm        *fyne.Container
	busy           bool
}

func newSourcesView(app fyne.App, client news.Service, onChange func()) *sourcesView {
	view := &sourcesView{
		app:      app,
		client:   client,
		onChange: onChange,
		rows:     container.NewVBox(),
		entry:    widget.NewEntry(),
		status:   labelWithTypography("", fyne.TextAlignLeading, typographyState),
	}
	variant := app.Settings().ThemeVariant()
	view.entry.SetPlaceHolder("https://site.com/feed.xml")
	view.status.Hide()
	view.addButton = newActionButton("Adicionar feed", iconForAction(iconAddFeed, variant), view.showAddForm)
	view.addButton.Alignment = widget.ButtonAlignLeading
	view.submitButton = newNamedIconButton("Adicionar fonte", iconForAction(iconAddFeed, variant), view.addSource)
	view.cancelButton = newNamedIconButton("Cancelar adição de fonte", iconForAction(iconClose, variant), view.hideAddForm)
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
	v.heading = canvas.NewText("FONTES", systemColorForVariant(theme.ColorNameDisabled, variant))
	applyTypography(v.heading, typographyMetadata)

	v.backButton = newToolbarButton(iconForAction(iconBack, variant), false, onBack, "Voltar às notícias")
	header := container.New(
		layout.NewCustomPaddedLayout(8, 8, 12, 12),
		container.New(layout.NewCustomPaddedHBoxLayout(10), v.backButton, v.title),
	)

	panelBorder := canvas.NewRectangle(color.Transparent)
	panelBorder.CornerRadius = settingsSourcesPanelCornerRadius
	panelBorder.StrokeColor = lineColor()
	panelBorder.StrokeWidth = 1
	v.panelBorder = panelBorder
	panel := container.NewStack(panelBorder, v.rows)
	section := container.New(layout.NewCustomPaddedVBoxLayout(8), v.heading, panel)
	body := container.NewVScroll(container.New(layout.NewCustomPaddedLayout(8, 8, 14, 14), section))

	exitBackground := canvas.NewRectangle(cardColor())
	exitBackground.CornerRadius = settingsExitControlCornerRadius
	exitBackground.StrokeColor = lineColor()
	exitBackground.StrokeWidth = 1
	exitBackground.SetMinSize(fyne.NewSize(48, 42))
	v.exitBackground = exitBackground
	exitLabel := canvas.NewText("Sair do Look News", systemColorForVariant(theme.ColorNameError, variant))
	applyTypography(exitLabel, typographyState)
	v.exitLabel = exitLabel
	v.exitButton = newTappable(container.NewStack(exitBackground, container.NewCenter(exitLabel)), exitBackground, onQuit, "Sair do Look News")
	footer := container.New(layout.NewCustomPaddedLayout(8, 14, 14, 14), v.exitButton)

	v.rebuildSources()
	return container.NewBorder(header, footer, nil, nil, body)
}

func (v *sourcesView) refreshTheme(variant fyne.ThemeVariant) {
	if v.title != nil {
		v.title.Color = systemColorForVariant(theme.ColorNameForeground, variant)
		v.title.Refresh()
	}
	if v.heading != nil {
		v.heading.Color = systemColorForVariant(theme.ColorNameDisabled, variant)
		v.heading.Refresh()
	}
	borderColor := systemColorForVariant(theme.ColorNameSeparator, variant)
	if v.panelBorder != nil {
		v.panelBorder.StrokeColor = borderColor
		v.panelBorder.Refresh()
	}
	if v.exitBackground != nil {
		fillColor := systemColorForVariant(theme.ColorNameBackground, variant)
		v.exitBackground.FillColor = fillColor
		v.exitBackground.StrokeColor = borderColor
		if v.exitButton != nil {
			v.exitButton.setRestColors(fillColor, borderColor)
		} else {
			v.exitBackground.Refresh()
		}
	}
	if v.exitLabel != nil {
		v.exitLabel.Color = systemColorForVariant(theme.ColorNameError, variant)
		v.exitLabel.Refresh()
	}
	if v.backButton != nil {
		v.backButton.setIcon(iconForAction(iconBack, variant))
		v.backButton.refreshVisualState()
	}
	if v.addButton != nil {
		v.addButton.SetIcon(iconForAction(iconAddFeed, variant))
	}
	if v.submitButton != nil {
		v.submitButton.SetIcon(iconForAction(iconAddFeed, variant))
	}
	if v.cancelButton != nil {
		v.cancelButton.SetIcon(iconForAction(iconClose, variant))
	}
	v.entry.Refresh()
	v.status.Refresh()
	v.addButton.Refresh()
	v.submitButton.Refresh()
	v.cancelButton.Refresh()
	v.rebuildSourcesForVariant(variant)
}

func (v *sourcesView) rebuildSources() {
	v.rebuildSourcesForVariant(v.app.Settings().ThemeVariant())
}

func (v *sourcesView) rebuildSourcesForVariant(variant fyne.ThemeVariant) {
	v.rows.Objects = nil
	borderColor := systemColorForVariant(theme.ColorNameSeparator, variant)
	sources := loadSources(v.app)
	if len(sources) == 0 {
		v.rows.Add(container.NewPadded(labelWithTypography("Nenhuma fonte cadastrada.", fyne.TextAlignLeading, typographyState)))
	}
	for _, source := range sources {
		label := labelWithTypography(source, fyne.TextAlignLeading, typographyMetadata)
		label.Truncation = fyne.TextTruncateEllipsis
		removeButton := newToolbarButton(iconForAction(iconDelete, variant), true, func() { v.removeSource(source) }, "Remover fonte")
		actions := container.NewHBox(removeButton)
		rowContent := container.New(
			layout.NewCustomPaddedLayout(8, 8, 10, 10),
			container.NewBorder(nil, nil, nil, actions, label),
		)
		divider := canvas.NewRectangle(borderColor)
		divider.SetMinSize(fyne.NewSize(0, 1))
		v.rows.Add(container.NewVBox(rowContent, divider))
	}
	v.rows.Add(container.NewPadded(container.NewVBox(v.addButton, v.addForm)))
	v.rows.Refresh()
}
func (v *sourcesView) removeSource(source string) {
	sources := loadSources(v.app)
	index := slices.Index(sources, source)
	if index < 0 {
		return
	}
	sources = slices.Delete(sources, index, index+1)
	v.app.Preferences().SetStringList(sourcesKey, sources)
	v.rebuildSources()
	v.notifyChange()
}

func (v *sourcesView) showAddForm() {
	v.addButton.Hide()
	v.addForm.Show()
	v.entry.SetText("")
	v.setStatus("")
	v.entry.Refresh()
	v.addForm.Refresh()
}

func (v *sourcesView) hideAddForm() {
	if v.busy {
		return
	}
	v.addForm.Hide()
	v.addButton.Show()
	v.setStatus("")
}

func (v *sourcesView) addSource() {
	if v.busy {
		return
	}

	source, err := news.NormalizeSourceURL(v.entry.Text)
	if err != nil {
		v.setStatus(err.Error())
		return
	}
	if slices.Contains(loadSources(v.app), source) {
		v.setStatus("Essa fonte já foi adicionada.")
		return
	}

	v.entry.SetText(source)
	v.setBusy(true)
	v.setStatus("")
	go func() {
		err := v.client.ValidateFeed(context.Background(), source)
		fyne.Do(func() { v.finishAddingSource(source, err) })
	}()
}

func (v *sourcesView) finishAddingSource(source string, err error) {
	v.setBusy(false)
	if err != nil {
		v.setStatus(err.Error())
		return
	}

	sources := loadSources(v.app)
	if slices.Contains(sources, source) {
		v.setStatus("Essa fonte já foi adicionada.")
		return
	}
	v.app.Preferences().SetStringList(sourcesKey, append(sources, source))
	v.entry.SetText("")
	v.setStatus("")
	v.hideAddForm()
	v.rebuildSources()
	v.notifyChange()
}

func (v *sourcesView) handleEntryChange(value string) {
	v.setStatus("")
	if v.busy || strings.TrimSpace(value) == "" {
		v.submitButton.Disable()
		return
	}
	v.submitButton.Enable()
}

func (v *sourcesView) setBusy(busy bool) {
	v.busy = busy
	if busy {
		v.entry.Disable()
		v.submitButton.Disable()
		v.cancelButton.Disable()
		v.submitButton.SetText("Verificando…")
		return
	}

	v.entry.Enable()
	v.cancelButton.Enable()
	v.submitButton.SetText("")
	v.handleEntryChange(v.entry.Text)
}

func (v *sourcesView) setStatus(message string) {
	if message != "" {
		v.status.Importance = widget.DangerImportance
	}
	v.status.SetText(message)
	if message == "" {
		v.status.Hide()
		return
	}
	v.status.Show()
}

func (v *sourcesView) notifyChange() {
	if v.onChange != nil {
		v.onChange()
	}
}
