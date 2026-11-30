package ui

import (
	"context"
	"errors"
	"image/color"
	"slices"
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
		app:     app,
		list:    container.NewVBox(),
		count:   canvas.NewText("1 artigo", color.Black),
		updated: canvas.NewText("atualizado agora", color.Black),
	}
	view.refresh()

	if got := loadArticleSnapshot(app.Preferences()); len(got.Articles) != 0 || got.Total != 0 {
		t.Fatalf("cached snapshot = %+v, want empty snapshot", got)
	}
	if len(view.rendered) != 0 {
		t.Errorf("rendered articles = %v, want none", view.rendered)
	}
	if view.message != "Adicione uma fonte RSS para começar." {
		t.Errorf("empty state = %q, want prompt to add a source", view.message)
	}
}

func TestNewsStateMessageUsesSemanticTypography(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	const message = "Não foi possível carregar as notícias."
	view := &newsView{list: container.NewVBox()}
	view.showMessageForColor(message, theme.ColorNameError)

	messageContainer, ok := view.list.Objects[0].(*fyne.Container)
	if !ok || len(messageContainer.Objects) == 0 {
		t.Fatalf("state message = %#v, want padded rich text", view.list.Objects[0])
	}
	body, ok := messageContainer.Objects[0].(*widget.RichText)
	if !ok || len(body.Segments) == 0 {
		t.Fatalf("state message body = %#v, want rich text", messageContainer.Objects[0])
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
	view := &newsView{
		app:           app,
		list:          container.NewVBox(),
		count:         canvas.NewText("1 artigo", color.Black),
		updated:       canvas.NewText("atualizado agora", color.Black),
		refreshButton: refreshButton,
		loading:       true,
	}
	view.refresh()

	if got := loadArticleSnapshot(app.Preferences()); len(got.Articles) != 0 || got.Total != 0 {
		t.Fatalf("cached snapshot = %+v, want empty snapshot", got)
	}
	if view.loading || refreshButton.loading {
		t.Error("refresh should stop loading when there are no sources")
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
	view := &newsView{
		app:           app,
		list:          container.NewVBox(),
		count:         canvas.NewText("1 artigo", color.Black),
		updated:       canvas.NewText("atualizando...", color.Black),
		refreshButton: refreshButton,
		loading:       true,
		refreshID:     1,
	}
	view.refresh()

	lateSnapshot := articleSnapshot{
		Articles: []news.Article{{Title: "Late article"}},
		Total:    1,
		Updated:  time.Now(),
	}
	view.completeRefresh(1, []string{"https://example.com/feed.xml"}, lateSnapshot, nil)

	if got := loadArticleSnapshot(app.Preferences()); len(got.Articles) != 0 || got.Total != 0 {
		t.Fatalf("cached snapshot = %+v, want empty snapshot", got)
	}
	if len(view.rendered) != 0 || view.message != "Adicione uma fonte RSS para começar." {
		t.Errorf("view state after stale response = articles %v, message %q", view.rendered, view.message)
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
			message, ok := view.list.Objects[0].(*fyne.Container)
			if !ok || len(message.Objects) == 0 {
				t.Fatalf("error message container = %#v, want rich text", view.list.Objects[0])
			}
			body, ok := message.Objects[0].(*widget.RichText)
			if !ok || len(body.Segments) == 0 {
				t.Fatalf("error message body = %#v, want a rich text segment", message.Objects[0])
			}
			segment, ok := body.Segments[0].(*widget.TextSegment)
			if !ok || segment.Style.ColorName != theme.ColorNameError {
				t.Errorf("error message color role = %#v, want %q", body.Segments[0], theme.ColorNameError)
			}
			if ok && (segment.Style.SizeName != typographyState.sizeName || segment.Style.TextStyle != typographyState.style) {
				t.Errorf("error message typography = size %q, style %+v; want size %q, style %+v", segment.Style.SizeName, segment.Style.TextStyle, typographyState.sizeName, typographyState.style)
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

	content, _ := Content(app, nil)
	button := findToolbarButton(content, "Sobre o Look News")
	if button == nil {
		t.Fatal("info action should use the shared toolbar button styling")
	}
	if got, want := button.MinSize(), fyne.NewSize(28, 28); got != want {
		t.Errorf("info button size = %v, want the shared toolbar target %v", got, want)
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
