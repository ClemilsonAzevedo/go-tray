package ui

import (
	"image/color"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

func (v *newsView) showArticles(articles []news.Article) {
	v.sourceArticles = slices.Clone(articles)
	v.articlesLoaded = true
	if v.app == nil {
		v.showArticlesForVariant(articles, currentThemeVariant())
		return
	}
	v.showArticlesForSelectedCategory(currentThemeVariant())
}

func (v *newsView) showArticlesForVariant(articles []news.Article, variant fyne.ThemeVariant) {
	v.showArticlesForVariantWithRefresh(articles, variant, false)
}

func (v *newsView) showArticlesForVariantWithRefresh(articles []news.Article, variant fyne.ThemeVariant, force bool) {
	if !force && sameArticles(v.rendered, articles) && v.renderedIsError == v.statusIsError {
		return
	}
	v.stopArticleEntryAnimation()
	v.hoveredArticle = nil
	objects := make([]fyne.CanvasObject, 0, len(articles)+1)
	var overlays []*canvas.Rectangle
	rows := make([]*tappable, 0, len(articles))
	states := make([]*articleRowState, 0, len(articles))
	background := systemColorForVariant(theme.ColorNameBackground, variant)
	var entryAnimationFlags []bool
	var categories []newsCategory
	var categoryIndex categoryArticleIndex
	if v.app != nil {
		entryAnimationFlags = articleEntryFlags(articles, v.rendered, articleEntryMaxAnimatedArticles)
		categories = loadCategories(v.app.Preferences())
		categoryIndex = newCategoryArticleIndex(categories)
	}
	if v.statusIsError {
		objects = append(objects, cacheErrorNotice(variant, v.refreshAction))
	}
	for index, article := range articles {
		row := articleRowForVariantWithCategories(
			article,
			v.openArticle,
			variant,
			categoryIndex.namesForArticle(article),
			func(bool) { v.publishTrayState() },
			v.showCopyFeedback,
		)
		if state := articleRowStateFor(row); state != nil {
			states = append(states, state)
		}
		if rowTappable := articleTappable(row); rowTappable != nil {
			index := len(rows)
			rowTappable.onNavigate = func(key fyne.KeyName) { v.focusAdjacentArticle(index, key) }
			onHoverChange := rowTappable.onHoverChange
			rowTappable.onHoverChange = func(hovered bool) {
				if onHoverChange != nil {
					onHoverChange(hovered)
				}
				v.setHoveredArticle(rowTappable, hovered)
			}
			rows = append(rows, rowTappable)
		}
		if v.app != nil && index < len(entryAnimationFlags) && entryAnimationFlags[index] {
			overlay := canvas.NewRectangle(background)
			row = container.NewStack(row, overlay)
			overlays = append(overlays, overlay)
		}
		objects = append(objects, row)
	}
	v.list.Objects = objects
	v.articleRows = rows
	v.articleStates = states
	v.rendered = slices.Clone(articles)
	v.renderedIsError = v.statusIsError
	v.message = ""
	v.messageColorName = ""
	v.stateActionLabel = ""
	v.stateAction = nil
	v.list.Refresh()
	v.animateArticleEntries(overlays, background)
	v.publishTrayState()
}

func (v *newsView) setHoveredArticle(row *tappable, hovered bool) {
	if hovered {
		v.hoveredArticle = row
	} else if v.hoveredArticle == row {
		v.hoveredArticle = nil
	}
}

func (v *newsView) refreshTypography() {
	for _, text := range []*canvas.Text{v.title, v.count, v.footerDot, v.updated} {
		if text != nil {
			role := typographyMetadata
			if text == v.title {
				role = typographyScreenTitle
			}
			applyTypography(text, role)
			text.Refresh()
		}
	}
	for _, state := range v.articleStates {
		state.rebuild(state.width)
		state.body.Refresh()
	}
	if v.list != nil {
		v.list.Refresh()
	}
	if v.settingsView != nil {
		v.settingsView.refreshTypography()
	}
	v.rebuildCategoryChips()
}

func (v *newsView) copyHoveredArticle() {
	if v.hoveredArticle != nil && v.hoveredArticle.hovered && v.hoveredArticle.onCopy != nil {
		v.hoveredArticle.onCopy()
		return
	}
	for _, row := range v.articleRows {
		if row.focused && row.onCopy != nil {
			row.onCopy()
			return
		}
	}
}

func (v *newsView) focusAdjacentArticle(index int, key fyne.KeyName) {
	next := index
	switch key {
	case fyne.KeyUp:
		next--
	case fyne.KeyDown:
		next++
	default:
		return
	}
	if next < 0 || next >= len(v.articleRows) {
		return
	}

	app := v.app
	if app == nil {
		app = fyne.CurrentApp()
	}
	if app == nil {
		return
	}
	targetCanvas := app.Driver().CanvasForObject(v.list)
	if targetCanvas != nil {
		targetCanvas.Focus(v.articleRows[next])
	}
}

func (v *newsView) showCopyFeedback() {
	if v.updated == nil {
		return
	}
	if v.copyFeedbackTimer == nil {
		v.copyPreviousText = v.updated.Text
		v.copyPreviousColor = v.updated.Color
	} else {
		v.copyFeedbackTimer.Stop()
	}

	v.copyFeedbackID++
	feedbackID := v.copyFeedbackID
	v.updated.Text = "Link copiado"
	v.updated.Color = systemColor(theme.ColorNameSuccess)
	v.updated.Refresh()
	v.copyFeedbackTimer = time.AfterFunc(
		2*time.Second, func() {
			fyne.Do(func() { v.finishCopyFeedback(feedbackID) })
		},
	)
}

func (v *newsView) finishCopyFeedback(feedbackID uint64) {
	if feedbackID != v.copyFeedbackID || v.copyFeedbackTimer == nil || v.updated == nil {
		return
	}
	v.copyFeedbackTimer = nil
	v.updated.Text = v.copyPreviousText
	v.updated.Color = v.copyPreviousColor
	v.updated.Refresh()
}

func (v *newsView) cancelCopyFeedback() {
	if v.copyFeedbackTimer != nil {
		v.copyFeedbackTimer.Stop()
		v.copyFeedbackTimer = nil
	}
	v.copyFeedbackID++
}

func (v *newsView) clearCopyFeedback() {
	if v.copyFeedbackTimer == nil {
		return
	}
	v.cancelCopyFeedback()
	if v.updated == nil {
		return
	}
	v.updated.Text = v.copyPreviousText
	v.updated.Color = v.copyPreviousColor
	v.updated.Refresh()
}

func isNewArticle(article news.Article, existing []news.Article) bool {
	for _, current := range existing {
		if article.Link != "" && article.Link == current.Link {
			return false
		}
		if article.Link == "" && current.Link == "" && sameArticles([]news.Article{article}, []news.Article{current}) {
			return false
		}
	}
	return true
}

func articleEntryFlags(articles, existing []news.Article, limit int) []bool {
	if limit <= 0 || len(articles) == 0 {
		return nil
	}
	flags := make([]bool, len(articles))
	var existingLinks map[string]struct{}
	for _, article := range existing {
		if article.Link == "" {
			continue
		}
		if existingLinks == nil {
			existingLinks = make(map[string]struct{}, len(existing))
		}
		existingLinks[article.Link] = struct{}{}
	}

	remaining := limit
	for index, article := range articles {
		if remaining == 0 {
			break
		}
		isNew := false
		if article.Link != "" {
			_, exists := existingLinks[article.Link]
			isNew = !exists
		} else {
			isNew = isNewArticle(article, existing)
		}
		if isNew {
			flags[index] = true
			remaining--
		}
	}
	return flags
}

func (v *newsView) animateArticleEntries(overlays []*canvas.Rectangle, background color.Color) {
	if len(overlays) == 0 || v.app == nil {
		return
	}
	if v.reduceMotion() {
		for _, overlay := range overlays {
			overlay.Hide()
		}
		return
	}
	duration := articleEntryDuration(len(overlays))
	var animation *fyne.Animation
	animation = fyne.NewAnimation(
		duration, func(progress float32) {
			elapsed := time.Duration(float64(duration) * float64(progress))
			for index, overlay := range overlays {
				entryProgress := float32(elapsed-time.Duration(index)*articleEntryStagger) / float32(articleEntryFadeDuration)
				if entryProgress < 0 {
					entryProgress = 0
				} else if entryProgress > 1 {
					entryProgress = 1
				}
				overlay.FillColor = articleEntryOverlayColor(background, entryProgress)
				overlay.Refresh()
			}
			if progress >= 1 && v.entryAnimation == animation {
				v.entryAnimation = nil
			}
		},
	)
	animation.Curve = fyne.AnimationLinear
	v.entryAnimation = animation
	v.app.Driver().StartAnimation(animation)
}

func (v *newsView) reduceMotion() bool {
	if v.motionReduced != nil {
		return v.motionReduced()
	}
	return shouldReduceMotion()
}

func articleEntryDuration(animatedArticles int) time.Duration {
	if animatedArticles <= 0 {
		return 0
	}
	if animatedArticles > articleEntryMaxAnimatedArticles {
		animatedArticles = articleEntryMaxAnimatedArticles
	}
	return articleEntryFadeDuration + time.Duration(animatedArticles-1)*articleEntryStagger
}

func (v *newsView) stopArticleEntryAnimation() {
	if v.entryAnimation == nil || v.app == nil {
		return
	}
	v.app.Driver().StopAnimation(v.entryAnimation)
	v.entryAnimation = nil
}

func articleEntryOverlayColor(background color.Color, progress float32) color.NRGBA {
	if progress < 0 {
		progress = 0
	} else if progress > 1 {
		progress = 1
	}
	fill := color.NRGBAModel.Convert(background).(color.NRGBA)
	fill.A = uint8(float32(fill.A) * (1 - fyne.AnimationEaseOut(progress)))
	return fill
}

func sameArticles(left, right []news.Article) bool {
	return slices.EqualFunc(
		left, right, func(left, right news.Article) bool {
			return left.Author == right.Author &&
				left.Date.Equal(right.Date) &&
				left.Link == right.Link &&
				left.Published == right.Published &&
				left.Source == right.Source &&
				left.SourceURL == right.SourceURL &&
				left.Summary == right.Summary &&
				slices.Equal(left.Terms, right.Terms) &&
				left.Title == right.Title
		},
	)
}
