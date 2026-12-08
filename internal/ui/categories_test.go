package ui

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

func TestCategoryPreferencesRoundTripAndSourceMembership(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	categories := []newsCategory{
		{Name: "Cloud", Sources: []string{"https://aws.example/feed.xml", "https://cloud.example/rss"}},
		{Name: "Engenharia", Sources: []string{"https://cloud.example/rss"}},
	}
	if err := saveCategories(app.Preferences(), categories); err != nil {
		t.Fatalf("save categories: %v", err)
	}
	if got := loadCategories(app.Preferences()); !slices.EqualFunc(got, categories, sameCategory) {
		t.Fatalf("loaded categories = %#v, want %#v", got, categories)
	}

	if got, want := categoryNamesForSource(loadCategories(app.Preferences()), "https://cloud.example/rss"), []string{"Cloud", "Engenharia"}; !slices.Equal(got, want) {
		t.Errorf("categories for shared source = %v, want %v", got, want)
	}
}

func TestCategorySummaryForSource(t *testing.T) {
	categories := []newsCategory{
		{Name: "Cloud", Sources: []string{"https://aws.example/feed.xml"}},
		{Name: "Engenharia", Sources: []string{"https://aws.example/feed.xml"}},
	}
	for _, testCase := range []struct {
		name string
		url  string
		want string
	}{
		{name: "without category", url: "https://other.example/rss", want: ""},
		{name: "multiple categories", url: "https://aws.example/feed.xml", want: "Cloud +1"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			if got := categorySummaryForSource(categories, testCase.url); got != testCase.want {
				t.Errorf("category summary = %q, want %q", got, testCase.want)
			}
		})
	}
	if got, want := categorySummaryForSource(categories[:1], "https://aws.example/feed.xml"), "Cloud"; got != want {
		t.Errorf("single category summary = %q, want %q", got, want)
	}
}

func TestFilterArticlesByCategoryUsesSourceURL(t *testing.T) {
	categories := []newsCategory{{Name: "Cloud", Sources: []string{"https://aws.example/feed.xml"}}}
	articles := []news.Article{
		{Title: "AWS", SourceURL: "https://aws.example/feed.xml"},
		{Title: "Cloudflare", SourceURL: "https://cloudflare.example/rss"},
		{Title: "Missing source identifier"},
	}

	if got := filterArticlesByCategory(articles, categories, "Cloud"); len(got) != 1 || got[0].Title != "AWS" {
		t.Errorf("articles in Cloud category = %#v, want only the AWS article", got)
	}
	if got := filterArticlesByCategory(articles, categories, ""); len(got) != len(articles) {
		t.Errorf("articles in All category = %#v, want all %#v", got, articles)
	} else {
		for index := range articles {
			if got[index].Title != articles[index].Title {
				t.Errorf("article at index %d in All category = %q, want %q", index, got[index].Title, articles[index].Title)
			}
		}
	}
}

func TestFilterArticlesByCategoryFallsBackToArticleLinkWhenSourceURLIsMissing(t *testing.T) {
	categories := []newsCategory{{Name: "Go", Sources: []string{"https://go.dev/blog/feed.atom"}}}
	articles := []news.Article{
		{Title: "Go release", Link: "https://go.dev/blog/go1.26"},
		{Title: "Unrelated", Link: "https://example.com/news"},
		{Title: "Explicitly unrelated", Link: "https://go.dev/blog/other", SourceURL: "https://example.com/feed.xml"},
	}

	got := filterArticlesByCategory(articles, categories, "Go")
	if len(got) != 1 || got[0].Title != "Go release" {
		t.Errorf("articles in Go category without source_url = %#v, want only the Go article", got)
	}
	if got, want := categoryNamesForArticle(categories, articles[0]), []string{"Go"}; !slices.Equal(got, want) {
		t.Errorf("category names for article without source_url = %v, want %v", got, want)
	}
}

func TestCategorySourceMatchesWithOrWithoutWWWWhenSourceURLIsMissing(t *testing.T) {
	categories := []newsCategory{{Name: "Go", Sources: []string{"https://asemanago.dev/feed"}}}
	article := news.Article{
		Title: "A Semana Go - Edição Nº 213",
		Link:  "https://www.asemanago.dev/p/a-semana-go-edicao-n-213",
	}

	if got := filterArticlesByCategory([]news.Article{article}, categories, "Go"); len(got) != 1 {
		t.Errorf("articles in Go category = %#v, want the A Semana Go article", got)
	}
	if got, want := categoryNamesForArticle(categories, article), []string{"Go"}; !slices.Equal(got, want) {
		t.Errorf("category names for A Semana Go article = %v, want %v", got, want)
	}
}

func TestFilterArticlesByCategoryMatchesEquivalentExplicitSourceURL(t *testing.T) {
	categories := []newsCategory{
		{Name: "Go", Sources: []string{"https://asemanago.dev/feed.xml"}},
		{Name: "Tecnologia", Sources: []string{"HTTPS://WWW.ASEMANAGO.DEV:443/feed.xml"}},
	}
	article := news.Article{
		Title:     "A Semana Go - Edição Nº 213",
		Link:      "https://www.asemanago.dev/p/a-semana-go-edicao-n-213",
		SourceURL: "HTTPS://WWW.ASEMANAGO.DEV:443/feed.xml",
	}

	got := filterArticlesByCategory([]news.Article{article}, categories, "Go")
	if len(got) != 1 || got[0].Title != article.Title {
		t.Errorf("articles in Go category = %#v, want the article with equivalent source URL", got)
	}
	if got, want := categoryNamesForArticle(categories, article), []string{"Go", "Tecnologia"}; !slices.Equal(got, want) {
		t.Errorf("category names for article with equivalent source URL = %v, want %v", got, want)
	}
}

func TestRemoveSourceFromCategoriesKeepsOtherMemberships(t *testing.T) {
	categories := []newsCategory{
		{Name: "Cloud", Sources: []string{"https://aws.example/feed.xml", "https://cloud.example/rss"}},
		{Name: "Engenharia", Sources: []string{"https://aws.example/feed.xml"}},
	}

	got := removeSourceFromCategories(categories, "https://aws.example/feed.xml")
	if len(got) != 2 || !slices.Equal(got[0].Sources, []string{"https://cloud.example/rss"}) || len(got[1].Sources) != 0 {
		t.Fatalf("categories after source removal = %#v, want retained categories without the removed source", got)
	}
}

func TestLoadCategoriesIgnoresInvalidStoredJSON(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	app.Preferences().SetString(categoriesPreferenceKey, "not-json")

	if got := loadCategories(app.Preferences()); len(got) != 0 {
		t.Errorf("categories from invalid stored JSON = %#v, want empty", got)
	}
}

func TestArticleSourceURLIsOptionalJSONField(t *testing.T) {
	var article news.Article
	if err := json.Unmarshal([]byte(`{"source":"AWS","source_url":"https://aws.example/feed.xml"}`), &article); err != nil {
		t.Fatalf("decode article: %v", err)
	}
	if got, want := article.SourceURL, "https://aws.example/feed.xml"; got != want {
		t.Errorf("article source URL = %q, want %q", got, want)
	}

	article = news.Article{}
	if err := json.Unmarshal([]byte(`{"source":"AWS"}`), &article); err != nil {
		t.Fatalf("decode article without source URL: %v", err)
	}
	if article.SourceURL != "" {
		t.Errorf("missing article source URL = %q, want empty", article.SourceURL)
	}
}

func TestArticleCategoryNamesAreAccessible(t *testing.T) {
	label := articleRowAccessibilityLabel(
		news.Article{Source: "AWS Architecture Blog", Title: "Cloud updates"},
		false,
		[]string{"Cloud", "Engenharia"},
	)
	for _, category := range []string{"Cloud", "Engenharia"} {
		if !strings.Contains(label, category) {
			t.Errorf("article accessibility label %q does not include category %q", label, category)
		}
	}
}

func BenchmarkFilterArticlesByCategory(b *testing.B) {
	for _, articleCount := range []int{100, 1_000} {
		for _, categoryCount := range []int{5, 20} {
			name := strconv.Itoa(articleCount) + "-articles/" + strconv.Itoa(categoryCount) + "-categories"
			b.Run(name, func(b *testing.B) {
				categories, articles := benchmarkCategoryFilterInput(articleCount, categoryCount)
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					filterArticlesByCategory(articles, categories, "Category 0")
				}
			})
		}
	}
}

func benchmarkCategoryFilterInput(articleCount, categoryCount int) ([]newsCategory, []news.Article) {
	const sourcesPerCategory = 8
	categories := make([]newsCategory, categoryCount)
	sourceURLs := make([][]string, categoryCount)
	for categoryIndex := range categoryCount {
		category := newsCategory{Name: "Category " + strconv.Itoa(categoryIndex)}
		for sourceIndex := range sourcesPerCategory {
			sourceURL := "https://source-" + strconv.Itoa(categoryIndex) + "-" + strconv.Itoa(sourceIndex) + ".example/feed.xml"
			category.Sources = append(category.Sources, sourceURL)
			sourceURLs[categoryIndex] = append(sourceURLs[categoryIndex], sourceURL)
		}
		categories[categoryIndex] = category
	}

	articles := make([]news.Article, articleCount)
	for articleIndex := range articleCount {
		categoryIndex := articleIndex % categoryCount
		sourceURL := sourceURLs[categoryIndex][articleIndex%sourcesPerCategory]
		articles[articleIndex] = news.Article{SourceURL: sourceURL}
	}
	return categories, articles
}
