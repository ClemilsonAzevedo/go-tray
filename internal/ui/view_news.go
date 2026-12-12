package ui

import (
	"image/color"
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
	app                        fyne.App
	client                     news.Service
	content                    *fyne.Container
	list                       *fyne.Container
	categoryChips              *fyne.Container
	categorySegmentLayout      *categorySegmentsLayout
	categorySelectionAnimation *fyne.Animation
	categorySelectorBackground *canvas.Rectangle
	categorySelectorScroll     *container.Scroll
	title                      *canvas.Text
	brandIcon                  *widget.Icon
	count                      *canvas.Text
	footerDot                  *canvas.Text
	updated                    *canvas.Text
	infoButton                 *toolbarButton
	settingsButton             *toolbarButton
	settingsView               *sourcesView
	separators                 []*canvas.Rectangle
	refreshButton              *toolbarButton
	refreshAction              func()
	openSettings               func()
	navigator                  *pageNavigator
	rendered                   []news.Article
	sourceArticles             []news.Article
	selectedCategory           string
	articlesLoaded             bool
	renderedIsError            bool
	message                    string
	stateActionLabel           string
	stateActionIcon            iconAction
	stateAction                func()
	lastUpdated                time.Time
	lastAttempt                time.Time
	messageColorName           fyne.ThemeColorName
	messageAlignment           fyne.TextAlign
	refreshID                  uint64
	entryAnimation             *fyne.Animation
	articleRows                []*tappable
	articleStates              []*articleRowState
	hoveredArticle             *tappable
	copyFeedbackTimer          *time.Timer
	copyFeedbackID             uint64
	copyPreviousText           string
	copyPreviousColor          color.Color
	loading                    bool
	backgroundRevalidations    map[string]int
	onTrayStateChanged         func(TrayState)
	statusIsError              bool
	motionReduced              func() bool
}

const (
	articleEntryMaxAnimatedArticles = 4
	articleEntryFadeDuration        = 180 * time.Millisecond
	articleEntryStagger             = 24 * time.Millisecond
)

func newNewsContent(a fyne.App, client news.Service, onTrayStateChanged func(TrayState)) (*fyne.Container, Commands) {
	categorySegmentLayout := &categorySegmentsLayout{}
	view := &newsView{
		app:                     a,
		client:                  client,
		list:                    container.New(layout.NewCustomPaddedVBoxLayout(0)),
		categoryChips:           container.New(categorySegmentLayout),
		categorySegmentLayout:   categorySegmentLayout,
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
	view.categorySegmentLayout.indicator = canvas.NewRectangle(categoryChipSurfaceColor(variant, true))
	view.categorySegmentLayout.indicator.CornerRadius = designRadiusChip
	view.refreshAction = view.refresh
	view.refreshButton = newToolbarButton(
		iconForAction(iconRefresh, variant),
		false,
		view.refreshAction,
		"Atualizar notícias",
	)
	view.refreshButton.setTransparentRestingBackground()
	view.refreshButton.setHoverColor(func() color.Color { return settingsHoverColor(currentThemeVariant()) })
	view.refreshButton.setIconFrames(refreshIconFrames())
	var navigator *pageNavigator
	var settingsContent fyne.CanvasObject
	openSettings := func() {
		if navigator == nil || settingsContent == nil {
			return
		}
		view.settingsView.rebuildSources()
		view.settingsView.rebuildCategories()
		navigator.navigate(settingsContent, true)
	}
	view.openSettings = openSettings
	view.settingsButton = newToolbarButton(
		iconForAction(iconSettings, variant),
		false,
		view.openSettings,
		"Configurações",
	)
	view.settingsButton.setTransparentRestingBackground()
	view.settingsButton.setHoverColor(func() color.Color { return settingsHoverColor(currentThemeVariant()) })
	view.brandIcon = widget.NewIcon(themeIcon(a.Settings().ThemeVariant(), icEyeLight, icEye))
	brand := container.New(
		layout.NewCustomPaddedHBoxLayout(designSpaceMedium),
		container.New(
			layout.NewCustomPaddedLayout(designSpaceSmall, 0, 0, 0),
			container.NewGridWrap(fyne.NewSize(20, 20), view.brandIcon),
		),
		view.title,
	)
	actions := container.New(
		layout.NewCustomPaddedHBoxLayout(designSpaceLarge),
		view.refreshButton,
		view.settingsButton,
	)
	mainHeader := container.New(
		layout.NewCustomPaddedLayout(designSpaceLarge, designSpaceLarge, designSpaceSection, designSpaceSection),
		container.New(layout.NewCustomPaddedHBoxLayout(0), brand, layout.NewSpacer(), actions),
	)
	view.rebuildCategoryChips()
	categorySelector, selectorBackground, selectorScroll := newCategorySelector(view.categoryChips, variant)
	view.categorySelectorBackground = selectorBackground
	view.categorySelectorScroll = selectorScroll
	header := container.NewVBox(
		mainHeader,
		container.New(layout.NewCustomPaddedLayout(0, designSpaceMedium, designSpacePage, designSpacePage), categorySelector),
	)

	view.footerDot = metadataText("·", typographyMetadata, statusMetadataColorName)
	view.infoButton = newToolbarButton(
		iconForAction(iconInfo, variant),
		false,
		func() { showAboutWindow(a) },
		"Sobre o Look News",
	)
	view.infoButton.setTransparentRestingBackground()
	view.infoButton.setHoverColor(func() color.Color { return settingsHoverColor(currentThemeVariant()) })
	footer := container.New(
		layout.NewCustomPaddedLayout(designSpaceMedium, designSpaceMedium, designSpaceSection, designSpaceSection),
		container.New(
			layout.NewCustomPaddedHBoxLayout(designSpaceWide),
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
	view.settingsView.onCategoriesChanged = view.refreshCategoryFilters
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
	v.stopCategorySelectionAnimation()
	if v.categorySegmentLayout != nil && v.categoryChips != nil && v.app != nil {
		v.categorySegmentLayout.selectionPosition = float32(selectedCategoryIndex(loadCategories(v.app.Preferences()), v.selectedCategory))
		v.categoryChips.Refresh()
	}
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
		v.refreshButton.setHoverColor(func() color.Color { return settingsHoverColor(variant) })
		v.refreshButton.refreshVisualState()
	}
	if v.settingsButton != nil {
		v.settingsButton.setIcon(iconForAction(iconSettings, variant))
		v.settingsButton.setHoverColor(func() color.Color { return settingsHoverColor(variant) })
		v.settingsButton.refreshVisualState()
	}
	if v.infoButton != nil {
		v.infoButton.setIcon(iconForAction(iconInfo, variant))
		v.infoButton.setHoverColor(func() color.Color { return settingsHoverColor(variant) })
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
	if v.categorySelectorBackground != nil {
		v.categorySelectorBackground.FillColor = categorySelectorTrackColor(variant)
		v.categorySelectorBackground.Refresh()
	}
	v.rebuildCategoryChipsForVariant(variant)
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
	} else if v.statusIsError {
		v.showNetworkErrorForVariant(variant)
	} else if v.message != "" {
		v.showMessageForVariant(v.message, v.messageColorName, v.messageAlignment, variant)
	}
	v.content.Refresh()
}
