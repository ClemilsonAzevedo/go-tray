package ui

import (
	"fmt"
	"html"
	"image/color"
	"regexp"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

const (
	articleListHorizontalPadding = 6
	articleRowHorizontalPadding  = 10
	articleRowVerticalPadding    = 8
	articleFieldLineCount        = 2
	articleRowWidth              = popoverWidth - 2*articleListHorizontalPadding
	articleTextWidth             = articleRowWidth - 2*articleRowHorizontalPadding
	articleExternalIconSize      = 18
	articleExternalIconSpacing   = 4
	articleTitleTextWidth        = articleTextWidth - articleExternalIconSize - articleExternalIconSpacing
	articleHeaderSpacing         = 6
	articleMetadataDotSize       = 2.5
	articleReadStatePreference   = "articles-read"
)

func articleRow(article news.Article, open func(string)) fyne.CanvasObject {
	return articleRowForVariant(article, open, currentThemeVariant())
}

func articleRowForVariant(article news.Article, open func(string), variant fyne.ThemeVariant) fyne.CanvasObject {
	source := strings.ToUpper(plainText(article.Source))
	updated := metadataTextForVariant(ago(articleTime(article)), typographyMetadata, articleMetadataSecondaryColorName, variant)
	sourceWidth := articleTextWidth - updated.MinSize().Width - 2*articleHeaderSpacing - articleMetadataDotSize
	sourceText := clampedText(source, sourceWidth, typographyMetadata.size, systemColorForVariant(articleMetadataSecondaryColorName, variant), typographyMetadata.style)
	dot := canvas.NewCircle(systemColorForVariant(articleAccentColorName, variant))
	if articleIsRead(article.Link) {
		dot.Hide()
	}
	dotIcon := container.NewCenter(container.NewGridWrap(fyne.NewSize(articleMetadataDotSize, articleMetadataDotSize), dot))
	header := container.New(layout.NewCustomPaddedHBoxLayout(articleHeaderSpacing), sourceText, dotIcon, updated)
	title := clampedText(plainText(article.Title), articleTitleTextWidth, typographyArticleTitle.size, systemColorForVariant(theme.ColorNameForeground, variant), typographyArticleTitle.style)
	externalLinkIcon := canvas.NewImageFromResource(iconForAction(iconExternalLink, variant))
	externalLinkIcon.FillMode = canvas.ImageFillContain
	externalLinkIndicator := container.NewGridWrap(fyne.NewSize(articleExternalIconSize, articleExternalIconSize), externalLinkIcon)
	titleRow := container.New(layout.NewCustomPaddedHBoxLayout(articleExternalIconSpacing), title, externalLinkIndicator)
	bodyObjects := []fyne.CanvasObject{header, titleRow}
	if summary := plainText(article.Summary); summary != "" {
		bodyObjects = append(bodyObjects, clampedText(summary, articleTextWidth, typographyArticleSummary.size, systemColorForVariant(articleSummaryColorName, variant), typographyArticleSummary.style))
	}
	body := container.New(layout.NewCustomPaddedVBoxLayout(4), bodyObjects...)

	background := canvas.NewRectangle(color.Transparent)
	content := container.NewStack(
		background,
		container.New(layout.NewCustomPaddedLayout(articleRowVerticalPadding, articleRowVerticalPadding, articleRowHorizontalPadding, articleRowHorizontalPadding), body),
	)
	tappable := newTappable(content, background, func() { open(article.Link) }, "Abrir notícia: "+plainText(article.Title))
	tappable.contextMenu = articleContextMenu(article.Link, open, func(link string) {
		if app := fyne.CurrentApp(); app != nil {
			app.Clipboard().SetContent(link)
		}
	}, func(read bool) {
		if read {
			dot.Hide()
			return
		}
		dot.Show()
	})
	separator := canvas.NewRectangle(systemColorForVariant(articleSeparatorColorName, variant))
	separator.SetMinSize(fyne.NewSize(articleRowWidth, 1))
	return container.New(layout.NewCustomPaddedVBoxLayout(0), tappable, separator)
}

func articleContextMenu(link string, open, copyLink func(string), readChanged ...func(bool)) *fyne.Menu {
	if !isValidArticleURL(link) || open == nil || copyLink == nil {
		return nil
	}
	openItem := fyne.NewMenuItem("Abrir no navegador", func() { open(link) })
	openItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyReturn}
	copyItem := fyne.NewMenuItem("Copiar link", func() { copyLink(link) })
	copyItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyC, Modifier: fyne.KeyModifierShortcutDefault}
	readItem := fyne.NewMenuItem("", nil)
	var updateReadItem func(bool)
	updateReadItem = func(isRead bool) {
		if isRead {
			readItem.Label = "Marcar como não lida"
		} else {
			readItem.Label = "Marcar como lida"
		}
		readItem.Action = func() {
			nextReadState := !articleIsRead(link)
			if !setArticleRead(link, nextReadState) {
				return
			}
			updateReadItem(nextReadState)
			if len(readChanged) > 0 && readChanged[0] != nil {
				readChanged[0](nextReadState)
			}
		}
	}
	updateReadItem(articleIsRead(link))
	return fyne.NewMenu("", openItem, copyItem, fyne.NewMenuItemSeparator(), readItem)
}

func articleIsRead(link string) bool {
	if !isValidArticleURL(link) {
		return false
	}
	app := fyne.CurrentApp()
	if app == nil {
		return false
	}
	return slices.Contains(app.Preferences().StringList(articleReadStatePreference), link)
}

func setArticleRead(link string, isRead bool) bool {
	if !isValidArticleURL(link) {
		return false
	}
	app := fyne.CurrentApp()
	if app == nil {
		return false
	}
	preferences := app.Preferences()
	readLinks := preferences.StringList(articleReadStatePreference)
	updated := make([]string, 0, len(readLinks)+1)
	for _, current := range readLinks {
		if current != link {
			updated = append(updated, current)
		}
	}
	if isRead {
		updated = append(updated, link)
	}
	preferences.SetStringList(articleReadStatePreference, updated)
	return true
}

func ago(value time.Time) string {
	if value.IsZero() {
		return "data desconhecida"
	}

	elapsed := time.Since(value)
	switch {
	case elapsed < time.Minute:
		return "agora"
	case elapsed < time.Hour:
		return fmt.Sprintf("há %d min", int(elapsed.Minutes()))
	case elapsed < 24*time.Hour:
		return fmt.Sprintf("há %d h", int(elapsed.Hours()))
	default:
		return fmt.Sprintf("há %d d", int(elapsed.Hours()/24))
	}
}

func articleTime(article news.Article) time.Time {
	if !article.Date.IsZero() {
		return article.Date
	}
	for _, dateLayout := range []string{time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822, time.RFC3339} {
		if parsed, err := time.Parse(dateLayout, article.Published); err == nil {
			return parsed
		}
	}
	return time.Time{}
}

var htmlTagPattern = regexp.MustCompile(`<[^>]*>`)

func plainText(value string) string {
	value = strings.ToValidUTF8(value, "�")
	value = htmlTagPattern.ReplaceAllString(value, " ")
	return strings.Join(strings.Fields(html.UnescapeString(value)), " ")
}

func clampTextLines(text string, maxWidth float32, maxLines int, size float32, style fyne.TextStyle) string {
	if maxWidth <= 0 || maxLines <= 0 {
		return ""
	}

	words := strings.Fields(text)
	lines := make([]string, 0, maxLines)
	current := ""
	for _, word := range words {
		candidate := word
		if current != "" {
			candidate = current + " " + word
		}
		if measuredTextWidth(candidate, size, style) <= maxWidth {
			current = candidate
			continue
		}

		if current == "" {
			return fitTextWithEllipsis(word, maxWidth, size, style)
		}

		lines = append(lines, current)
		if len(lines) == maxLines {
			lines[len(lines)-1] = ellipsizeText(lines[len(lines)-1], maxWidth, size, style)
			return strings.Join(lines, "\n")
		}
		if measuredTextWidth(word, size, style) > maxWidth {
			lines = append(lines, fitTextWithEllipsis(word, maxWidth, size, style))
			return strings.Join(lines, "\n")
		}
		current = word
	}

	if current != "" {
		lines = append(lines, current)
	}
	if len(lines) > maxLines {
		lines = lines[:maxLines]
		lines[len(lines)-1] = ellipsizeText(lines[len(lines)-1], maxWidth, size, style)
	}
	return strings.Join(lines, "\n")
}

func clampedText(text string, maxWidth, size float32, textColor color.Color, style fyne.TextStyle) *fyne.Container {
	clamped := clampTextLines(text, maxWidth, articleFieldLineCount, size, style)
	if clamped == "" {
		return container.NewVBox()
	}
	lines := strings.Split(clamped, "\n")

	measure := canvas.NewText("Mg", textColor)
	measure.TextSize = size
	measure.TextStyle = style
	lineHeight := measure.MinSize().Height

	rows := make([]fyne.CanvasObject, 0, articleFieldLineCount)
	for _, line := range lines {
		textLine := canvas.NewText(line, textColor)
		textLine.TextSize = size
		textLine.TextStyle = style
		rows = append(rows, container.NewGridWrap(fyne.NewSize(maxWidth, lineHeight), textLine))
	}
	return container.New(layout.NewCustomPaddedVBoxLayout(0), rows...)
}

func fitTextWithEllipsis(text string, maxWidth, size float32, style fyne.TextStyle) string {
	if measuredTextWidth(text, size, style) <= maxWidth {
		return text
	}
	return ellipsizeText(text, maxWidth, size, style)
}

func ellipsizeText(text string, maxWidth, size float32, style fyne.TextStyle) string {
	runes := []rune(text)
	for len(runes) > 0 {
		candidate := strings.TrimSpace(string(runes)) + "…"
		if measuredTextWidth(candidate, size, style) <= maxWidth {
			return candidate
		}
		runes = runes[:len(runes)-1]
	}
	if measuredTextWidth("…", size, style) <= maxWidth {
		return "…"
	}
	return ""
}

func measuredTextWidth(text string, size float32, style fyne.TextStyle) float32 {
	measure := canvas.NewText(text, textMain())
	measure.TextSize = size
	measure.TextStyle = style
	return measure.MinSize().Width
}
