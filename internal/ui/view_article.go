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
	articleExternalIconSize      = 18
	articleExternalIconSpacing   = 4
	articleHeaderSpacing         = 6
	articleMetadataDotSize       = 2.5
	articleReadStatePreference   = "articles-read"
)

func articleRow(article news.Article, open func(string)) fyne.CanvasObject {
	return articleRowForVariant(article, open, currentThemeVariant())
}

func articleRowForVariant(article news.Article, open func(string), variant fyne.ThemeVariant, onCopied ...func()) fyne.CanvasObject {
	state := &articleRowState{
		article: article,
		variant: variant,
		body:    container.New(layout.NewCustomPaddedVBoxLayout(4)),
		read:    articleIsRead(article.Link),
	}
	background := canvas.NewRectangle(color.Transparent)
	content := container.NewStack(
		background,
		container.New(layout.NewCustomPaddedLayout(articleRowVerticalPadding, articleRowVerticalPadding, articleRowHorizontalPadding, articleRowHorizontalPadding), state.body),
	)
	tappable := newTappable(content, background, func() { open(article.Link) }, articleAccessibilityLabel(article, state.read))
	state.onReadStateChanged = func(read bool) {
		tappable.setAccessibilityLabel(articleAccessibilityLabel(article, read))
	}
	copyLink := func(link string) {
		if !isValidArticleURL(link) {
			return
		}
		if app := fyne.CurrentApp(); app != nil {
			app.Clipboard().SetContent(link)
			if len(onCopied) > 0 && onCopied[0] != nil {
				onCopied[0]()
			}
		}
	}
	tappable.onCopy = func() { copyLink(article.Link) }
	tappable.contextMenu = articleContextMenu(article.Link, open, copyLink, state.updateReadState)
	separator := canvas.NewRectangle(systemColorForVariant(articleSeparatorColorName, variant))
	separator.SetMinSize(fyne.NewSize(PreferredPopoverSize().Width-2*articleListHorizontalPadding, 1))
	row := container.New(&articleRowLayout{state: state}, tappable, separator)

	state.rebuild(PreferredPopoverSize().Width - 2*articleListHorizontalPadding)
	return row
}

func articleTappable(object fyne.CanvasObject) *tappable {
	if row, ok := object.(*tappable); ok {
		return row
	}
	if rowContainer, ok := object.(*fyne.Container); ok {
		for _, child := range rowContainer.Objects {
			if row := articleTappable(child); row != nil {
				return row
			}
		}
	}
	return nil
}

type articleRowState struct {
	article            news.Article
	variant            fyne.ThemeVariant
	body               *fyne.Container
	indicator          *canvas.Circle
	readStatus         *canvas.Text
	width              float32
	scale              float32
	read               bool
	onReadStateChanged func(bool)
}

func (s *articleRowState) rebuild(rowWidth float32) {
	scale := currentTypographyScale()
	if rowWidth <= 0 || (rowWidth == s.width && scale == s.scale) {
		return
	}
	s.width = rowWidth
	s.scale = scale

	textWidth := max(float32(1), rowWidth-2*articleRowHorizontalPadding)
	updated := metadataTextForVariant(ago(articleTime(s.article)), typographyMetadata, articleMetadataSecondaryColorName, s.variant)
	s.readStatus = canvas.NewText(articleReadStateLabel(s.read), systemColorForVariant(articleMetadataSecondaryColorName, s.variant))
	applyTypography(s.readStatus, typographyMetadata)
	sourceWidth := max(float32(1), textWidth-updated.MinSize().Width-s.readStatus.MinSize().Width-3*articleHeaderSpacing-articleMetadataDotSize)
	source := clampedText(strings.ToUpper(plainText(s.article.Source)), sourceWidth, typographySize(typographyMetadata), systemColorForVariant(articleMetadataSecondaryColorName, s.variant), typographyMetadata.style)
	s.indicator = canvas.NewCircle(systemColorForVariant(articleAccentColorName, s.variant))
	if s.read {
		s.indicator.Hide()
	}
	dot := container.NewCenter(container.NewGridWrap(fyne.NewSize(articleMetadataDotSize, articleMetadataDotSize), s.indicator))
	header := container.New(layout.NewCustomPaddedHBoxLayout(articleHeaderSpacing), source, dot, updated, s.readStatus)

	titleWidth := max(float32(1), textWidth-articleExternalIconSize-articleExternalIconSpacing)
	title := clampedText(plainText(s.article.Title), titleWidth, typographySize(typographyArticleTitle), systemColorForVariant(theme.ColorNameForeground, s.variant), typographyArticleTitle.style)
	externalLinkIcon := canvas.NewImageFromResource(iconForAction(iconExternalLink, s.variant))
	externalLinkIcon.FillMode = canvas.ImageFillContain
	externalLinkIndicator := container.NewGridWrap(fyne.NewSize(articleExternalIconSize, articleExternalIconSize), externalLinkIcon)
	titleRow := container.New(layout.NewCustomPaddedHBoxLayout(articleExternalIconSpacing), title, externalLinkIndicator)
	bodyObjects := []fyne.CanvasObject{header, titleRow}
	if summary := plainText(s.article.Summary); summary != "" {
		bodyObjects = append(bodyObjects, clampedText(summary, textWidth, typographySize(typographyArticleSummary), systemColorForVariant(articleSummaryColorName, s.variant), typographyArticleSummary.style))
	}
	s.body.Objects = bodyObjects
	s.body.Refresh()
}

func (s *articleRowState) updateReadState(read bool) {
	s.read = read
	if s.indicator == nil {
		if s.onReadStateChanged != nil {
			s.onReadStateChanged(read)
		}
		return
	}
	if read {
		s.indicator.Hide()
	} else {
		s.indicator.Show()
	}
	if s.readStatus != nil {
		s.readStatus.Text = articleReadStateLabel(read)
		s.readStatus.Refresh()
	}
	if s.onReadStateChanged != nil {
		s.onReadStateChanged(read)
	}
}

func articleRowStateFor(object fyne.CanvasObject) *articleRowState {
	if current, ok := object.(*fyne.Container); ok {
		if rowLayout, ok := current.Layout.(*articleRowLayout); ok {
			return rowLayout.state
		}
		for _, child := range current.Objects {
			if state := articleRowStateFor(child); state != nil {
				return state
			}
		}
	}
	return nil
}

func articleAccessibilityLabel(article news.Article, read bool) string {
	parts := []string{"Abrir notícia"}
	addField := func(name, value string) {
		if value = plainText(value); value != "" {
			parts = append(parts, name+": "+value)
		}
	}
	addField("Título", article.Title)
	addField("Fonte", article.Source)
	addField("Autor", article.Author)
	date := articleTime(article)
	if !date.IsZero() {
		addField("Data", date.Format("02/01/2006 15:04"))
	} else {
		addField("Data", article.Published)
	}
	addField("Resumo", article.Summary)
	parts = append(parts, "Estado: "+strings.ToLower(articleReadStateLabel(read)))
	return strings.Join(parts, ". ")
}

func articleReadStateLabel(read bool) string {
	if read {
		return "Lida"
	}
	return "Não lida"
}

type articleRowLayout struct {
	state *articleRowState
}

func (l *articleRowLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) < 2 || size.Width <= 0 {
		return
	}
	l.state.rebuild(size.Width)

	row := objects[0]
	rowHeight := row.MinSize().Height
	row.Move(fyne.NewPos(0, 0))
	row.Resize(fyne.NewSize(size.Width, rowHeight))

	separator := objects[1].(*canvas.Rectangle)
	separator.SetMinSize(fyne.NewSize(size.Width, 1))
	separator.Move(fyne.NewPos(0, rowHeight))
	separator.Resize(fyne.NewSize(size.Width, 1))
}

func (l *articleRowLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) == 0 {
		return fyne.Size{}
	}
	return fyne.NewSize(0, objects[0].MinSize().Height+1)
}

func articleContextMenu(link string, open, copyLink func(string), readChanged ...func(bool)) *fyne.Menu {
	if !isValidArticleURL(link) || open == nil || copyLink == nil {
		return nil
	}
	openItem := fyne.NewMenuItem("Abrir no navegador", func() { open(link) })
	openItem.Icon = iconForAction(iconExternalLink, currentThemeVariant())
	openItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyReturn}
	copyItem := fyne.NewMenuItem("Copiar link", func() { copyLink(link) })
	copyItem.Icon = iconForAction(iconCopyLink, currentThemeVariant())
	copyItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyC, Modifier: fyne.KeyModifierShortcutDefault}
	readItem := fyne.NewMenuItem("", nil)
	var updateReadItem func(bool)
	updateReadItem = func(isRead bool) {
		readItem.Icon = iconForAction(iconReadState, currentThemeVariant())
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
