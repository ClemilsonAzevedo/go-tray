package ui

import (
	"image/color"
	"slices"
	"strings"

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
	return articleRowForVariantWithReadState(article, open, variant, nil, onCopied...)
}

func articleRowForVariantWithReadState(
	article news.Article,
	open func(string),
	variant fyne.ThemeVariant,
	onReadStateChanged func(bool),
	onCopied ...func(),
) fyne.CanvasObject {
	state := &articleRowState{
		article: article,
		variant: variant,
		body:    container.New(layout.NewCustomPaddedVBoxLayout(4)),
		read:    articleIsRead(article.Link),
	}
	background := canvas.NewRectangle(color.Transparent)
	content := container.NewStack(
		background,
		container.New(
			layout.NewCustomPaddedLayout(
				articleRowVerticalPadding,
				articleRowVerticalPadding,
				articleRowHorizontalPadding,
				articleRowHorizontalPadding,
			), state.body,
		),
	)
	tappable := newTappable(
		content,
		background,
		func() {
			if setArticleRead(article.Link, true) {
				state.updateReadState(true)
			}
			if open != nil {
				open(article.Link)
			}
		},
		articleAccessibilityLabel(article, state.read),
	)
	tappable.onHoverChange = state.setHovered
	state.onReadStateChanged = func(read bool) {
		tappable.setAccessibilityLabel(articleAccessibilityLabel(article, read))
		if onReadStateChanged != nil {
			onReadStateChanged(read)
		}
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
	renderedRead       bool
	hovered            bool
	externalLinkIcon   *canvas.Image
	onReadStateChanged func(bool)
}

func (s *articleRowState) rebuild(rowWidth float32) {
	scale := currentTypographyScale()
	if rowWidth <= 0 || (rowWidth == s.width && scale == s.scale && s.read == s.renderedRead) {
		return
	}
	s.width = rowWidth
	s.scale = scale
	s.renderedRead = s.read

	textWidth := max(float32(1), rowWidth-2*articleRowHorizontalPadding)
	updated := metadataTextForVariant(
		ago(articleTime(s.article)),
		typographyMetadata,
		articleMetadataSecondaryColorName,
		s.variant,
	)
	if s.readStatus == nil {
		s.readStatus = canvas.NewText("", systemColorForVariant(articleMetadataSecondaryColorName, s.variant))
	}
	s.readStatus.Text = articleReadStateLabel(s.read)
	s.readStatus.Color = systemColorForVariant(articleMetadataSecondaryColorName, s.variant)
	applyTypography(s.readStatus, typographyMetadata)
	sourceWidth := max(
		float32(1),
		textWidth-updated.MinSize().Width-s.readStatus.MinSize().Width-3*articleHeaderSpacing-articleMetadataDotSize,
	)
	source := clampedText(
		strings.ToUpper(plainText(s.article.Source)),
		sourceWidth,
		typographySize(typographyMetadata),
		systemColorForVariant(articleMetadataSecondaryColorName, s.variant),
		typographyMetadata.style,
	)
	if s.indicator == nil {
		s.indicator = canvas.NewCircle(systemColorForVariant(articleAccentColorName, s.variant))
	} else {
		s.indicator.FillColor = systemColorForVariant(articleAccentColorName, s.variant)
	}
	if s.read {
		s.indicator.Hide()
	} else {
		s.indicator.Show()
	}
	dot := container.NewCenter(
		container.NewGridWrap(
			fyne.NewSize(articleMetadataDotSize, articleMetadataDotSize),
			s.indicator,
		),
	)
	header := container.New(layout.NewCustomPaddedHBoxLayout(articleHeaderSpacing), source, dot, updated, s.readStatus)

	titleWidth := max(float32(1), textWidth-articleExternalIconSize-articleExternalIconSpacing)
	title := clampedText(
		plainText(s.article.Title),
		titleWidth,
		typographySize(typographyArticleTitle),
		systemColorForVariant(theme.ColorNameForeground, s.variant),
		typographyArticleTitle.style,
	)
	if s.externalLinkIcon == nil {
		s.externalLinkIcon = canvas.NewImageFromResource(iconForAction(iconExternalLink, s.variant))
	} else {
		s.externalLinkIcon.Resource = iconForAction(iconExternalLink, s.variant)
	}
	s.externalLinkIcon.FillMode = canvas.ImageFillContain
	if s.hovered {
		s.externalLinkIcon.Show()
	} else {
		s.externalLinkIcon.Hide()
	}
	externalLinkIndicator := container.NewGridWrap(
		fyne.NewSize(articleExternalIconSize, articleExternalIconSize),
		s.externalLinkIcon,
	)
	titleRow := container.New(layout.NewCustomPaddedHBoxLayout(articleExternalIconSpacing), title, externalLinkIndicator)
	bodyObjects := []fyne.CanvasObject{header, titleRow}
	if summary := plainText(s.article.Summary); summary != "" {
		bodyObjects = append(
			bodyObjects,
			clampedText(
				summary,
				textWidth,
				typographySize(typographyArticleSummary),
				systemColorForVariant(articleSummaryColorName, s.variant),
				typographyArticleSummary.style,
			),
		)
	}
	s.body.Objects = bodyObjects
	s.body.Refresh()
}

func (s *articleRowState) updateReadState(read bool) {
	s.read = read
	s.rebuild(s.width)
	if s.indicator != nil {
		if read {
			s.indicator.Hide()
		} else {
			s.indicator.Show()
		}
	}
	if s.readStatus != nil {
		s.readStatus.Text = articleReadStateLabel(read)
		s.readStatus.Refresh()
	}
	if s.onReadStateChanged != nil {
		s.onReadStateChanged(read)
	}
}

func (s *articleRowState) setHovered(hovered bool) {
	s.hovered = hovered
	if s.externalLinkIcon == nil {
		return
	}
	if hovered {
		s.externalLinkIcon.Show()
	} else {
		s.externalLinkIcon.Hide()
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
	var updateReadItem func(bool)
	openItem := fyne.NewMenuItem(
		"Abrir no navegador", func() {
			if setArticleRead(link, true) {
				updateReadItem(true)
				if len(readChanged) > 0 && readChanged[0] != nil {
					readChanged[0](true)
				}
			}
			open(link)
		},
	)
	openItem.Icon = iconForAction(iconExternalLink, currentThemeVariant())
	openItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyReturn}
	copyItem := fyne.NewMenuItem("Copiar link", func() { copyLink(link) })
	copyItem.Icon = iconForAction(iconCopyLink, currentThemeVariant())
	copyItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyC, Modifier: fyne.KeyModifierShortcutDefault}
	readItem := fyne.NewMenuItem("", nil)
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
	updated := slices.DeleteFunc(
		slices.Clone(readLinks), func(current string) bool {
			return current == link
		},
	)
	if isRead {
		updated = append(updated, link)
	}
	preferences.SetStringList(articleReadStatePreference, updated)
	return true
}
