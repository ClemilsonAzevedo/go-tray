package ui

import (
	"encoding/json"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"github.com/clemilsonazevedo/look-news/go-tray/internal/news"
)

const categoriesPreferenceKey = "categories"

type newsCategory struct {
	Name    string   `json:"name"`
	Sources []string `json:"sources"`
}

func loadCategories(preferences fyne.Preferences) []newsCategory {
	var categories []newsCategory
	if value := preferences.String(categoriesPreferenceKey); value != "" {
		if err := json.Unmarshal([]byte(value), &categories); err != nil {
			return []newsCategory{}
		}
	}
	if categories == nil {
		return []newsCategory{}
	}
	return categories
}

func saveCategories(preferences fyne.Preferences, categories []newsCategory) error {
	if categories == nil {
		categories = []newsCategory{}
	}
	data, err := json.Marshal(categories)
	if err != nil {
		return err
	}
	preferences.SetString(categoriesPreferenceKey, string(data))
	return nil
}

func sameCategory(left, right newsCategory) bool {
	return left.Name == right.Name && slices.Equal(left.Sources, right.Sources)
}

func categoryNamesForSource(categories []newsCategory, sourceURL string) []string {
	if sourceURL == "" {
		return nil
	}
	names := make([]string, 0, len(categories))
	for _, category := range categories {
		if slices.Contains(category.Sources, sourceURL) {
			names = append(names, category.Name)
		}
	}
	return names
}

func categoryNamesForArticle(categories []newsCategory, article news.Article) []string {
	names := make([]string, 0, len(categories))
	for _, category := range categories {
		for _, sourceURL := range category.Sources {
			if articleMatchesCategorySource(article, sourceURL) {
				names = append(names, category.Name)
				break
			}
		}
	}
	return names
}

func categorySummaryForSource(categories []newsCategory, sourceURL string) string {
	names := categoryNamesForSource(categories, sourceURL)
	if len(names) == 0 {
		return ""
	}
	if len(names) == 1 {
		return names[0]
	}
	return names[0] + " +" + strconv.Itoa(len(names)-1)
}

func filterArticlesByCategory(articles []news.Article, categories []newsCategory, categoryName string) []news.Article {
	if categoryName == "" {
		return slices.Clone(articles)
	}
	for _, category := range categories {
		if category.Name != categoryName {
			continue
		}
		filtered := make([]news.Article, 0, len(articles))
		for _, article := range articles {
			for _, sourceURL := range category.Sources {
				if articleMatchesCategorySource(article, sourceURL) {
					filtered = append(filtered, article)
					break
				}
			}
		}
		return filtered
	}
	return slices.Clone(articles)
}

func articleMatchesCategorySource(article news.Article, sourceURL string) bool {
	if article.SourceURL != "" {
		return article.SourceURL == sourceURL
	}
	articleHost := httpURLHostname(article.Link)
	sourceHost := httpURLHostname(sourceURL)
	return articleHost != "" && strings.EqualFold(articleHost, sourceHost)
}

func httpURLHostname(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return ""
	}
	return parsed.Hostname()
}

func removeSourceFromCategories(categories []newsCategory, sourceURL string) []newsCategory {
	updated := make([]newsCategory, len(categories))
	for index, category := range categories {
		updated[index] = newsCategory{
			Name:    category.Name,
			Sources: slices.DeleteFunc(slices.Clone(category.Sources), func(source string) bool { return source == sourceURL }),
		}
	}
	return updated
}
