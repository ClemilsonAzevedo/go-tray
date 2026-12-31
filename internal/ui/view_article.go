package ui

import (
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

const (
	articleListHorizontalPadding = designSpaceMedium
	articleRowHorizontalPadding  = designSpaceWide
	articleRowVerticalPadding    = designSpaceLarge
	articleFieldLineCount        = 2
	articleExternalIconSize      = 14
	articleExternalIconSpacing   = 4
	articleHeaderSpacing         = designSpaceMedium
	articleMetadataDotSize       = 2.5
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
	return articleRowForVariantWithCategories(article, open, variant, nil, onReadStateChanged, onCopied...)
}

func articleRowForVariantWithCategories(
	article news.Article,
	open func(string),
	variant fyne.ThemeVariant,
	categoryNames []string,
	onReadStateChanged func(bool),
	onCopied ...func(),
) fyne.CanvasObject {
	state := &articleRowState{
		article:       article,
		categoryNames: slices.Clone(categoryNames),
		variant:       variant,
		body:          container.New(layout.NewCustomPaddedVBoxLayout(4)),
		read:          articleIsRead(article.Link),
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
		articleRowAccessibilityLabel(article, state.read, state.categoryNames),
	)
	tappable.setHoverColor(func() color.Color { return brandAccentTint(variant, 0x70) })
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
	categoryNames      []string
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
		typographyArticleMetadata,
		articleMetadataSecondaryColorName,
		s.variant,
	)
	if s.readStatus == nil {
		s.readStatus = canvas.NewText("", systemColorForVariant(articleMetadataSecondaryColorName, s.variant))
	}
	s.readStatus.Text = articleReadStateLabel(s.read)
	statusColor := articleMetadataSecondaryColorName
	if !s.read {
		statusColor = theme.ColorNameForeground
	}
	s.readStatus.Color = systemColorForVariant(statusColor, s.variant)
	applyTypography(s.readStatus, typographyArticleMetadata)
	s.readStatus.TextStyle.Bold = !s.read
	categoryLabel := strings.Join(s.categoryNames, ", ")
	availableHeaderWidth := max(
		float32(1),
		textWidth-updated.MinSize().Width-s.readStatus.MinSize().Width-4*articleHeaderSpacing-articleMetadataDotSize,
	)
	sourceLabel := strings.ToUpper(plainText(s.article.Source))
	sourceSize := typographySize(typographyArticleMetadata)
	categorySize := sourceSize * 0.86
	categoryWidth := float32(0)
	categorySpacing := float32(articleHeaderSpacing)
	sourceWidth := min(measuredTextWidth(sourceLabel, sourceSize, typographyArticleMetadata.style), availableHeaderWidth)
	if categoryLabel != "" {
		categorySpacing = 3
		categoryWidth = min(measuredTextWidth(categoryLabel, categorySize, typographyArticleMetadata.style), availableHeaderWidth*0.42)
		categoryWidth = max(float32(1), categoryWidth)
		sourceWidth = max(float32(1), min(
			measuredTextWidth(sourceLabel, sourceSize, typographyArticleMetadata.style),
			availableHeaderWidth-categoryWidth-categorySpacing,
		))
	}
	source := clampedText(
		fitTextWithEllipsis(sourceLabel, sourceWidth, sourceSize, typographyArticleMetadata.style),
		sourceWidth,
		sourceSize,
		systemColorForVariant(articleMetadataSecondaryColorName, s.variant),
		typographyArticleMetadata.style,
	)
	categoryObjects := []fyne.CanvasObject{source}
	if categoryLabel != "" {
		categoryObjects = append(categoryObjects,
			clampedText(
				fitTextWithEllipsis(categoryLabel, categoryWidth, categorySize, typographyArticleMetadata.style),
				categoryWidth,
				categorySize,
				systemColorForVariant(theme.ColorNameDisabled, s.variant),
				typographyArticleMetadata.style,
			),
		)
	}
	sourceAndCategory := container.New(layout.NewCustomPaddedHBoxLayout(categorySpacing), categoryObjects...)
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
	headerObjects := []fyne.CanvasObject{sourceAndCategory, layout.NewSpacer(), updated, dot, s.readStatus}
	header := container.New(layout.NewCustomPaddedHBoxLayout(articleHeaderSpacing), headerObjects...)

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

func articleRowAccessibilityLabel(article news.Article, read bool, categoryNames []string) string {
	label := articleAccessibilityLabel(article, read)
	if len(categoryNames) == 0 {
		return label
	}
	return label + ". Categorias: " + strings.Join(categoryNames, ", ")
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
