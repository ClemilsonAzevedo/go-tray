package ui

import (
	"fmt"
	"image/color"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func (v *newsView) showMessage(message string) {
	v.stateActionLabel = ""
	v.stateAction = nil
	v.showMessageForColor(message, theme.ColorNameDisabled)
}

func (v *newsView) showActionMessage(message string, colorName fyne.ThemeColorName, actionLabel string, actionIcon iconAction, action func()) {
	v.stateActionLabel = actionLabel
	v.stateActionIcon = actionIcon
	v.stateAction = action
	v.showMessageForAlignment(message, colorName, fyne.TextAlignCenter)
}

func (v *newsView) showMessageForColor(message string, colorName fyne.ThemeColorName) {
	v.showMessageForAlignment(message, colorName, fyne.TextAlignCenter)
}

func (v *newsView) showMessageForAlignment(message string, colorName fyne.ThemeColorName, alignment fyne.TextAlign) {
	v.showMessageForVariant(message, colorName, alignment, currentThemeVariant())
}

func (v *newsView) showMessageForVariant(message string, colorName fyne.ThemeColorName, alignment fyne.TextAlign, variant fyne.ThemeVariant) {
	v.stopArticleEntryAnimation()
	v.hoveredArticle = nil
	v.articleRows = nil
	v.articleStates = nil
	v.rendered = nil
	v.renderedIsError = false
	v.message = message
	v.messageAlignment = alignment
	if v.stateActionLabel != "" && v.stateAction != nil {
		card := newsStatusCard(
			variant,
			iconInfo,
			message,
			"",
			v.stateActionLabel,
			v.stateActionIcon,
			v.stateAction,
		)
		v.list.Objects = []fyne.CanvasObject{container.New(
			layout.NewCustomPaddedLayout(
				designSpaceContent,
				designSpacePage,
				designSpaceContent,
				designSpaceContent,
			), card,
		)}
	} else {
		messageText := richText(message, colorName, typographyState)
		if segment, ok := messageText.Segments[0].(*widget.TextSegment); ok {
			segment.Style.Alignment = alignment
			messageText.Refresh()
		}
		state := container.New(layout.NewCustomPaddedVBoxLayout(designSpaceRoomy), messageText)
		v.list.Objects = []fyne.CanvasObject{container.New(
			layout.NewCustomPaddedLayout(
				designSpaceContent,
				designSpacePage,
				designSpaceContent,
				designSpaceContent,
			), state,
		)}
	}
	v.messageColorName = colorName
	v.list.Refresh()
}

func (v *newsView) showNetworkError() {
	v.showNetworkErrorForVariant(currentThemeVariant())
}

func (v *newsView) showNetworkErrorForVariant(variant fyne.ThemeVariant) {
	v.showStatusCardMessage(
		variant,
		iconOffline,
		"Falha ao carregar notícias",
		"Verifique sua conexão e tente novamente.",
		statusMetadataColorName,
		"Tentar novamente",
		v.refreshAction,
	)
}

func (v *newsView) showEmptySourcesMessage() {
	v.showStatusCardMessage(
		currentThemeVariant(),
		iconAddFeed,
		"Adicione uma fonte RSS para começar.",
		"",
		theme.ColorNameDisabled,
		"Gerenciar fontes",
		v.openSettings,
	)
}

func (v *newsView) showStatusCardMessage(variant fyne.ThemeVariant, symbol iconAction, message string, description string, colorName fyne.ThemeColorName, actionLabel string, action func()) {
	v.stopArticleEntryAnimation()
	v.hoveredArticle = nil
	v.articleRows = nil
	v.articleStates = nil
	v.rendered = nil
	v.renderedIsError = false
	v.message = message
	v.messageAlignment = fyne.TextAlignCenter
	v.messageColorName = colorName
	v.stateActionLabel = actionLabel
	v.stateActionIcon = ""
	v.stateAction = action

	alert := newsStatusCard(
		variant,
		symbol,
		v.message,
		description,
		v.stateActionLabel,
		"",
		v.stateAction,
	)
	v.list.Objects = []fyne.CanvasObject{container.New(
		layout.NewCustomPaddedLayout(
			designSpaceSmall,
			designSpaceSmall,
			designSpaceContent,
			designSpaceContent,
		), alert,
	)}
	v.list.Refresh()
}

func newsStatusCard(variant fyne.ThemeVariant, symbol iconAction, title string, description string, actionLabel string, actionIcon iconAction, action func()) fyne.CanvasObject {
	titleText := richText(title, theme.ColorNameForeground, typographyArticleTitle)
	alignLeading := func(text *widget.RichText) {
		if segment, ok := text.Segments[0].(*widget.TextSegment); ok {
			segment.Style.Alignment = fyne.TextAlignLeading
			text.Refresh()
		}
	}
	alignLeading(titleText)
	textObjects := []fyne.CanvasObject{titleText}
	if description != "" {
		descriptionText := richText(description, statusMetadataColorName, typographyState)
		alignLeading(descriptionText)
		textObjects = append(textObjects, descriptionText)
	}

	statusIcon := canvas.NewImageFromResource(iconForAction(symbol, variant))
	statusIcon.FillMode = canvas.ImageFillContain
	icon := container.NewCenter(container.NewGridWrap(fyne.NewSize(24, 24), statusIcon))

	var actionButton fyne.CanvasObject
	if action != nil && actionLabel != "" {
		background := canvas.NewRectangle(newsStatusActionSurfaceColor(variant))
		background.CornerRadius = designRadiusChip
		if actionIcon == "" {
			buttonBackground := canvas.NewRectangle(color.Transparent)
			buttonBackground.CornerRadius = designRadiusChip
			label := canvas.NewText(actionLabel, systemColorForVariant(theme.ColorNameForeground, variant))
			label.TextSize = typographyMetadata.size
			label.TextStyle = typographyMetadata.style
			button := newTappable(container.NewStack(buttonBackground, label), buttonBackground, action, actionLabel)
			button.setHoverColor(func() color.Color { return newsStatusActionHoverColor(variant) })
			actionButton = container.NewStack(
				background,
				container.New(
					layout.NewCustomPaddedLayout(
						designSpaceLarge,
						designSpaceLarge,
						designSpaceLarge,
						designSpaceLarge,
					), button,
				),
			)
		} else {
			button := newAccessibleActionButton(actionLabel, iconForAction(actionIcon, variant), action)
			actionButton = container.NewStack(
				background,
				container.New(
					layout.NewCustomPaddedLayout(
						designSpaceInset,
						designSpaceInset,
						designSpaceInset,
						designSpaceInset,
					), button,
				),
			)
		}
		actionButton = container.NewCenter(actionButton)
	}

	text := container.New(layout.NewCustomPaddedVBoxLayout(-designSpaceSection), textObjects...)
	content := container.NewBorder(nil, nil, icon, actionButton, text)
	background := canvas.NewRectangle(settingsSurfaceColor(variant))
	background.CornerRadius = designRadiusSurface
	return container.NewStack(
		background,
		container.New(
			layout.NewCustomPaddedLayout(designSpaceSmall, designSpaceSmall, designSpaceRoomy, designSpaceRoomy),
			content,
		),
	)
}

func newsStatusActionSurfaceColor(variant fyne.ThemeVariant) color.Color {
	return mixSettingsColors(
		settingsSurfaceColor(variant),
		systemColorForVariant(theme.ColorNameForeground, variant),
		0.08,
	)
}

func newsStatusActionHoverColor(variant fyne.ThemeVariant) color.Color {
	highlight := systemColorForVariant(theme.ColorNameBackground, variant)
	if variant == theme.VariantDark {
		highlight = systemColorForVariant(theme.ColorNameForeground, variant)
	}
	return mixSettingsColors(newsStatusActionSurfaceColor(variant), highlight, 0.14)
}

func cacheErrorNotice(variant fyne.ThemeVariant, retry func()) fyne.CanvasObject {
	return newsStatusCard(
		variant,
		iconOffline,
		"Sem conexão",
		"Mostrando artigos salvos",
		"Tentar novamente",
		"",
		retry,
	)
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
			fyne.Do(
				func() {
					v.updateUpdatedLabel()
					if v.lastAttempt.IsZero() || time.Since(v.lastAttempt) >= pollInterval() {
						v.refresh()
					}
				},
			)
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
	if v.statusIsError || v.copyFeedbackTimer != nil {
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
			v.sourceArticles = nil
			v.articlesLoaded = false
			v.showNetworkError()
			v.updated.Text = "erro ao atualizar"
		}
		v.updated.Color = systemColor(theme.ColorNameError)
		v.updated.Refresh()
		return
	}

	v.statusIsError = false
	if len(snapshot.Articles) == 0 {
		v.sourceArticles = nil
		v.articlesLoaded = false
		if len(loadSources(v.app)) == 0 {
			v.showEmptySourcesMessage()
		} else {
			v.showActionMessage(
				"Nenhum artigo por aqui ainda.",
				theme.ColorNameDisabled,
				"Atualizar notícias",
				iconRefresh,
				v.refreshAction,
			)
		}
	} else {
		v.showArticles(snapshot.Articles)
	}
	v.lastUpdated = snapshot.Updated
	v.updateUpdatedLabel()
}
