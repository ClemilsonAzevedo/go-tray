package ui

import (
	"errors"
	"image/color"
	"slices"
	"strconv"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	fyneTest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

func TestNewsViewBoundsArticleEntryAnimationForLargeUpdates(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	const articleCount = 12
	articles := make([]news.Article, articleCount)
	for index := range articles {
		articles[index] = news.Article{
			Link:  "https://example.com/" + strconv.Itoa(index),
			Title: "Notícia " + strconv.Itoa(index),
		}
	}
	view := &newsView{
		app:           app,
		list:          container.NewVBox(),
		updated:       canvas.NewText("", color.Black),
		motionReduced: func() bool { return false },
	}

	view.showArticlesForVariant(articles, theme.VariantLight)

	if got := len(view.articleRows); got != articleCount {
		t.Fatalf("rendered article rows = %d, want all %d", got, articleCount)
	}
	if got := len(articleEntryOverlays(view.list.Objects)); got != 4 {
		t.Errorf("animated article rows = %d, want 4", got)
	}
	if got := articleEntryDuration(articleCount); got != 252*time.Millisecond {
		t.Errorf("entry duration for %d new articles = %s, want a 252ms cap", articleCount, got)
	}
	if got := articleEntryDuration(1); got != 180*time.Millisecond {
		t.Errorf("entry duration for one new article = %s, want 180ms", got)
	}
	view.entryAnimation = fyne.NewAnimation(time.Second, func(float32) {})
	view.showMessageForColor("Atualizado", theme.ColorNameForeground)
	if view.entryAnimation != nil {
		t.Error("rendering a state message should cancel the previous article animation")
	}
	view.stopArticleEntryAnimation()
}

func TestNewsViewSkipsEntryAnimationForExistingArticles(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	existing := news.Article{Link: "https://example.com/existing", Title: "Título anterior"}
	updated := news.Article{Link: existing.Link, Title: "Título atualizado"}
	view := &newsView{
		app:           app,
		list:          container.NewVBox(),
		updated:       canvas.NewText("", color.Black),
		rendered:      []news.Article{existing},
		motionReduced: func() bool { return false },
	}

	view.showArticlesForVariant([]news.Article{updated}, theme.VariantLight)

	if view.entryAnimation != nil || len(articleEntryOverlays(view.list.Objects)) != 0 {
		t.Fatal("updating existing article content should not animate article entry")
	}
}

func TestArticleEntryFlagsPreserveNewArticleRulesAndLimit(t *testing.T) {
	linked := news.Article{Link: "https://example.com/existing", Title: "Existente"}
	withoutLink := news.Article{Title: "Sem link", Summary: "Resumo", Terms: []string{"termo"}}
	existing := []news.Article{linked, withoutLink}
	articles := []news.Article{
		linked,
		{Link: "https://example.com/new", Title: "Nova"},
		{Link: "https://example.com/new", Title: "Nova duplicada"},
		withoutLink,
		{Title: "Outra sem link"},
		{Link: "https://example.com/after-limit", Title: "Após o limite"},
	}

	got := articleEntryFlags(articles, existing, 3)
	want := []bool{false, true, true, false, true, false}
	if !slices.Equal(got, want) {
		t.Errorf("entry flags = %v, want %v", got, want)
	}
	if got := articleEntryFlags(articles, existing, 0); got != nil {
		t.Errorf("entry flags with zero limit = %v, want nil", got)
	}
}

func TestNewsViewReducedMotionKeepsArticlesVisibleWithoutAnimation(t *testing.T) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)

	articles := benchmarkArticles(10)
	view := &newsView{
		app:           app,
		list:          container.NewVBox(),
		updated:       canvas.NewText("", color.Black),
		motionReduced: func() bool { return true },
	}
	view.showArticlesForVariant(articles, theme.VariantLight)

	if got := len(view.articleRows); got != len(articles) {
		t.Fatalf("visible article rows with reduced motion = %d, want %d", got, len(articles))
	}
	if view.entryAnimation != nil {
		t.Fatal("reduced motion should prevent the entry animation")
	}
	for _, overlay := range articleEntryOverlays(view.list.Objects) {
		if !overlay.Hidden {
			t.Error("reduced motion should hide the decorative overlay immediately")
		}
	}
}

func TestNewsViewCompleteRefreshStopsLoadingOnSuccessAndError(t *testing.T) {
	for _, test := range []struct {
		name string
		err  error
	}{
		{name: "success"},
		{name: "error", err: errors.New("backend unavailable")},
	} {
		t.Run(test.name, func(t *testing.T) {
			app := fyneTest.NewApp()
			app.Settings().SetTheme(NewTheme())
			t.Cleanup(app.Quit)

			sources := []string{"https://example.com/feed.xml"}
			app.Preferences().SetStringList(sourcesKey, sources)
			button := newToolbarButton(iconForAction(iconRefresh, theme.VariantLight), false, nil, "Atualizar notícias")
			button.setIconFrames(refreshIconFrames())
			button.motionReduced = func() bool { return true }
			button.setLoading(true)
			view := &newsView{
				app:           app,
				list:          container.NewVBox(),
				count:         canvas.NewText("0 artigos", color.Black),
				updated:       canvas.NewText("atualizando...", color.Black),
				refreshButton: button,
				refreshID:     1,
				loading:       true,
				refreshAction: func() {},
				motionReduced: func() bool { return true },
			}

			view.completeRefresh(1, sources, articleSnapshot{}, test.err)

			if view.loading || button.loading || !button.enabled {
				t.Errorf("loading state after %s = view:%t button:%t enabled:%t, want stopped and enabled", test.name, view.loading, button.loading, button.enabled)
			}
			if button.iconAnimation != nil || button.icon.Resource.Name() != button.iconResource.Name() {
				t.Errorf("refresh icon after %s should be static and restored", test.name)
			}
		})
	}
}

func articleEntryOverlays(objects []fyne.CanvasObject) []*canvas.Rectangle {
	var overlays []*canvas.Rectangle
	for _, object := range objects {
		stack, ok := object.(*fyne.Container)
		if !ok || len(stack.Objects) != 2 || articleRowStateFor(stack.Objects[0]) == nil {
			continue
		}
		if overlay, ok := stack.Objects[1].(*canvas.Rectangle); ok {
			overlays = append(overlays, overlay)
		}
	}
	return overlays
}
