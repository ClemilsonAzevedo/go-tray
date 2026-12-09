package ui

import (
	"fmt"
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
	v.stateActionCompact = false
	v.showMessageForColor(message, theme.ColorNameDisabled)
}

func (v *newsView) showActionMessage(message string, colorName fyne.ThemeColorName, actionLabel string, actionIcon iconAction, action func(), compact bool) {
	v.stateActionLabel = actionLabel
	v.stateActionIcon = actionIcon
	v.stateAction = action
	v.stateActionCompact = compact
	v.showMessageForAlignment(message, colorName, fyne.TextAlignCenter)
}

func (v *newsView) showMessageForColor(message string, colorName fyne.ThemeColorName) {
	v.showMessageForAlignment(message, colorName, fyne.TextAlignCenter)
}

func (v *newsView) showMessageForAlignment(message string, colorName fyne.ThemeColorName, alignment fyne.TextAlign) {
	v.stopArticleEntryAnimation()
	v.hoveredArticle = nil
	v.articleRows = nil
	v.articleStates = nil
	v.rendered = nil
	v.renderedIsError = false
	v.message = message
	v.messageAlignment = alignment
	messageText := richText(message, colorName, typographyState)
	if segment, ok := messageText.Segments[0].(*widget.TextSegment); ok {
		segment.Style.Alignment = alignment
		messageText.Refresh()
	}
	stateObjects := []fyne.CanvasObject{messageText}
	if v.stateActionLabel != "" && v.stateAction != nil {
		var icon fyne.Resource
		if !v.stateActionCompact {
			icon = iconForAction(v.stateActionIcon, currentThemeVariant())
		}
		button := newAccessibleActionButton(
			v.stateActionLabel,
			icon,
			v.stateAction,
		)
		stateObjects = append(stateObjects, container.NewCenter(button))
	}
	state := container.New(layout.NewCustomPaddedVBoxLayout(designSpaceRoomy), stateObjects...)
	v.list.Objects = []fyne.CanvasObject{container.New(layout.NewCustomPaddedLayout(designSpaceContent, designSpacePage, designSpaceContent, designSpaceContent), state)}
	v.messageColorName = colorName
	v.list.Refresh()
}

func (v *newsView) showNetworkError() {
	v.stopArticleEntryAnimation()
	v.hoveredArticle = nil
	v.articleRows = nil
	v.articleStates = nil
	v.rendered = nil
	v.renderedIsError = false
	v.message = "Falha ao carregar notícias"
	v.messageAlignment = fyne.TextAlignCenter
	v.messageColorName = statusMetadataColorName
	v.stateActionLabel = "Tentar novamente"
	v.stateActionIcon = iconRefresh
	v.stateAction = v.refreshAction
	v.stateActionCompact = false

	alert := container.NewCenter(newsAlertCard(
		currentThemeVariant(),
		v.message,
		v.stateActionLabel,
		v.stateAction,
	))
	v.list.Objects = []fyne.CanvasObject{container.New(layout.NewCustomPaddedLayout(designSpaceContent, designSpacePage, designSpaceContent, designSpaceContent), alert)}
	v.list.Refresh()
}

func newsAlertCard(variant fyne.ThemeVariant, title string, actionLabel string, action func()) fyne.CanvasObject {
	message := richText(title, statusMetadataColorName, typographyMetadata)
	if segment, ok := message.Segments[0].(*widget.TextSegment); ok {
		segment.Style.Alignment = fyne.TextAlignLeading
		message.Refresh()
	}
	icon := canvas.NewImageFromResource(iconForAction(iconInfo, variant))
	icon.FillMode = canvas.ImageFillContain
	iconBox := container.NewGridWrap(fyne.NewSize(16, 16), icon)
	var actionButton fyne.CanvasObject
	if action != nil && actionLabel != "" {
		actionButton = newToolbarButton(iconForAction(iconRefresh, variant), false, action, actionLabel)
	}
	messageInset := container.New(layout.NewCustomPaddedLayout(0, 0, designSpaceSmall, designSpaceSmall), message)
	content := container.NewBorder(nil, nil, iconBox, actionButton, messageInset)
	background := canvas.NewRectangle(settingsSurfaceColor(variant))
	background.CornerRadius = designRadiusControl
	return container.NewStack(
		background,
		container.New(layout.NewCustomPaddedLayout(designSpaceSmall, designSpaceSmall, designSpaceLarge, designSpaceLarge), content),
	)
}

func cacheErrorNotice(variant fyne.ThemeVariant, retry func()) fyne.CanvasObject {
	return newsAlertCard(
		variant,
		"Sem conexão · exibindo notícias salvas",
		"Tentar novamente",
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
