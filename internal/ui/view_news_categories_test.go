package ui

import (
	"testing"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

func TestNewsCategorySelectionUpdatesRenderedArticles(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	t.Cleanup(app.Quit)
	if err := saveCategories(app.Preferences(), []newsCategory{{Name: "Cloud", Sources: []string{"https://aws.example/feed.xml"}}}); err != nil {
		t.Fatalf("save categories: %v", err)
	}

	view := &newsView{
		app:           app,
		list:          container.NewVBox(),
		categoryChips: container.NewHBox(),
		motionReduced: func() bool { return true },
	}
	articles := []news.Article{
		{Title: "AWS", SourceURL: "https://aws.example/feed.xml"},
		{Title: "Cloudflare", SourceURL: "https://cloudflare.example/rss"},
	}
	view.showArticles(articles)
	view.selectCategory("Cloud")

	if len(view.rendered) != 1 || view.rendered[0].Title != "AWS" {
		t.Fatalf("articles rendered for Cloud = %#v, want only AWS", view.rendered)
	}
	view.selectCategory("")
	if len(view.rendered) != len(articles) {
		t.Errorf("articles rendered for All = %#v, want %d articles", view.rendered, len(articles))
	}
}
