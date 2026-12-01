package ui

import (
	"image/color"
	"strconv"
	"testing"

	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	fyneTest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

func BenchmarkNewsViewRenderArticles(b *testing.B) {
	for _, articleCount := range []int{0, 10, 50, 200} {
		b.Run("initial/"+strconv.Itoa(articleCount), func(b *testing.B) {
			benchmarkNewsViewRender(b, articleCount, false)
		})
		b.Run("prepend/"+strconv.Itoa(articleCount), func(b *testing.B) {
			benchmarkNewsViewRender(b, articleCount, true)
		})
	}
}

func benchmarkNewsViewRender(b *testing.B, articleCount int, prepend bool) {
	app := fyneTest.NewApp()
	app.Settings().SetTheme(NewTheme())
	b.Cleanup(app.Quit)

	articles := benchmarkArticles(articleCount)
	updatedArticles := articles
	if prepend {
		updatedArticles = append([]news.Article{{Link: "https://example.com/new", Title: "New article"}}, articles...)
	}
	view := &newsView{
		app:     app,
		list:    container.NewVBox(),
		updated: canvas.NewText("", color.Black),
	}
	render := func() {
		if prepend {
			view.rendered = articles
		} else {
			view.rendered = nil
		}
		view.renderedIsError = false
		if !prepend && articleCount == 0 {
			view.showMessageForColor("Nenhum artigo", theme.ColorNameForeground)
		} else {
			view.showArticlesForVariant(updatedArticles, theme.VariantLight)
		}
		view.stopArticleEntryAnimation()
	}

	render()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		render()
	}
}

func benchmarkArticles(count int) []news.Article {
	articles := make([]news.Article, count)
	for index := range articles {
		articles[index] = news.Article{
			Link:    "https://example.com/article/" + strconv.Itoa(index),
			Title:   "Notícia importante " + strconv.Itoa(index),
			Source:  "Jornal de exemplo",
			Summary: "Resumo com conteúdo representativo para medir a construção das linhas.",
		}
	}
	return articles
}
