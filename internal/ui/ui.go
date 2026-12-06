package ui

import (
	"slices"
	"strings"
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

// Commands exposes actions available to the app shell.
type Commands struct {
	Refresh             func()
	OpenSettings        func()
	CopyHoveredArticle  func()
	ResetTransientState func()
}

// TrayState describes article and network activity shown by the app's tray icon.
type TrayState struct {
	Loading   bool
	HasUnread bool
}

// Content creates the main news panel and its app-shell commands.
func Content(a fyne.App, service news.Service, onTrayStateChanged func(TrayState)) (*fyne.Container, Commands) {
	return newNewsContent(a, service, onTrayStateChanged)
}

func sourceListKey(sources []string) string {
	return strings.Join(sources, "\x00")
}

func hasUnreadArticles(preferences fyne.Preferences, articles []news.Article) bool {
	readLinks := preferences.StringList(articleReadStatePreference)
	return slices.ContainsFunc(articles, func(article news.Article) bool {
		return !slices.Contains(readLinks, article.Link)
	})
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

// PreferredPopoverSize returns the target size used when the display has enough space.
func PreferredPopoverSize() fyne.Size {
	return fyne.NewSize(popoverWidth, popoverHeight)
}

// PopoverSize is kept as an alias for the original preferred-size accessor.
func PopoverSize() fyne.Size { return PreferredPopoverSize() }

func metadataText(text string, role typographyRole, colorName fyne.ThemeColorName) *canvas.Text {
	return metadataTextForVariant(text, role, colorName, currentThemeVariant())
}

func metadataTextForVariant(text string, role typographyRole, colorName fyne.ThemeColorName, variant fyne.ThemeVariant) *canvas.Text {
	t := canvas.NewText(text, systemColorForVariant(colorName, variant))
	applyTypography(t, role)
	return t
}

func applyTypography(text *canvas.Text, role typographyRole) {
	text.TextSize = typographySize(role)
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
