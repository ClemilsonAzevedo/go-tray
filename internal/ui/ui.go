package ui

import (
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

const (
	popoverWidth  = 380
	popoverHeight = 520
)

// Content creates the main news panel for the app.
func Content(a fyne.App, service news.Service) *fyne.Container {
	return newNewsContent(a, service)
}

func observeTheme(a fyne.App, onChange func(fyne.ThemeVariant)) {
	var mu sync.Mutex
	current := a.Settings().ThemeVariant()
	a.Settings().AddListener(func(settings fyne.Settings) {
		variant := settings.ThemeVariant()
		mu.Lock()
		changed := current != variant
		current = variant
		mu.Unlock()
		if !changed {
			return
		}

		fyne.Do(func() { onChange(a.Settings().ThemeVariant()) })
	})
}

// PopoverSize returns the fixed size used by the tray window.
func PopoverSize() fyne.Size {
	return fyne.NewSize(popoverWidth, popoverHeight)
}

func iconButton(res fyne.Resource, fn func()) *widget.Button {
	b := widget.NewButtonWithIcon("", res, fn)
	b.Importance = widget.LowImportance
	return b
}

func metadataText(text string, role typographyRole, colorName fyne.ThemeColorName) *canvas.Text {
	return metadataTextForVariant(text, role, colorName, currentThemeVariant())
}

func metadataTextForVariant(text string, role typographyRole, colorName fyne.ThemeColorName, variant fyne.ThemeVariant) *canvas.Text {
	t := canvas.NewText(text, systemColorForVariant(colorName, variant))
	applyTypography(t, role)
	return t
}

func applyTypography(text *canvas.Text, role typographyRole) {
	text.TextSize = role.size
	text.TextStyle = role.style
}

func labelWithTypography(text string, alignment fyne.TextAlign, role typographyRole) *widget.Label {
	label := widget.NewLabelWithStyle(text, alignment, role.style)
	label.SizeName = role.sizeName
	return label
}

func richText(text string, colorName fyne.ThemeColorName, role typographyRole) *widget.RichText {
	r := widget.NewRichText(
		&widget.TextSegment{
			Text: text,
			Style: widget.RichTextStyle{
				ColorName: colorName,
				SizeName:  role.sizeName,
				TextStyle: role.style,
			},
		},
	)
	r.Wrapping = fyne.TextWrapWord
	return r
}
