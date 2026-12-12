package ui

import (
	"context"
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

type settingsSourceLabelLayout struct {
	minHeight float32
}

func (settingsSourceLabelLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 0 {
		return
	}
	label := objects[0]
	labelHeight := label.MinSize().Height
	label.Resize(fyne.NewSize(size.Width, labelHeight))
	labelY := (size.Height - labelHeight) / 2
	if labelY < 0 {
		labelY = 0
	}
	label.Move(fyne.NewPos(0, labelY))
}

func (l settingsSourceLabelLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) == 0 {
		return fyne.NewSize(0, 0)
	}
	minSize := objects[0].MinSize()
	minSize.Height = max(minSize.Height, l.minHeight)
	return minSize
}

func (v *sourcesView) rebuildSources() {
	v.rebuildSourcesForVariant(v.app.Settings().ThemeVariant())
}

func (v *sourcesView) rebuildSourcesForVariant(variant fyne.ThemeVariant) {
	rows := container.New(layout.NewCustomPaddedVBoxLayout(0))
	sources := loadSources(v.app)
	categories := loadCategories(v.app.Preferences())
	if len(sources) == 0 {
		rows.Add(
			container.NewPadded(
				labelWithTypography(
					"Nenhuma fonte cadastrada.",
					fyne.TextAlignLeading,
					typographySettingsRow,
				),
			),
		)
	}
	for index, source := range sources {
		if index > 0 {
			rows.Add(categoryDivider(variant))
		}
		domain := sourceHostname(source)
		label := labelWithTypography(domain, fyne.TextAlignLeading, typographySettingsRow)
		label.Wrapping = fyne.TextWrapOff
		label.Truncation = fyne.TextTruncateEllipsis
		var categoryLabel fyne.CanvasObject
		if summary := categorySummaryForSource(categories, source); summary != "" {
			categoryWidth := float32(104)
			categoryLabel = container.New(
				settingsSourceLabelLayout{minHeight: settingsListRowHeight},
				clampedText(
					fitTextWithEllipsis(summary, categoryWidth, typographySize(typographySettingsMetadata), typographySettingsMetadata.style),
					categoryWidth,
					typographySize(typographySettingsMetadata),
					systemColorForVariant(articleMetadataSecondaryColorName, variant),
					typographySettingsMetadata.style,
				),
			)
		}
		deleteButton := newToolbarButton(
			iconForAction(iconDelete, variant),
			true,
			func() { v.removeSource(source) },
			"Remover fonte "+domain,
		)
		deleteButton.setTransparentRestingBackground()
		deleteButton.setHoverColor(func() color.Color { return settingsHoverColor(variant) })
		trailingObjects := []fyne.CanvasObject{container.NewCenter(deleteButton)}
		if categoryLabel != nil {
			trailingObjects = append([]fyne.CanvasObject{categoryLabel}, trailingObjects...)
		}
		trailing := container.New(layout.NewCustomPaddedHBoxLayout(designSpaceWide), trailingObjects...)
		labelCell := container.New(
			layout.NewCustomPaddedLayout(0, 0, designSpaceSection, designSpaceSection),
			container.New(settingsSourceLabelLayout{}, label),
		)
		rowContent := container.NewBorder(nil, nil, nil, trailing, labelCell)
		rows.Add(settingsListRow(rowContent))
	}
	if len(rows.Objects) > 0 {
		rows.Add(categoryDivider(variant))
	}
	rows.Add(container.NewStack(settingsListRow(v.addButton), v.addForm))
	v.rows.Objects = []fyne.CanvasObject{categoryCard(rows, variant)}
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
	categories := removeSourceFromCategories(loadCategories(v.app.Preferences()), source)
	if err := saveCategories(v.app.Preferences(), categories); err != nil {
		v.status.SetText("Não foi possível atualizar as categorias da fonte removida.")
	}
	v.categoriesChanged()
	v.rebuildSources()
	v.notifyChange()
}

func (v *sourcesView) showAddForm() {
	v.addButton.resetInteractionState()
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

func (v *sourcesView) resetTransientState() {
	v.addButton.resetInteractionState()
	v.addForm.Hide()
	v.addButton.Show()
	v.entry.SetText("")
	v.setStatus("")
	v.addForm.Refresh()
	v.addButton.Refresh()
	v.categoryEditor = nil
	if v.categoryNavigator != nil && v.categoryRoot != nil {
		v.categoryNavigator.reset(v.categoryRoot)
	}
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
	v.setStatus("")
	v.setBusy(true)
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
		v.status.Importance = widget.MediumImportance
		v.status.SetText("Verificando feed…")
		v.status.Show()
		return
	}

	v.entry.Enable()
	v.cancelButton.Enable()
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
