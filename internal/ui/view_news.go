package ui

import (
	"context"
	"fmt"
	"image/color"
	"log/slog"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

type newsView struct {
	app              fyne.App
	client           news.Service
	content          *fyne.Container
	list             *fyne.Container
	title            *canvas.Text
	brandIcon        *widget.Icon
	count            *canvas.Text
	footerDot        *canvas.Text
	updated          *canvas.Text
	infoButton       *toolbarButton
	settingsButton   *toolbarButton
	settingsView     *sourcesView
	separators       []*canvas.Rectangle
	refreshButton    *toolbarButton
	rendered         []news.Article
	message          string
	lastUpdated      time.Time
	lastAttempt      time.Time
	messageColorName fyne.ThemeColorName
	refreshID        uint64
	entryAnimation   *fyne.Animation
	loading          bool
	statusIsError    bool
}

const (
	articleEntryFadeDuration = 220 * time.Millisecond
	articleEntryStagger      = 45 * time.Millisecond
)

func newNewsContent(a fyne.App, client news.Service) (*fyne.Container, Commands) {
	view := &newsView{
		app:     a,
		client:  client,
		list:    container.New(layout.NewCustomPaddedVBoxLayout(0)),
		count:   metadataText("0 artigos", typographyMetadata, articleMetadataSecondaryColorName),
		updated: metadataText("", typographyMetadata, statusMetadataColorName),
	}
	if updater, ok := client.(interface {
		SetBackgroundUpdateHandler(func([]string, news.Response))
	}); ok {
		updater.SetBackgroundUpdateHandler(view.onBackgroundUpdate)
	}

	view.title = canvas.NewText("look news", textMain())
	applyTypography(view.title, typographyScreenTitle)

	variant := a.Settings().ThemeVariant()
	view.refreshButton = newToolbarButton(iconForAction(iconRefresh, variant), false, view.refresh, "Atualizar notícias")
	view.refreshButton.setIconFrames(refreshIconFrames())
	var navigator *pageNavigator
	var settingsContent fyne.CanvasObject
	openSettings := func() {
		if navigator == nil || settingsContent == nil {
			return
		}
		view.settingsView.rebuildSources()
		navigator.navigate(settingsContent, true)
	}
	view.settingsButton = newToolbarButton(iconForAction(iconSettings, variant), false, openSettings, "Configurações")
	view.brandIcon = widget.NewIcon(themeIcon(a.Settings().ThemeVariant(), icEyeLight, icEye))
	brand := container.New(layout.NewCustomPaddedHBoxLayout(6),
		container.New(layout.NewCustomPaddedLayout(4, 0, 0, 0),
			container.NewGridWrap(fyne.NewSize(20, 20), view.brandIcon),
		),
		view.title,
	)
	actions := container.New(layout.NewCustomPaddedHBoxLayout(8),
		view.refreshButton,
		view.settingsButton,
	)
	header := container.New(layout.NewCustomPaddedLayout(8, 8, 14, 14),
		container.New(layout.NewCustomPaddedHBoxLayout(0), brand, layout.NewSpacer(), actions),
	)

	view.footerDot = metadataText("·", typographyMetadata, statusMetadataColorName)
	view.infoButton = newToolbarButton(iconForAction(iconInfo, variant), false, func() { showAboutWindow(a) }, "Sobre o Look News")
	footer := container.New(layout.NewCustomPaddedLayout(6, 6, 14, 14),
		container.New(layout.NewCustomPaddedHBoxLayout(10),
			view.count,
			view.footerDot,
			view.updated,
			layout.NewSpacer(),
			view.infoButton,
		),
	)
	separator := func() fyne.CanvasObject {
		line := canvas.NewRectangle(lineColor())
		line.SetMinSize(fyne.NewSize(1, 1))
		view.separators = append(view.separators, line)
		return line
	}
	scroll := container.NewVScroll(container.New(layout.NewCustomPaddedLayout(4, 4, 6, 6), view.list))

	view.content = container.NewBorder(
		header,
		container.NewVBox(separator(), footer),
		nil,
		nil,
		scroll,
	)
	view.settingsView = newSourcesView(a, client, view.refresh)
	settingsContent = view.settingsView.content(func() { navigator.navigate(view.content, false) }, a.Quit)
	navigator = newPageNavigator(view.content)
	observeTheme(a, func(variant fyne.ThemeVariant) {
		view.refreshTheme(variant)
		view.settingsView.refreshTheme(variant)
		refreshAuxiliaryWindowsTheme(variant)
	})
	view.refresh()
	view.startPolling()
	return navigator.content, Commands{Refresh: view.refresh, OpenSettings: openSettings}
}

func (v *newsView) refreshTheme(variant fyne.ThemeVariant) {
	v.title.Color = systemColorForVariant(theme.ColorNameForeground, variant)
	v.title.Refresh()
	v.brandIcon.SetResource(themeIcon(variant, icEyeLight, icEye))
	if v.refreshButton != nil {
		v.refreshButton.setIcon(iconForAction(iconRefresh, variant))
		v.refreshButton.refreshVisualState()
	}
	if v.settingsButton != nil {
		v.settingsButton.setIcon(iconForAction(iconSettings, variant))
		v.settingsButton.refreshVisualState()
	}
	if v.infoButton != nil {
		v.infoButton.setIcon(iconForAction(iconInfo, variant))
		v.infoButton.refreshVisualState()
	}
	v.count.Color = systemColorForVariant(articleMetadataSecondaryColorName, variant)
	v.count.Refresh()
	v.footerDot.Color = systemColorForVariant(statusMetadataColorName, variant)
	v.footerDot.Refresh()
	updatedColorName := statusMetadataColorName
	if v.statusIsError {
		updatedColorName = theme.ColorNameError
	}
	v.updated.Color = systemColorForVariant(updatedColorName, variant)
	v.updated.Refresh()
	if v.settingsButton != nil {
		v.settingsButton.Refresh()
	}
	for _, line := range v.separators {
		line.FillColor = systemColorForVariant(theme.ColorNameSeparator, variant)
		line.Refresh()
	}

	if len(v.rendered) > 0 {
		articles := slices.Clone(v.rendered)
		v.rendered = nil
		v.showArticlesForVariant(articles, variant)
	} else if v.message != "" {
		v.showMessageForColor(v.message, v.messageColorName)
	}
	v.content.Refresh()
}

func (v *newsView) refresh() {
	sources := loadSources(v.app)
	if len(sources) == 0 {
		v.refreshID++
		if v.loading {
			v.loading = false
			v.refreshButton.setLoading(false)
		}
		snapshot := articleSnapshot{Articles: []news.Article{}}
		if len(loadSources(v.app)) > 0 {
			snapshot = loadArticleSnapshot(v.app.Preferences())
		} else if cacheErr := saveArticleSnapshot(v.app.Preferences(), snapshot); cacheErr != nil {
			slog.Error("limpar cache de notícias", "error", cacheErr)
		}
		v.render(snapshot, nil)
		return
	}
	if v.loading {
		return
	}

	snapshot := loadArticleSnapshot(v.app.Preferences())

	v.loading = true
	v.refreshID++
	refreshID := v.refreshID
	v.refreshButton.setLoading(true)
	v.updated.Text = "atualizando..."
	v.updated.Refresh()
	if len(snapshot.Articles) == 0 {
		v.showMessage("Carregando notícias…")
	} else {
		v.showArticles(snapshot.Articles)
		v.count.Text = articleCount(snapshot.Total)
		v.count.Refresh()
	}

	go func() {
		response, err := v.client.FetchArticles(context.Background(), sources)
		if err == nil {
			updated := response.FetchedAt
			if updated.IsZero() {
				updated = time.Now()
			}
			snapshot = articleSnapshot{
				Articles: response.Articles,
				Total:    response.Total,
				Updated:  updated,
			}
		}
		fyne.Do(func() { v.completeRefresh(refreshID, sources, snapshot, err) })
	}()
}

func (v *newsView) completeRefresh(refreshID uint64, sources []string, snapshot articleSnapshot, err error) {
	if refreshID != v.refreshID {
		return
	}
	v.loading = false
	v.lastAttempt = time.Now()
	v.refreshButton.setLoading(false)
	if !slices.Equal(sources, loadSources(v.app)) {
		v.refresh()
		return
	}
	if err == nil {
		if cacheErr := saveArticleSnapshot(v.app.Preferences(), snapshot); cacheErr != nil {
			slog.Error("salvar cache de notícias", "error", cacheErr)
		}
	}
	v.render(snapshot, err)
}

func (v *newsView) onBackgroundUpdate(sources []string, response news.Response) {
	fyne.Do(func() { v.applyBackgroundUpdate(sources, response) })
}

func (v *newsView) applyBackgroundUpdate(sources []string, response news.Response) {
	if !slices.Equal(sources, loadSources(v.app)) {
		return
	}

	updated := response.FetchedAt
	if updated.IsZero() {
		updated = time.Now()
	}
	if !v.lastUpdated.IsZero() && updated.Before(v.lastUpdated) {
		return
	}

	articles := response.Articles
	if articles == nil {
		articles = []news.Article{}
	}
	snapshot := articleSnapshot{
		Articles: articles,
		Total:    response.Total,
		Updated:  updated,
	}
	if cacheErr := saveArticleSnapshot(v.app.Preferences(), snapshot); cacheErr != nil {
		slog.Error("salvar cache de notícias", "error", cacheErr)
	}
	v.render(snapshot, nil)
}

func (v *newsView) render(snapshot articleSnapshot, err error) {
	v.count.Text = articleCount(snapshot.Total)
	v.count.Refresh()
	if err != nil {
		v.statusIsError = true
		v.lastUpdated = snapshot.Updated
		if len(snapshot.Articles) > 0 {
			v.showArticles(snapshot.Articles)
			v.updated.Text = "erro · usando cache"
		} else {
			v.showMessageForColor("Não foi possível carregar as notícias.\n"+err.Error(), theme.ColorNameError)
			v.updated.Text = "erro ao atualizar"
		}
		v.updated.Color = systemColor(theme.ColorNameError)
		v.updated.Refresh()
		return
	}

	v.statusIsError = false
	if len(snapshot.Articles) == 0 {
		if len(loadSources(v.app)) == 0 {
			v.showMessage("Adicione uma fonte RSS para começar.")
		} else {
			v.showMessage("Nenhum artigo por aqui ainda.")
		}
	} else {
		v.showArticles(snapshot.Articles)
	}
	v.lastUpdated = snapshot.Updated
	v.updateUpdatedLabel()
}

func (v *newsView) showArticles(articles []news.Article) {
	v.showArticlesForVariant(articles, currentThemeVariant())
}

func (v *newsView) showArticlesForVariant(articles []news.Article, variant fyne.ThemeVariant) {
	if sameArticles(v.rendered, articles) {
		return
	}
	v.stopArticleEntryAnimation()
	objects := make([]fyne.CanvasObject, len(articles))
	var overlays []*canvas.Rectangle
	background := systemColorForVariant(theme.ColorNameBackground, variant)
	for index, article := range articles {
		row := articleRowForVariant(article, v.openArticle, variant)
		if v.app != nil && isNewArticle(article, v.rendered) {
			overlay := canvas.NewRectangle(background)
			row = container.NewStack(row, overlay)
			overlays = append(overlays, overlay)
		}
		objects[index] = row
	}
	v.list.Objects = objects
	v.rendered = slices.Clone(articles)
	v.message = ""
	v.messageColorName = ""
	v.list.Refresh()
	v.animateArticleEntries(overlays, background)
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

func (v *newsView) animateArticleEntries(overlays []*canvas.Rectangle, background color.Color) {
	if len(overlays) == 0 || v.app == nil {
		return
	}
	duration := articleEntryFadeDuration + time.Duration(len(overlays)-1)*articleEntryStagger
	var animation *fyne.Animation
	animation = fyne.NewAnimation(duration, func(progress float32) {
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
	})
	animation.Curve = fyne.AnimationLinear
	v.entryAnimation = animation
	v.app.Driver().StartAnimation(animation)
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
	return slices.EqualFunc(left, right, func(left, right news.Article) bool {
		return left.Author == right.Author &&
			left.Date.Equal(right.Date) &&
			left.Link == right.Link &&
			left.Published == right.Published &&
			left.Source == right.Source &&
			left.Summary == right.Summary &&
			slices.Equal(left.Terms, right.Terms) &&
			left.Title == right.Title
	})
}

func (v *newsView) showMessage(message string) {
	v.showMessageForColor(message, theme.ColorNameDisabled)
}

func (v *newsView) showMessageForColor(message string, colorName fyne.ThemeColorName) {
	v.stopArticleEntryAnimation()
	v.rendered = nil
	v.message = message
	v.list.Objects = []fyne.CanvasObject{
		container.NewPadded(richText(message, colorName, typographyState)),
	}
	v.messageColorName = colorName
	v.list.Refresh()
}

func (v *newsView) openArticle(rawURL string) {
	parsed, valid := parseArticleURL(rawURL)
	if !valid {
		slog.Warn("link de notícia inválido", "url", rawURL)
		return
	}
	if err := v.app.OpenURL(parsed); err != nil {
		slog.Error("abrir link de notícia", "error", err)
	}
}

func isValidArticleURL(rawURL string) bool {
	_, valid := parseArticleURL(rawURL)
	return valid
}

func parseArticleURL(rawURL string) (*url.URL, bool) {
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return nil, false
	}
	return parsed, true
}

func (v *newsView) startPolling() {
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			fyne.Do(func() {
				v.updateUpdatedLabel()
				if v.lastAttempt.IsZero() || time.Since(v.lastAttempt) >= pollInterval() {
					v.refresh()
				}
			})
		}
	}()
}

func pollInterval() time.Duration {
	const defaultInterval = 5 * time.Minute
	value := strings.TrimSpace(os.Getenv("LOOK_NEWS_POLL_INTERVAL_MS"))
	if value == "" {
		return defaultInterval
	}
	interval, err := time.ParseDuration(value + "ms")
	if err != nil || interval <= 0 {
		return defaultInterval
	}
	return interval
}

func (v *newsView) updateUpdatedLabel() {
	if v.statusIsError {
		return
	}
	if v.lastUpdated.IsZero() {
		v.updated.Text = ""
		v.updated.Color = systemColor(statusMetadataColorName)
		v.updated.Refresh()
		return
	}
	v.updated.Text = "atualizado " + ago(v.lastUpdated)
	v.updated.Color = systemColor(statusMetadataColorName)
	v.updated.Refresh()
}

func articleCount(count int) string {
	plural := "s"
	if count == 1 {
		plural = ""
	}
	return fmt.Sprintf("%d artigo%s", count, plural)
}
