package ui

import (
	"context"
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

func (v *sourcesView) rebuildSources() {
	v.rebuildSourcesForVariant(v.app.Settings().ThemeVariant())
}

func (v *sourcesView) rebuildSourcesForVariant(variant fyne.ThemeVariant) {
	v.rows.Objects = nil
	borderColor := systemColorForVariant(theme.ColorNameSeparator, variant)
	sources := loadSources(v.app)
	categories := loadCategories(v.app.Preferences())
	v.rows.Add(container.NewVBox(v.addButton, v.addForm))
	if len(sources) == 0 {
		v.rows.Add(
			container.NewPadded(
				labelWithTypography(
					"Nenhuma fonte cadastrada.",
					fyne.TextAlignLeading,
					typographyState,
				),
			),
		)
	}
	for _, source := range sources {
		label := labelWithTypography(source, fyne.TextAlignLeading, typographyState)
		label.Truncation = fyne.TextTruncateEllipsis
		var sourceCategories fyne.CanvasObject
		if summary := categorySummaryForSource(categories, source); summary != "" {
			categoryLabel := canvas.NewText(summary, systemColorForVariant(articleMetadataSecondaryColorName, variant))
			applyTypography(categoryLabel, typographyMetadata)
			sourceCategories = categoryLabel
		}
		removeButton := newToolbarButton(
			iconForAction(iconDelete, variant),
			true,
			func() { v.removeSource(source) },
			"Remover fonte",
		)
		actions := container.NewHBox(removeButton)
		trailingObjects := []fyne.CanvasObject{actions}
		if sourceCategories != nil {
			trailingObjects = append([]fyne.CanvasObject{sourceCategories}, trailingObjects...)
		}
		trailing := container.NewHBox(trailingObjects...)
		rowContent := container.New(
			layout.NewCustomPaddedLayout(8, 8, 10, 10),
			container.NewBorder(nil, nil, nil, trailing, label),
		)
		divider := canvas.NewRectangle(borderColor)
		divider.SetMinSize(fyne.NewSize(0, 1))
		v.rows.Add(container.NewVBox(rowContent, divider))
	}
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
