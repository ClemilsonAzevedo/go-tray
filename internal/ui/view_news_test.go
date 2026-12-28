package ui

import (
	"context"
	"errors"
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	fyneTest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

func TestSameArticles(t *testing.T) {
	t.Parallel()

	article := news.Article{
		Author:    "Author",
		Date:      time.Date(2026, time.November, 25, 12, 0, 0, 0, time.UTC),
		Link:      "https://example.com/article",
		Published: "Wed, 25 Nov 2026 12:00:00 +0000",
		Source:    "Example",
		Summary:   "Summary",
		Terms:     []string{"Go", "macOS"},
		Title:     "Article title",
	}

	if !sameArticles([]news.Article{article}, []news.Article{article}) {
		t.Fatal("identical article lists should compare equal")
	}
	if !sameArticles(nil, []news.Article{}) {
		t.Fatal("empty article lists should compare equal")
	}

	changed := article
	changed.Terms = []string{"Go"}
	if sameArticles([]news.Article{article}, []news.Article{changed}) {
		t.Fatal("article lists with different terms should not compare equal")
	}
}

func TestNewsViewTrayStateCombinesUnreadAndLoadingState(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)
	sources := []string{"https://example.com/feed.xml"}
	app.Preferences().SetStringList(sourcesKey, sources)
	articles := []news.Article{
		{Link: "https://example.com/read"},
		{Link: "https://example.com/unread"},
	}
	if !setArticleRead(articles[0].Link, true) {
		t.Fatal("could not mark fixture article as read")
	}

	view := &newsView{
		app:      app,
		rendered: articles,
		backgroundRevalidations: map[string]int{
			sourceListKey(sources): 1,
		},
	}
	if got := view.trayState(); got != (TrayState{Loading: true, HasUnread: true}) {
		t.Errorf("tray state = %+v, want active loading with an unread article", got)
	}

	if !setArticleRead(articles[1].Link, true) {
		t.Fatal("could not mark final fixture article as read")
	}
	if got := view.trayState(); got != (TrayState{Loading: true}) {
		t.Errorf("tray state after all articles are read = %+v, want loading only", got)
	}

	view.loading = true
	view.backgroundRevalidations = nil
	if got := view.trayState(); got != (TrayState{Loading: true}) {
		t.Errorf("tray state during foreground fetch = %+v, want loading", got)
	}
	view.loading = false
	if got := view.trayState(); got != (TrayState{}) {
		t.Errorf("tray state after fetch = %+v, want idle", got)
	}
}

func TestNewsViewPublishesTrayStateWhenReadPreferencesChange(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)
	article := news.Article{Link: "https://example.com/unread"}
	var states []TrayState
	view := &newsView{
		app:                app,
		rendered:           []news.Article{article},
		onTrayStateChanged: func(state TrayState) { states = append(states, state) },
	}
	view.publishTrayState()
	setArticleRead(article.Link, true)
	view.publishTrayState()
	setArticleRead(article.Link, false)
	view.publishTrayState()

	want := []TrayState{{HasUnread: true}, {}, {HasUnread: true}}
	if !slices.Equal(states, want) {
		t.Errorf("tray state events = %+v, want %+v", states, want)
	}
}

func TestNewsViewPublishesTrayStateForRefreshSuccessAndFailure(t *testing.T) {
	article := news.Article{Link: "https://example.com/article", Title: "Article"}
	for _, test := range []struct {
		name string
		err  error
	}{
		{name: "success"},
		{name: "failure", err: errors.New("API unavailable")},
	} {
		t.Run(test.name, func(t *testing.T) {
			app := fyneTest.NewApp()
			t.Cleanup(app.Quit)
			sources := []string{"https://example.com/feed.xml"}
			app.Preferences().SetStringList(sourcesKey, sources)
			var states []TrayState
			view := &newsView{
				app:                app,
				list:               container.NewVBox(),
				count:              canvas.NewText("0 artigos", color.Black),
				updated:            canvas.NewText("atualizando...", color.Black),
				refreshButton:      newToolbarButton(icRefresh, false, nil),
				loading:            true,
				refreshID:          1,
				onTrayStateChanged: func(state TrayState) { states = append(states, state) },
			}
			view.publishTrayState()
			view.completeRefresh(1, sources, articleSnapshot{
				Articles: []news.Article{article},
				Total:    1,
				Updated:  time.Now(),
			}, test.err)
			if !view.articlesLoaded || !sameArticles(view.sourceArticles, []news.Article{article}) {
				t.Errorf("filter source articles after %s = %+v, loaded %t; want the returned article", test.name, view.sourceArticles, view.articlesLoaded)
			}

			if len(states) < 2 || states[0] != (TrayState{Loading: true}) {
				t.Fatalf("tray state events = %+v, want a loading event followed by completion", states)
			}
			if got := states[len(states)-1]; got != (TrayState{HasUnread: true}) {
				t.Errorf("tray state after %s = %+v, want unread article without loading", test.name, got)
			}
		})
	}
}

func TestNewsViewPublishesBackgroundRevalidationAndUnreadChanges(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)
	sources := []string{"https://example.com/feed.xml"}
	app.Preferences().SetStringList(sourcesKey, sources)
	var states []TrayState
	view := &newsView{
		app:                app,
		list:               container.NewVBox(),
		count:              canvas.NewText("0 artigos", color.Black),
		updated:            canvas.NewText("", color.Black),
		onTrayStateChanged: func(state TrayState) { states = append(states, state) },
	}
	view.applyBackgroundRevalidation(sources, true)
	view.applyBackgroundUpdate(sources, news.Response{
		Articles:  []news.Article{{Link: "https://example.com/article", Title: "Article"}},
		Total:     1,
		FetchedAt: time.Now(),
	})
	view.applyBackgroundRevalidation(sources, false)

	if len(states) < 3 {
		t.Fatalf("tray state events = %+v, want background start, update and finish", states)
	}
	if states[0] != (TrayState{Loading: true}) {
		t.Errorf("background start state = %+v, want loading", states[0])
	}
	if got := states[len(states)-1]; got != (TrayState{HasUnread: true}) {
		t.Errorf("background completion state = %+v, want unread article without loading", got)
	}

	articleLink := "https://example.com/article"
	setArticleRead(articleLink, true)
	view.publishTrayState()
	if got := states[len(states)-1]; got != (TrayState{}) {
		t.Errorf("tray state after marking background article read = %+v, want idle", got)
	}
}

func TestNewsViewRefreshClearsSnapshotWhenNoSources(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)
	app.Preferences().SetStringList(sourcesKey, []string{})

	snapshot := articleSnapshot{
		Articles: []news.Article{{Title: "Stale article"}},
		Total:    1,
		Updated:  time.Now(),
	}
	if err := saveArticleSnapshot(app.Preferences(), snapshot); err != nil {
		t.Fatalf("save article snapshot: %v", err)
	}

	view := &newsView{
		app:          app,
		list:         container.NewVBox(),
		count:        canvas.NewText("1 artigo", color.Black),
		updated:      canvas.NewText("atualizado agora", color.Black),
		openSettings: func() {},
	}
	view.refresh()
	if view.articlesLoaded || len(view.sourceArticles) != 0 {
		t.Errorf("filter source articles after empty refresh = %+v, loaded %t; want empty and unloaded", view.sourceArticles, view.articlesLoaded)
	}

	if got := loadArticleSnapshot(app.Preferences()); len(got.Articles) != 0 || got.Total != 0 {
		t.Fatalf("cached snapshot = %+v, want empty snapshot", got)
	}
	if len(view.rendered) != 0 {
		t.Errorf("rendered articles = %v, want none", view.rendered)
	}
	if view.message != "Adicione uma fonte RSS para começar." {
		t.Errorf("empty state = %q, want prompt to add a source", view.message)
	}
	control := findNewsActionControl(view.list, "Gerenciar fontes")
	if _, ok := control.(*tappable); !ok {
		t.Errorf("empty-state action = %T, want compact accessible action", control)
	}
	if control != nil && control.MinSize().Height > 18 {
		t.Errorf("empty-state action height = %v, want compact height no greater than 18", control.MinSize().Height)
	}
	if icon := findNewsStatusIcon(view.list, iconForAction(iconAddFeed, currentThemeVariant()).Name()); icon == nil {
		t.Error("empty state should use its add-feed icon")
	}
}

func TestNewsStateMessageUsesSemanticTypography(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	const message = "Não foi possível carregar as notícias."
	view := &newsView{list: container.NewVBox()}
	view.showMessageForColor(message, theme.ColorNameError)

	body := findNewsRichText(view.list)
	if body == nil || len(body.Segments) == 0 {
		t.Fatalf("state message = %#v, want rich text", view.list.Objects[0])
	}
	segment, ok := body.Segments[0].(*widget.TextSegment)
	if !ok {
		t.Fatalf("state message segment = %#v, want text", body.Segments[0])
	}
	if segment.Text != message {
		t.Errorf("state message text = %q, want %q", segment.Text, message)
	}
	if segment.Style.SizeName != typographyState.sizeName || segment.Style.TextStyle != typographyState.style {
		t.Errorf("state message typography = size %q, style %+v; want size %q, style %+v", segment.Style.SizeName, segment.Style.TextStyle, typographyState.sizeName, typographyState.style)
	}
	if segment.Style.Alignment != fyne.TextAlignCenter {
		t.Errorf("state message alignment = %v, want centered", segment.Style.Alignment)
	}
}

func TestNewsLoadingMessageIsCentered(t *testing.T) {
	view := &newsView{list: container.NewVBox()}
	view.showMessage("Carregando notícias…")

	body := findNewsRichText(view.list)
	if body == nil || len(body.Segments) == 0 {
		t.Fatal("loading state should include its message")
	}
	segment, ok := body.Segments[0].(*widget.TextSegment)
	if !ok {
		t.Fatalf("loading message segment = %#v, want text", body.Segments[0])
	}
	if segment.Style.Alignment != fyne.TextAlignCenter {
		t.Errorf("loading message alignment = %v, want centered", segment.Style.Alignment)
	}
}

func TestNewsNetworkErrorUsesCompactAlertCard(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)
	view := &newsView{app: app, list: container.NewVBox(), refreshAction: func() {}}
	view.showNetworkError()

	control := findNewsActionControl(view.list, "Tentar novamente")
	if control == nil {
		t.Fatal("network error card should offer a retry button")
	}
	button, ok := control.(*tappable)
	if !ok {
		t.Fatalf("retry control = %T, want compact accessible action", control)
	}
	if got, want := button.AccessibilityLabel(), "Tentar novamente"; got != want {
		t.Errorf("retry button accessible label = %q, want %q", got, want)
	}
	if got, want := button.AccessibilityRole(), fyne.AccessibleRoleButton; got != want {
		t.Errorf("retry button accessibility role = %q, want %q", got, want)
	}
	buttonText := findCanvasText(button, "Tentar novamente")
	if buttonText == nil {
		t.Fatal("retry button should render its compact label")
	}
	if buttonText.TextSize != typographyMetadata.size {
		t.Errorf("retry button text size = %v, want discreet size %v", buttonText.TextSize, typographyMetadata.size)
	}
	if got := button.MinSize().Height; got > 18 {
		t.Errorf("retry button minimum height = %v, want compact height no greater than 18", got)
	}
	for _, text := range []string{"Falha ao carregar notícias", "Verifique sua conexão e tente novamente."} {
		message := findNewsRichTextWithText(view.list, text)
		if message == nil {
			t.Errorf("network error card should include %q", text)
			continue
		}
		segment, ok := message.Segments[0].(*widget.TextSegment)
		if !ok {
			t.Errorf("network error text %q has no text segment", text)
			continue
		}
		if segment.Style.Alignment != fyne.TextAlignLeading {
			t.Errorf("network error text %q alignment = %v, want leading", text, segment.Style.Alignment)
		}
	}
	if surface := findRoundedAlertSurface(view.list); surface == nil || surface.CornerRadius < designRadiusSurface {
		t.Fatal("network error should be presented on a rounded highlighted surface")
	}
	if got := view.list.Objects[0].MinSize().Height; got > 100 {
		t.Errorf("network error card height = %v, want a compact card no taller than 100", got)
	}
}

func TestNewsNetworkErrorCardSurvivesThemeChange(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)
	view := &newsView{
		app:           app,
		content:       container.NewVBox(),
		list:          container.NewVBox(),
		title:         canvas.NewText("", color.Black),
		brandIcon:     widget.NewIcon(icEye),
		count:         canvas.NewText("", color.Black),
		footerDot:     canvas.NewText("", color.Black),
		updated:       canvas.NewText("", color.Black),
		statusIsError: true,
		refreshAction: func() {},
	}
	view.showNetworkError()
	view.refreshTheme(theme.VariantDark)

	control := findNewsActionControl(view.list, "Tentar novamente")
	button, ok := control.(*tappable)
	if !ok {
		t.Fatalf("retry control after theme change = %T, want compact accessible action", control)
	}
	if got, want := button.AccessibilityRole(), fyne.AccessibleRoleButton; got != want {
		t.Errorf("retry button accessibility role after theme change = %q, want %q", got, want)
	}
	if findNewsRichTextWithText(view.list, "Verifique sua conexão e tente novamente.") == nil {
		t.Error("network error explanation should remain visible after theme change")
	}
}

func TestCacheErrorNoticeUsesCompactFullWidthLayout(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	card := cacheErrorNotice(theme.VariantLight, func() {})
	for _, text := range []string{"Sem conexão", "Mostrando artigos salvos"} {
		message := findNewsRichTextWithText(card, text)
		if message == nil {
			t.Errorf("cached-news notice should include %q", text)
			continue
		}
		segment, ok := message.Segments[0].(*widget.TextSegment)
		if !ok {
			t.Errorf("cached-news text %q has no text segment", text)
			continue
		}
		if segment.Style.Alignment != fyne.TextAlignLeading {
			t.Errorf("cached-news text %q alignment = %v, want leading", text, segment.Style.Alignment)
		}
	}
	button, ok := findNewsActionControl(card, "Tentar novamente").(*tappable)
	if !ok {
		t.Fatalf("cached-news retry control = %T, want compact accessible action", findNewsActionControl(card, "Tentar novamente"))
	}
	if got, want := button.AccessibilityLabel(), "Tentar novamente"; got != want {
		t.Errorf("cached-news retry accessible label = %q, want %q", got, want)
	}
	buttonText := findCanvasText(button, "Tentar novamente")
	if buttonText == nil || buttonText.TextSize != typographyMetadata.size {
		t.Errorf("cached-news retry label = %v, want text size %v", buttonText, typographyMetadata.size)
	}
	if got := button.MinSize().Height; got > 18 {
		t.Errorf("cached-news retry minimum height = %v, want compact height no greater than 18", got)
	}
	if got := card.MinSize().Height; got > 80 {
		t.Errorf("cached-news card minimum height = %v, want compact height no greater than 80", got)
	}

	window := fyneTest.NewTempWindow(t, container.NewVBox(card))
	window.Resize(fyne.NewSize(400, 180))
	window.Show()
	surface := findRoundedAlertSurface(card)
	if surface == nil {
		t.Fatal("cached-news notice should use a rounded surface")
	}
	if got := surface.Size().Width; got < 360 {
		t.Errorf("cached-news card width = %v, want it to fill the available horizontal space", got)
	}
}

func TestNewsStatusCardActionIsInsetAndContentsAreVerticallyCentered(t *testing.T) {
	for _, test := range []struct {
		name    string
		variant fyne.ThemeVariant
	}{
		{name: "light", variant: theme.VariantLight},
		{name: "dark", variant: theme.VariantDark},
	} {
		t.Run(test.name, func(t *testing.T) {
			variant := test.variant
			app := fyneTest.NewApp()
			app.Settings().SetTheme(NewTheme())
			t.Cleanup(app.Quit)

			card := cacheErrorNotice(variant, func() {})
			window := fyneTest.NewTempWindow(t, container.NewVBox(card))
			window.Resize(fyne.NewSize(400, 180))
			window.Show()

			cardSurface := findRoundedAlertSurface(card)
			if cardSurface == nil {
				t.Fatal("status card should have a rounded surface")
			}
			actionSurface := findNewsStatusActionSurface(card)
			if actionSurface == nil {
				t.Fatal("retry action should have its own rounded highlighted surface")
			}
			cardColor := color.NRGBAModel.Convert(cardSurface.FillColor).(color.NRGBA)
			actionColor := color.NRGBAModel.Convert(actionSurface.FillColor).(color.NRGBA)
			maxChannelDifference := 0
			for _, difference := range []int{
				int(actionColor.R) - int(cardColor.R),
				int(actionColor.G) - int(cardColor.G),
				int(actionColor.B) - int(cardColor.B),
			} {
				if difference < 0 {
					difference = -difference
				}
				if difference > maxChannelDifference {
					maxChannelDifference = difference
				}
			}
			if maxChannelDifference == 0 || maxChannelDifference > 24 {
				t.Errorf("retry surface contrast = %v, want subtle contrast with card surface %v", actionColor, cardColor)
			}

			button := findNewsActionControl(card, "Tentar novamente")
			if button == nil {
				t.Fatal("status card should contain its retry button")
			}
			maxActionSurfaceHeight := 2*designSpaceLarge + typographyMetadata.size + designSpaceMedium
			if got := actionSurface.Size().Height; got > maxActionSurfaceHeight {
				t.Errorf("retry action surface height = %v, want no greater than %v", got, maxActionSurfaceHeight)
			}
			buttonSize := button.Size()
			buttonPosition, found := findNewsObjectPosition(card, button)
			if !found {
				t.Fatal("could not find retry button position")
			}
			actionSurfacePosition, found := findNewsObjectPosition(card, actionSurface)
			if !found {
				t.Fatal("could not find retry surface position")
			}
			if buttonPosition.X <= actionSurfacePosition.X || buttonPosition.Y < actionSurfacePosition.Y ||
				buttonPosition.X+buttonSize.Width >= actionSurfacePosition.X+actionSurface.Size().Width ||
				buttonPosition.Y+buttonSize.Height > actionSurfacePosition.Y+actionSurface.Size().Height {
				t.Errorf("retry button bounds %v %v should have padding inside action surface %v %v", buttonPosition, buttonSize, actionSurfacePosition, actionSurface.Size())
			}
			retryButton, ok := button.(*tappable)
			if !ok {
				t.Fatalf("retry action = %T, want accessible tappable", button)
			}
			retryButton.motionReduced = func() bool { return true }
			retryButton.MouseIn(nil)
			hoverColor := color.NRGBAModel.Convert(retryButton.background.FillColor).(color.NRGBA)
			if hoverColor.R <= actionColor.R || hoverColor.G <= actionColor.G || hoverColor.B <= actionColor.B {
				t.Errorf("retry hover color = %v, want a brighter color than its surface %v", hoverColor, actionColor)
			}
			retryButton.MouseOut()
			leftInset := buttonPosition.X - actionSurfacePosition.X
			topInset := buttonPosition.Y - actionSurfacePosition.Y
			rightInset := actionSurfacePosition.X + actionSurface.Size().Width - (buttonPosition.X + buttonSize.Width)
			bottomInset := actionSurfacePosition.Y + actionSurface.Size().Height - (buttonPosition.Y + buttonSize.Height)
			for side, inset := range map[string]float32{
				"left": leftInset, "top": topInset, "right": rightInset, "bottom": bottomInset,
			} {
				if inset != designSpaceLarge {
					t.Errorf("retry button %s inset = %v, want balanced padding of %v on all sides", side, inset, designSpaceLarge)
				}
			}

			title := findNewsRichTextWithText(card, "Sem conexão")
			description := findNewsRichTextWithText(card, "Mostrando artigos salvos")
			if title == nil || description == nil {
				t.Fatal("status card should contain both title and description")
			}
			titlePosition, found := findNewsObjectPosition(card, title)
			if !found {
				t.Fatal("could not find title position")
			}
			descriptionPosition, found := findNewsObjectPosition(card, description)
			if !found {
				t.Fatal("could not find description position")
			}
			textGap := descriptionPosition.Y - (titlePosition.Y + title.Size().Height)
			if textGap > -designSpaceSection {
				t.Errorf("title-to-description gap = %v, want at most %v to match the selected-source rows", textGap, -designSpaceSection)
			}

			icon := findNewsStatusIcon(card, iconForAction(iconOffline, variant).Name())
			if icon == nil {
				t.Fatal("status card should contain its offline icon")
			}
			iconPosition, found := findNewsObjectPosition(card, icon)
			if !found {
				t.Fatal("could not find offline icon position")
			}
			cardSurfacePosition, found := findNewsObjectPosition(card, cardSurface)
			if !found {
				t.Fatal("could not find card surface position")
			}
			cardCenter := cardSurfacePosition.Y + cardSurface.Size().Height/2
			textCenter := (titlePosition.Y + descriptionPosition.Y + description.Size().Height) / 2
			for name, center := range map[string]float32{
				"icon":   iconPosition.Y + icon.Size().Height/2,
				"text":   textCenter,
				"button": buttonPosition.Y + buttonSize.Height/2,
			} {
				if difference := center - cardCenter; difference < -1 || difference > 1 {
					t.Errorf("%s center y = %v, want card center y %v", name, center, cardCenter)
				}
			}
		})
	}
}

func TestNewsStateCardActionsShareCompactTextButton(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	noArticles := &newsView{app: app, list: container.NewVBox()}
	noArticles.showActionMessage(
		"Nenhum artigo por aqui ainda.",
		theme.ColorNameDisabled,
		"Atualizar notícias",
		func() {},
	)

	cards := map[string]struct {
		object fyne.CanvasObject
		label  string
	}{
		"erro de rede": {
			object: func() fyne.CanvasObject {
				view := &newsView{app: app, list: container.NewVBox(), refreshAction: func() {}}
				view.showNetworkError()
				return view.list
			}(),
			label: "Tentar novamente",
		},
		"fontes vazias": {
			object: func() fyne.CanvasObject {
				view := &newsView{app: app, list: container.NewVBox(), openSettings: func() {}}
				view.showEmptySourcesMessage()
				return view.list
			}(),
			label: "Gerenciar fontes",
		},
		"aviso com cache": {object: cacheErrorNotice(theme.VariantLight, func() {}), label: "Tentar novamente"},
		"sem artigos":     {object: noArticles.list, label: "Atualizar notícias"},
	}

	var buttonHeight float32
	for name, card := range cards {
		t.Run(name, func(t *testing.T) {
			control := findNewsActionControl(card.object, card.label)
			button, ok := control.(*tappable)
			if !ok {
				t.Fatalf("action control = %T, want shared compact text button", control)
			}
			label := findCanvasText(button, card.label)
			if label == nil || label.TextSize != typographyMetadata.size {
				t.Errorf("action label = %v, want shared metadata size %v", label, typographyMetadata.size)
			}
			if buttonHeight == 0 {
				buttonHeight = button.MinSize().Height
				return
			}
			if got := button.MinSize().Height; got != buttonHeight {
				t.Errorf("action button height = %v, want shared height %v", got, buttonHeight)
			}
		})
	}
}

func TestNewsStateCardsShareHighlightedSurface(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	emptyState := &newsView{list: container.NewVBox(), openSettings: func() {}}
	emptyState.showEmptySourcesMessage()

	cards := map[string]fyne.CanvasObject{
		"erro de rede": func() fyne.CanvasObject {
			view := &newsView{app: app, list: container.NewVBox(), refreshAction: func() {}}
			view.showNetworkError()
			return view.list
		}(),
		"estado vazio":    emptyState.list,
		"aviso com cache": cacheErrorNotice(theme.VariantLight, func() {}),
	}
	wantColor := color.NRGBAModel.Convert(settingsSurfaceColor(theme.VariantLight)).(color.NRGBA)
	for name, card := range cards {
		t.Run(name, func(t *testing.T) {
			surface := findRoundedAlertSurface(card)
			if surface == nil {
				t.Fatal("state should use a highlighted rounded surface")
			}
			if surface.CornerRadius != designRadiusSurface {
				t.Errorf("card corner radius = %v, want shared radius %v", surface.CornerRadius, designRadiusSurface)
			}
			if got := color.NRGBAModel.Convert(surface.FillColor).(color.NRGBA); got != wantColor {
				t.Errorf("card background = %v, want shared surface color %v", got, wantColor)
			}
		})
	}
}

func findRoundedAlertSurface(object fyne.CanvasObject) *canvas.Rectangle {
	if rectangle, ok := object.(*canvas.Rectangle); ok && rectangle.CornerRadius >= designRadiusControl {
		return rectangle
	}
	if current, ok := object.(*fyne.Container); ok {
		for _, child := range current.Objects {
			if rectangle := findRoundedAlertSurface(child); rectangle != nil {
				return rectangle
			}
		}
	}
	if current, ok := object.(*tappable); ok {
		return findRoundedAlertSurface(current.content)
	}
	return nil
}

func findNewsStatusActionSurface(object fyne.CanvasObject) *canvas.Rectangle {
	if rectangle, ok := object.(*canvas.Rectangle); ok && rectangle.CornerRadius == designRadiusChip {
		return rectangle
	}
	if current, ok := object.(*fyne.Container); ok {
		for _, child := range current.Objects {
			if surface := findNewsStatusActionSurface(child); surface != nil {
				return surface
			}
		}
	}
	if current, ok := object.(*tappable); ok {
		return findNewsStatusActionSurface(current.content)
	}
	return nil
}

func findNewsStatusIcon(object fyne.CanvasObject, name string) *canvas.Image {
	if image, ok := object.(*canvas.Image); ok && image.Resource.Name() == name {
		return image
	}
	if current, ok := object.(*fyne.Container); ok {
		for _, child := range current.Objects {
			if image := findNewsStatusIcon(child, name); image != nil {
				return image
			}
		}
	}
	if current, ok := object.(*tappable); ok {
		return findNewsStatusIcon(current.content, name)
	}
	return nil
}

func findNewsObjectPosition(root fyne.CanvasObject, target fyne.CanvasObject) (fyne.Position, bool) {
	return findNewsObjectPositionAt(root, target, fyne.Position{})
}

func findNewsObjectPositionAt(object fyne.CanvasObject, target fyne.CanvasObject, parentPosition fyne.Position) (fyne.Position, bool) {
	position := fyne.NewPos(parentPosition.X+object.Position().X, parentPosition.Y+object.Position().Y)
	if object == target {
		return position, true
	}
	if current, ok := object.(*fyne.Container); ok {
		for _, child := range current.Objects {
			if foundPosition, found := findNewsObjectPositionAt(child, target, position); found {
				return foundPosition, true
			}
		}
	}
	if current, ok := object.(*tappable); ok {
		return findNewsObjectPositionAt(current.content, target, position)
	}
	return fyne.Position{}, false
}

func TestNewsStatesOfferClearActionsAndHideTechnicalErrors(t *testing.T) {
	article := news.Article{Link: "https://example.com/cached", Title: "Cached article"}
	tests := []struct {
		name         string
		sources      []string
		snapshot     articleSnapshot
		err          error
		message      string
		action       string
		usesSettings bool
		showArticle  bool
		colorName    fyne.ThemeColorName
		icon         iconAction
		richMessage  string
	}{
		{
			name:         "no sources",
			message:      "Adicione uma fonte RSS para começar.",
			action:       "Gerenciar fontes",
			usesSettings: true,
			colorName:    theme.ColorNameForeground,
			icon:         iconAddFeed,
			richMessage:  "Adicione uma fonte RSS para começar.",
		},
		{
			name:        "no articles",
			sources:     []string{"https://example.com/feed.xml"},
			message:     "Nenhum artigo por aqui ainda.",
			action:      "Atualizar notícias",
			colorName:   theme.ColorNameForeground,
			icon:        iconRefresh,
			richMessage: "Nenhum artigo por aqui ainda.",
		},
		{
			name:        "error without snapshot",
			sources:     []string{"https://example.com/feed.xml"},
			err:         errors.New("private backend diagnostic"),
			message:     "Falha ao carregar notícias",
			action:      "Tentar novamente",
			colorName:   theme.ColorNameForeground,
			icon:        iconRefresh,
			richMessage: "Falha ao carregar notícias",
		},
		{
			name:        "error with snapshot",
			sources:     []string{"https://example.com/feed.xml"},
			snapshot:    articleSnapshot{Articles: []news.Article{article}, Total: 1},
			err:         errors.New("private backend diagnostic"),
			action:      "Tentar novamente",
			showArticle: true,
			colorName:   theme.ColorNameForeground,
			icon:        iconRefresh,
			richMessage: "Sem conexão",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			app := fyneTest.NewApp()
			app.Settings().SetTheme(NewTheme())
			t.Cleanup(app.Quit)
			app.Preferences().SetStringList(sourcesKey, test.sources)

			var refreshed, settingsOpened bool
			view := &newsView{
				app:     app,
				list:    container.NewVBox(),
				count:   canvas.NewText("0 artigos", color.Black),
				updated: canvas.NewText("", color.Black),
				refreshAction: func() {
					refreshed = true
				},
				openSettings: func() {
					settingsOpened = true
				},
			}
			view.render(test.snapshot, test.err)
			if wantLoaded := len(test.snapshot.Articles) > 0; view.articlesLoaded != wantLoaded {
				t.Errorf("filter articles loaded = %t, want %t", view.articlesLoaded, wantLoaded)
			}
			if !sameArticles(view.sourceArticles, test.snapshot.Articles) {
				t.Errorf("filter source articles = %+v, want %+v", view.sourceArticles, test.snapshot.Articles)
			}

			actionControl := findNewsActionControl(view.list, test.action)
			if actionControl == nil {
				t.Fatalf("state should offer the %q action", test.action)
			}
			button, ok := actionControl.(*tappable)
			if !ok {
				t.Fatalf("state action control = %T, want shared accessible text button", actionControl)
			}
			actionLabel := button.AccessibilityLabel()
			actionRole := button.AccessibilityRole()
			invoke := func() { button.Tapped(nil) }
			if actionLabel != test.action {
				t.Errorf("accessible action label = %q, want %q", actionLabel, test.action)
			}
			if actionRole != fyne.AccessibleRoleButton {
				t.Errorf("accessible action role = %q, want %q", actionRole, fyne.AccessibleRoleButton)
			}
			if invoke == nil {
				t.Fatalf("state action %q has no callback", test.action)
			}
			invoke()
			if test.usesSettings && !settingsOpened || !test.usesSettings && !refreshed {
				t.Errorf("state action %q did not invoke its callback", test.action)
			}
			if test.message != "" && view.message != test.message {
				t.Errorf("state message = %q, want %q", view.message, test.message)
			}
			if strings.Contains(view.message, "private backend diagnostic") {
				t.Errorf("user-facing state exposes a technical error: %q", view.message)
			}
			if test.name == "no sources" {
				if statusIcon := findNewsStatusIcon(view.list, iconForAction(iconAddFeed, theme.VariantLight).Name()); statusIcon == nil {
					t.Error("empty state should use its add-feed status icon")
				}
			}
			body := findNewsRichText(view.list)
			if body == nil || len(body.Segments) == 0 {
				t.Fatal("state should include its concise rich-text message")
			}
			segment, ok := body.Segments[0].(*widget.TextSegment)
			if !ok {
				t.Fatalf("state message segment = %#v, want text", body.Segments[0])
			}
			if segment.Text != test.richMessage || segment.Style.ColorName != test.colorName {
				t.Errorf("state message = %q with role %q, want %q with role %q", segment.Text, segment.Style.ColorName, test.richMessage, test.colorName)
			}
			if !test.showArticle && test.name != "error without snapshot" {
				segment, ok := body.Segments[0].(*widget.TextSegment)
				if !ok {
					t.Fatal("static state should use a text segment")
				}
				if segment.Style.Alignment != fyne.TextAlignLeading {
					t.Errorf("static state %q message alignment = %v, want leading", test.name, segment.Style.Alignment)
				}
			}
			if test.showArticle && findCanvasText(view.list, article.Title) == nil {
				t.Error("cached article should remain visible alongside the retry action")
			}
			if test.showArticle && findRoundedAlertSurface(view.list) == nil {
				t.Error("cached article failure should be presented in a highlighted alert card")
			}
		})
	}
}

func findNewsActionControl(object fyne.CanvasObject, label string) fyne.CanvasObject {
	if button, ok := object.(*accessibleActionButton); ok && button.AccessibilityLabel() == label {
		return button
	}
	if button, ok := object.(*tappable); ok && button.AccessibilityLabel() == label {
		return button
	}
	if button, ok := object.(*toolbarButton); ok && button.AccessibilityLabel() == label {
		return button
	}
	if current, ok := object.(*fyne.Container); ok {
		for _, child := range current.Objects {
			if control := findNewsActionControl(child, label); control != nil {
				return control
			}
		}
	}
	if current, ok := object.(*tappable); ok {
		return findNewsActionControl(current.content, label)
	}
	return nil
}

func findNewsRichText(object fyne.CanvasObject) *widget.RichText {
	if text, ok := object.(*widget.RichText); ok {
		return text
	}
	if current, ok := object.(*fyne.Container); ok {
		for _, child := range current.Objects {
			if text := findNewsRichText(child); text != nil {
				return text
			}
		}
	}
	return nil
}

func findNewsRichTextWithText(object fyne.CanvasObject, target string) *widget.RichText {
	if text, ok := object.(*widget.RichText); ok {
		for _, segment := range text.Segments {
			if textSegment, ok := segment.(*widget.TextSegment); ok && textSegment.Text == target {
				return text
			}
		}
	}
	if current, ok := object.(*fyne.Container); ok {
		for _, child := range current.Objects {
			if text := findNewsRichTextWithText(child, target); text != nil {
				return text
			}
		}
	}
	return nil
}

func TestNewsViewRefreshClearsSnapshotWhileLoadingWhenNoSources(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)
	app.Preferences().SetStringList(sourcesKey, []string{})

	snapshot := articleSnapshot{Articles: []news.Article{{Title: "Stale article"}}, Total: 1}
	if err := saveArticleSnapshot(app.Preferences(), snapshot); err != nil {
		t.Fatalf("save article snapshot: %v", err)
	}

	refreshButton := newToolbarButton(icRefresh, false, nil)
	refreshButton.setLoading(true)
	var states []TrayState
	view := &newsView{
		app:           app,
		list:          container.NewVBox(),
		count:         canvas.NewText("1 artigo", color.Black),
		updated:       canvas.NewText("atualizado agora", color.Black),
		refreshButton: refreshButton,
		loading:       true,
		onTrayStateChanged: func(state TrayState) {
			states = append(states, state)
		},
	}
	view.refresh()

	if got := loadArticleSnapshot(app.Preferences()); len(got.Articles) != 0 || got.Total != 0 {
		t.Fatalf("cached snapshot = %+v, want empty snapshot", got)
	}
	if view.loading || refreshButton.loading {
		t.Error("refresh should stop loading when there are no sources")
	}
	if len(states) == 0 || states[len(states)-1] != (TrayState{}) {
		t.Errorf("tray state after removing the final source = %+v, want idle", states)
	}
}

func TestNewsViewRefreshesSourcesWithLegacyDisabledPreference(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)
	sources := []string{"https://example.com/feed.xml"}
	app.Preferences().SetStringList(sourcesKey, sources)
	app.Preferences().SetStringList("disabled-sources", sources)

	calls := make(chan []string, 1)

	view := &newsView{
		app:           app,
		client:        sourceCaptureService{calls: calls},
		list:          container.NewVBox(),
		count:         canvas.NewText("0 artigos", color.Black),
		updated:       canvas.NewText("", color.Black),
		refreshButton: newToolbarButton(icRefresh, false, nil),
	}
	view.refresh()

	select {
	case got := <-calls:
		if !slices.Equal(got, sources) {
			t.Errorf("fetched sources = %v, want %v", got, sources)
		}
	case <-time.After(time.Second):
		t.Fatal("refresh did not fetch configured sources")
	}
}

type sourceCaptureService struct {
	calls chan []string
}

func (s sourceCaptureService) FetchArticles(_ context.Context, sources []string) (news.Response, error) {
	s.calls <- sources
	return news.Response{}, nil
}

func (sourceCaptureService) ValidateFeed(context.Context, string) error { return nil }

func TestNewsViewIgnoresFetchAfterSourcesRemoved(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)
	app.Preferences().SetStringList(sourcesKey, []string{})

	if err := saveArticleSnapshot(app.Preferences(), articleSnapshot{Articles: []news.Article{{Title: "Stale article"}}, Total: 1}); err != nil {
		t.Fatalf("save article snapshot: %v", err)
	}
	refreshButton := newToolbarButton(icRefresh, false, nil)
	refreshButton.setLoading(true)
	var states []TrayState
	view := &newsView{
		app:           app,
		list:          container.NewVBox(),
		count:         canvas.NewText("1 artigo", color.Black),
		updated:       canvas.NewText("atualizando...", color.Black),
		refreshButton: refreshButton,
		loading:       true,
		refreshID:     1,
		onTrayStateChanged: func(state TrayState) {
			states = append(states, state)
		},
	}
	view.refresh()

	lateSnapshot := articleSnapshot{
		Articles: []news.Article{{Title: "Late article"}},
		Total:    1,
		Updated:  time.Now(),
	}
	view.completeRefresh(1, []string{"https://example.com/feed.xml"}, lateSnapshot, nil)
	if view.articlesLoaded || len(view.sourceArticles) != 0 {
		t.Errorf("filter source articles after late response = %+v, loaded %t; want empty and unloaded", view.sourceArticles, view.articlesLoaded)
	}

	if got := loadArticleSnapshot(app.Preferences()); len(got.Articles) != 0 || got.Total != 0 {
		t.Fatalf("cached snapshot = %+v, want empty snapshot", got)
	}
	if len(view.rendered) != 0 || view.message != "Adicione uma fonte RSS para começar." {
		t.Errorf("view state after stale response = articles %v, message %q", view.rendered, view.message)
	}
	if len(states) != 1 || states[0] != (TrayState{}) {
		t.Errorf("tray state after final source removal and late response = %+v, want only idle", states)
	}
}

func TestNewsViewAppliesBackgroundUpdateWithAnimatedArticleRows(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)
	sources := []string{"https://one.example/feed.xml"}
	app.Preferences().SetStringList(sourcesKey, sources)

	view := &newsView{
		app:     app,
		list:    container.NewVBox(),
		count:   canvas.NewText("0 artigos", color.Black),
		updated: canvas.NewText("", color.Black),
	}
	article := news.Article{Link: "https://example.com/new", Title: "New article"}
	view.applyBackgroundUpdate(sources, news.Response{
		Articles:  []news.Article{article},
		Total:     1,
		FetchedAt: time.Now(),
	})

	if !sameArticles(view.rendered, []news.Article{article}) {
		t.Fatalf("rendered articles = %v, want the background update", view.rendered)
	}
	if got := loadArticleSnapshot(app.Preferences()); !sameArticles(got.Articles, []news.Article{article}) || got.Total != 1 {
		t.Fatalf("cached snapshot = %+v, want the background update", got)
	}
	row, ok := view.list.Objects[0].(*fyne.Container)
	if !ok || len(row.Objects) != 2 {
		t.Fatalf("new article row = %#v, want a row with an animated overlay", view.list.Objects[0])
	}
	_, ok = row.Objects[1].(*canvas.Rectangle)
	if !ok {
		t.Fatalf("new article overlay = %#v, want a rectangle", row.Objects[1])
	}
	if got := articleEntryOverlayColor(color.NRGBA{A: 0xff}, 0).A; got != 0xff {
		t.Errorf("initial article overlay alpha = %d, want fully opaque", got)
	}
	if got := articleEntryOverlayColor(color.NRGBA{A: 0xff}, 1).A; got != 0 {
		t.Errorf("finished article overlay alpha = %d, want transparent", got)
	}
}

func TestNewsViewIgnoresBackgroundUpdateForChangedSources(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)
	app.Preferences().SetStringList(sourcesKey, []string{"https://current.example/feed.xml"})

	article := news.Article{Link: "https://example.com/current", Title: "Current article"}
	if err := saveArticleSnapshot(
		app.Preferences(),
		articleSnapshot{Articles: []news.Article{article}, Total: 1},
	); err != nil {
		t.Fatalf("save article snapshot: %v", err)
	}
	view := &newsView{
		app:      app,
		list:     container.NewVBox(),
		count:    canvas.NewText("1 artigo", color.Black),
		updated:  canvas.NewText("", color.Black),
		rendered: []news.Article{article},
	}
	view.applyBackgroundUpdate([]string{"https://removed.example/feed.xml"}, news.Response{
		Articles:  []news.Article{{Link: "https://example.com/stale", Title: "Stale article"}},
		Total:     1,
		FetchedAt: time.Now(),
	})

	if !sameArticles(view.rendered, []news.Article{article}) {
		t.Errorf("rendered articles = %v, want unchanged after source list changed", view.rendered)
	}
	if got := loadArticleSnapshot(app.Preferences()); !sameArticles(got.Articles, []news.Article{article}) {
		t.Errorf("cached snapshot = %+v, want unchanged after source list changed", got)
	}
}

func TestShowMessageInvalidatesRenderedArticles(t *testing.T) {
	t.Parallel()
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)

	article := news.Article{Title: "Previously rendered"}
	view := &newsView{
		list:     container.NewVBox(),
		rendered: []news.Article{article},
	}
	view.showMessage("No articles")

	if sameArticles(view.rendered, []news.Article{article}) {
		t.Fatal("a message should invalidate the previously rendered articles")
	}
}

func TestNewsViewErrorsUseSemanticErrorColor(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	for _, articles := range [][]news.Article{nil, {{Title: "Cached article"}}} {
		view := &newsView{
			list:    container.NewVBox(),
			count:   canvas.NewText("0 artigos", color.Black),
			updated: canvas.NewText("", color.Black),
		}
		view.render(articleSnapshot{Articles: articles}, errors.New("offline"))

		if got, want := color.NRGBAModel.Convert(view.updated.Color).(color.NRGBA), color.NRGBAModel.Convert(NewTheme().Color(theme.ColorNameError, theme.VariantLight)).(color.NRGBA); got != want {
			t.Errorf("error status color with %d cached articles = %v, want semantic error %v", len(articles), got, want)
		}
		if len(articles) == 0 {
			body := findNewsRichText(view.list)
			if body == nil || len(body.Segments) == 0 {
				t.Fatalf("error message = %#v, want a rich text segment", view.list.Objects[0])
			}
			segment, ok := body.Segments[0].(*widget.TextSegment)
			if !ok || segment.Style.ColorName != theme.ColorNameForeground {
				t.Errorf("error message color role = %#v, want prominent foreground color %q", body.Segments[0], theme.ColorNameForeground)
			}
			if ok && (segment.Style.SizeName != typographyArticleTitle.sizeName || segment.Style.TextStyle != typographyArticleTitle.style) {
				t.Errorf("error message typography = size %q, style %+v; want size %q, style %+v", segment.Style.SizeName, segment.Style.TextStyle, typographyArticleTitle.sizeName, typographyArticleTitle.style)
			}
		}
	}
}

func TestNewsViewRefreshThemeRebuildsExistingArticles(t *testing.T) {
	app := fyneTest.NewApp()
	t.Cleanup(app.Quit)
	app.Settings().SetTheme(NewTheme())

	article := news.Article{Source: "Example", Title: "Story", Summary: "Description"}
	view := &newsView{
		app:            app,
		content:        container.NewVBox(),
		list:           container.NewVBox(),
		title:          canvas.NewText("look news", color.Black),
		brandIcon:      widget.NewIcon(icEye),
		count:          canvas.NewText("1 artigo", color.Black),
		footerDot:      canvas.NewText("·", color.Black),
		updated:        canvas.NewText("atualizado agora", color.Black),
		infoButton:     newToolbarButton(iconForAction(iconInfo, theme.VariantLight), false, nil, "Sobre o Look News"),
		refreshButton:  newToolbarButton(iconForAction(iconRefresh, theme.VariantLight), false, nil),
		settingsButton: newToolbarButton(iconForAction(iconSettings, theme.VariantLight), false, nil),
		separators:     []*canvas.Rectangle{canvas.NewRectangle(color.Black)},
	}
	view.showArticlesForVariant([]news.Article{article}, theme.VariantLight)
	oldRow := view.list.Objects[0]

	view.refreshTheme(theme.VariantDark)

	if view.list.Objects[0] == oldRow {
		t.Fatal("theme refresh should rebuild existing article rows")
	}
	if got, want := view.brandIcon.Resource.Name(), icEye.Name(); got != want {
		t.Errorf("brand icon = %q, want %q", got, want)
	}
	assertActionIconResource(t, view.infoButton.icon.Resource, iconInfo, theme.VariantDark)
	assertActionIconResource(t, view.refreshButton.icon.Resource, iconRefresh, theme.VariantDark)
	assertActionIconResource(t, view.settingsButton.icon.Resource, iconSettings, theme.VariantDark)

	source := findCanvasText(view.list.Objects[0], "EXAMPLE")
	if source == nil {
		t.Fatal("rebuilt article source text was not found")
	}
	wantColor := color.NRGBAModel.Convert(NewTheme().Color(articleMetadataSecondaryColorName, theme.VariantDark)).(color.NRGBA)
	if got := color.NRGBAModel.Convert(source.Color).(color.NRGBA); got != wantColor {
		t.Errorf("article source metadata color = %v, want %v", got, wantColor)
	}
	if !sameArticles(view.rendered, []news.Article{article}) {
		t.Errorf("theme refresh changed rendered article data: %v", view.rendered)
	}
}

func TestNewsInfoActionUsesSharedToolbarButton(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)
	app.Preferences().SetStringList(sourcesKey, []string{})

	content, commands := Content(app, nil, nil)
	if commands.CopyHoveredArticle == nil {
		t.Fatal("news content should expose the copy-hovered-article command")
	}
	button := findToolbarButton(content, "Sobre o Look News")
	if button == nil {
		t.Fatal("info action should use the shared toolbar button styling")
	}
	if got, want := button.MinSize(), fyne.NewSize(28, 28); got != want {
		t.Errorf("info button size = %v, want the shared toolbar target %v", got, want)
	}
}

func TestNewsCopyFeedbackShowsSuccessAndRestoresStatus(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	initialColor := color.NRGBA{R: 10, G: 20, B: 30, A: 255}
	view := &newsView{updated: canvas.NewText("atualizado agora", initialColor)}
	view.showCopyFeedback()
	if got, want := view.updated.Text, "Link copiado"; got != want {
		t.Fatalf("copy status = %q, want %q", got, want)
	}
	if got, want := color.NRGBAModel.Convert(view.updated.Color).(color.NRGBA), color.NRGBAModel.Convert(app.Settings().Theme().Color(theme.ColorNameSuccess, theme.VariantLight)).(color.NRGBA); got != want {
		t.Errorf("copy status color = %v, want semantic success color %v", got, want)
	}

	view.finishCopyFeedback(view.copyFeedbackID)
	if view.updated.Text != "atualizado agora" || view.updated.Color != initialColor {
		t.Errorf("status after feedback = %q with color %v, want original status and color", view.updated.Text, view.updated.Color)
	}
}

func TestNewsCopyHoveredArticleShowsFeedbackAndClearsOnMouseOut(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	const link = "https://example.com/hovered"
	view := &newsView{
		app:     app,
		list:    container.NewVBox(),
		updated: canvas.NewText("atualizado agora", color.Black),
	}
	view.showArticlesForVariant([]news.Article{{Link: link, Title: "Hovered story"}}, theme.VariantLight)
	app.Clipboard().SetContent("unchanged")

	view.copyHoveredArticle()
	if got, want := app.Clipboard().Content(), "unchanged"; got != want {
		t.Fatalf("copy without a hovered article = %q, want %q", got, want)
	}

	row := view.articleRows[0]
	row.MouseIn(nil)
	view.copyHoveredArticle()
	if got := app.Clipboard().Content(); got != link {
		t.Errorf("copied hovered article link = %q, want %q", got, link)
	}
	if got, want := view.updated.Text, "Link copiado"; got != want {
		t.Errorf("copy status = %q, want %q", got, want)
	}

	row.MouseOut()
	app.Clipboard().SetContent("unchanged after mouse out")
	view.copyHoveredArticle()
	if got, want := app.Clipboard().Content(), "unchanged after mouse out"; got != want {
		t.Errorf("copy after leaving article = %q, want %q", got, want)
	}
	view.cancelCopyFeedback()
}

func TestNewsCopyFocusedArticleShowsFeedback(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	const link = "https://example.com/focused"
	view := &newsView{
		app:     app,
		list:    container.NewVBox(),
		updated: canvas.NewText("atualizado agora", color.Black),
	}
	view.showArticlesForVariant([]news.Article{{Link: link, Title: "Focused story"}}, theme.VariantLight)
	app.Clipboard().SetContent("unchanged")

	row := view.articleRows[0]
	row.FocusGained()
	view.copyHoveredArticle()
	if got := app.Clipboard().Content(); got != link {
		t.Errorf("copied focused article link = %q, want %q", got, link)
	}
	if got, want := view.updated.Text, "Link copiado"; got != want {
		t.Errorf("copy status for focused article = %q, want %q", got, want)
	}
	view.cancelCopyFeedback()
}

func TestArticleRowsNavigateWithArrowKeys(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	view := &newsView{list: container.NewVBox(), updated: canvas.NewText("", color.Black)}
	view.showArticlesForVariant([]news.Article{
		{Link: "https://example.com/one", Title: "First"},
		{Link: "https://example.com/two", Title: "Second"},
	}, theme.VariantLight)
	window := fyneTest.NewTempWindow(t, view.list)
	window.Show()
	if len(view.articleRows) != 2 {
		t.Fatalf("focusable article rows = %d, want 2", len(view.articleRows))
	}
	view.articleRows[0].contextMenu.Items[1].Action()
	if view.updated.Text != "Link copiado" {
		t.Fatalf("copying from the article menu status = %q, want copy feedback", view.updated.Text)
	}
	view.cancelCopyFeedback()

	first, second := view.articleRows[0], view.articleRows[1]
	window.Canvas().Focus(first)
	first.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	if !first.Focused() {
		t.Fatal("Up at the first article should keep focus in the list")
	}
	first.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if !second.Focused() {
		t.Fatal("Down should move keyboard focus to the next article")
	}
	second.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if !second.Focused() {
		t.Fatal("Down at the last article should keep focus in the list")
	}
	second.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	if !first.Focused() {
		t.Fatal("Up should move keyboard focus to the previous article")
	}
	first.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	if !first.Focused() {
		t.Fatal("Up at the first article should keep focus in the list")
	}
}

func findToolbarButton(object fyne.CanvasObject, label string) *toolbarButton {
	if button, ok := object.(*toolbarButton); ok && button.AccessibilityLabel() == label {
		return button
	}
	if current, ok := object.(*fyne.Container); ok {
		for _, child := range current.Objects {
			if button := findToolbarButton(child, label); button != nil {
				return button
			}
		}
	}
	return nil
}

func findCanvasText(object fyne.CanvasObject, text string) *canvas.Text {
	if current, ok := object.(*canvas.Text); ok && current.Text == text {
		return current
	}
	if current, ok := object.(*fyne.Container); ok {
		for _, child := range current.Objects {
			if found := findCanvasText(child, text); found != nil {
				return found
			}
		}
	}
	if current, ok := object.(*tappable); ok {
		return findCanvasText(current.content, text)
	}
	return nil
}
