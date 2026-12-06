package ui

import (
	"context"
	"image/color"
	"log/slog"
	"slices"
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
	app                     fyne.App
	client                  news.Service
	content                 *fyne.Container
	list                    *fyne.Container
	title                   *canvas.Text
	brandIcon               *widget.Icon
	count                   *canvas.Text
	footerDot               *canvas.Text
	updated                 *canvas.Text
	infoButton              *toolbarButton
	settingsButton          *toolbarButton
	settingsView            *sourcesView
	separators              []*canvas.Rectangle
	refreshButton           *toolbarButton
	refreshAction           func()
	openSettings            func()
	navigator               *pageNavigator
	rendered                []news.Article
	renderedIsError         bool
	message                 string
	stateActionLabel        string
	stateActionIcon         iconAction
	stateAction             func()
	stateActionCompact      bool
	lastUpdated             time.Time
	lastAttempt             time.Time
	messageColorName        fyne.ThemeColorName
	messageAlignment        fyne.TextAlign
	refreshID               uint64
	entryAnimation          *fyne.Animation
	articleRows             []*tappable
	articleStates           []*articleRowState
	hoveredArticle          *tappable
	copyFeedbackTimer       *time.Timer
	copyFeedbackID          uint64
	copyPreviousText        string
	copyPreviousColor       color.Color
	loading                 bool
	backgroundRevalidations map[string]int
	onTrayStateChanged      func(TrayState)
	statusIsError           bool
	motionReduced           func() bool
}

const (
	articleEntryMaxAnimatedArticles = 4
	articleEntryFadeDuration        = 180 * time.Millisecond
	articleEntryStagger             = 24 * time.Millisecond
)

func newNewsContent(a fyne.App, client news.Service, onTrayStateChanged func(TrayState)) (*fyne.Container, Commands) {
	view := &newsView{
		app:                     a,
		client:                  client,
		list:                    container.New(layout.NewCustomPaddedVBoxLayout(0)),
		count:                   metadataText("0 artigos", typographyMetadata, articleMetadataSecondaryColorName),
		updated:                 metadataText("", typographyMetadata, statusMetadataColorName),
		onTrayStateChanged:      onTrayStateChanged,
		backgroundRevalidations: make(map[string]int),
	}
	if updater, ok := client.(interface {
		SetBackgroundUpdateHandler(func([]string, news.Response))
	}); ok {
		updater.SetBackgroundUpdateHandler(view.onBackgroundUpdate)
	}
	if updater, ok := client.(interface {
		SetBackgroundRevalidationHandler(func([]string, bool))
	}); ok {
		updater.SetBackgroundRevalidationHandler(view.onBackgroundRevalidation)
	}

	view.title = canvas.NewText("look news", textMain())
	applyTypography(view.title, typographyScreenTitle)

	variant := a.Settings().ThemeVariant()
	view.refreshAction = view.refresh
	view.refreshButton = newToolbarButton(
		iconForAction(iconRefresh, variant),
		false,
		view.refreshAction,
		"Atualizar notícias",
	)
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
	view.openSettings = openSettings
	view.settingsButton = newToolbarButton(
		iconForAction(iconSettings, variant),
		false,
		view.openSettings,
		"Configurações",
	)
	view.brandIcon = widget.NewIcon(themeIcon(a.Settings().ThemeVariant(), icEyeLight, icEye))
	brand := container.New(
		layout.NewCustomPaddedHBoxLayout(6),
		container.New(
			layout.NewCustomPaddedLayout(4, 0, 0, 0),
			container.NewGridWrap(fyne.NewSize(20, 20), view.brandIcon),
		),
		view.title,
	)
	actions := container.New(
		layout.NewCustomPaddedHBoxLayout(8),
		view.refreshButton,
		view.settingsButton,
	)
	header := container.New(
		layout.NewCustomPaddedLayout(8, 8, 14, 14),
		container.New(layout.NewCustomPaddedHBoxLayout(0), brand, layout.NewSpacer(), actions),
	)

	view.footerDot = metadataText("·", typographyMetadata, statusMetadataColorName)
	view.infoButton = newToolbarButton(
		iconForAction(iconInfo, variant),
		false,
		func() { showAboutWindow(a) },
		"Sobre o Look News",
	)
	footer := container.New(
		layout.NewCustomPaddedLayout(6, 6, 14, 14),
		container.New(
			layout.NewCustomPaddedHBoxLayout(10),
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
	view.settingsView.onTextSizeChanged = view.refreshTypography
	settingsContent = view.settingsView.content(func() { navigator.navigate(view.content, false) }, a.Quit)
	navigator = newPageNavigator(view.content)
	view.navigator = navigator
	observeTheme(
		a, func(variant fyne.ThemeVariant) {
			view.refreshTheme(variant)
			view.settingsView.refreshTheme(variant)
			refreshAuxiliaryWindowsTheme(variant)
		},
	)
	view.refresh()
	view.startPolling()
	return navigator.content, Commands{
		Refresh:             view.refreshAction,
		OpenSettings:        view.openSettings,
		CopyHoveredArticle:  view.copyHoveredArticle,
		ResetTransientState: view.resetTransientState,
	}
}

func (v *newsView) resetTransientState() {
	v.stopArticleEntryAnimation()
	v.clearCopyFeedback()
	if v.app != nil {
		canvasObject := fyne.CanvasObject(v.content)
		if v.navigator != nil {
			canvasObject = v.navigator.content
		}
		if canvasForObject := v.app.Driver().CanvasForObject(canvasObject); canvasForObject != nil {
			canvasForObject.Unfocus()
		}
	}
	for _, row := range v.articleRows {
		row.resetInteractionState()
	}
	v.hoveredArticle = nil
	if v.settingsView != nil {
		v.settingsView.resetTransientState()
	}
	if v.navigator != nil {
		v.navigator.reset(v.content)
	}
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
	if v.copyFeedbackTimer != nil {
		updatedColorName = theme.ColorNameSuccess
	} else if v.statusIsError {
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
		v.showMessageForAlignment(v.message, v.messageColorName, v.messageAlignment)
	}
	v.content.Refresh()
}

func (v *newsView) refresh() {
	sources := loadSources(v.app)
	if len(sources) == 0 {
		v.cancelCopyFeedback()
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
	v.cancelCopyFeedback()

	snapshot := loadArticleSnapshot(v.app.Preferences())

	v.loading = true
	v.publishTrayState()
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

func (v *newsView) onBackgroundRevalidation(sources []string, active bool) {
	fyne.Do(func() { v.applyBackgroundRevalidation(sources, active) })
}

func (v *newsView) applyBackgroundRevalidation(sources []string, active bool) {
	if v.backgroundRevalidations == nil {
		v.backgroundRevalidations = make(map[string]int)
	}
	key := sourceListKey(sources)
	if active {
		v.backgroundRevalidations[key]++
	} else if v.backgroundRevalidations[key] <= 1 {
		delete(v.backgroundRevalidations, key)
	} else {
		v.backgroundRevalidations[key]--
	}
	v.publishTrayState()
}

func (v *newsView) trayState() TrayState {
	state := TrayState{Loading: v.loading}
	if v.app == nil {
		return state
	}
	sources := loadSources(v.app)
	state.Loading = state.Loading || v.backgroundRevalidations[sourceListKey(sources)] > 0
	state.HasUnread = hasUnreadArticles(v.app.Preferences(), v.rendered)
	return state
}

func (v *newsView) publishTrayState() {
	if v.onTrayStateChanged != nil {
		v.onTrayStateChanged(v.trayState())
	}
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
	defer v.publishTrayState()
	v.cancelCopyFeedback()
	v.count.Text = articleCount(snapshot.Total)
	v.count.Refresh()
	if err != nil {
		v.statusIsError = true
		v.lastUpdated = snapshot.Updated
		if len(snapshot.Articles) > 0 {
			v.showArticles(snapshot.Articles)
			v.updated.Text = "erro · usando cache"
		} else {
			v.showActionMessage(
				"Não foi possível carregar as notícias.",
				theme.ColorNameError,
				"Tentar novamente",
				iconRefresh,
				v.refreshAction,
				false,
			)
			v.updated.Text = "erro ao atualizar"
		}
		v.updated.Color = systemColor(theme.ColorNameError)
		v.updated.Refresh()
		return
	}

	v.statusIsError = false
	if len(snapshot.Articles) == 0 {
		if len(loadSources(v.app)) == 0 {
			v.showActionMessage(
				"Adicione uma fonte RSS para começar.",
				theme.ColorNameDisabled,
				"Gerenciar fontes",
				iconSettings,
				v.openSettings,
				false,
			)
		} else {
			v.showActionMessage(
				"Nenhum artigo por aqui ainda.",
				theme.ColorNameDisabled,
				"Atualizar notícias",
				iconRefresh,
				v.refreshAction,
				true,
			)
		}
	} else {
		v.showArticles(snapshot.Articles)
	}
	v.lastUpdated = snapshot.Updated
	v.updateUpdatedLabel()
}
