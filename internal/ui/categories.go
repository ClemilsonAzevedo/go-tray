package ui

import (
	"encoding/json"
	"net"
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
	return newCategoryArticleIndex(categories).namesForArticle(article)
}

type categoryArticleIndex struct {
	sourceURLKeys    map[string]string
	categoriesByURL  map[string][]string
	categoriesByHost map[string][]string
}

type categorySourceMatcher struct {
	sourceURLs map[string]struct{}
	hosts      map[string]struct{}
}

func newCategorySourceMatcher(sourceURLs []string) categorySourceMatcher {
	matcher := categorySourceMatcher{
		sourceURLs: make(map[string]struct{}, len(sourceURLs)),
		hosts:      make(map[string]struct{}, len(sourceURLs)),
	}
	for _, sourceURL := range sourceURLs {
		key, host := categorySourceIdentity(sourceURL)
		if key != "" {
			matcher.sourceURLs[sourceURL] = struct{}{}
			matcher.sourceURLs[key] = struct{}{}
		}
		if host != "" {
			matcher.hosts[host] = struct{}{}
		}
	}
	return matcher
}

func newCategoryArticleIndex(categories []newsCategory) categoryArticleIndex {
	index := categoryArticleIndex{
		sourceURLKeys:    make(map[string]string),
		categoriesByURL:  make(map[string][]string),
		categoriesByHost: make(map[string][]string),
	}
	for _, category := range categories {
		for _, sourceURL := range category.Sources {
			key, host := categorySourceIdentity(sourceURL)
			if key != "" {
				index.sourceURLKeys[sourceURL] = key
				index.categoriesByURL[key] = appendCategoryName(index.categoriesByURL[key], category.Name)
			}
			if host != "" {
				index.categoriesByHost[host] = appendCategoryName(index.categoriesByHost[host], category.Name)
			}
		}
	}
	return index
}

func appendCategoryName(names []string, name string) []string {
	if slices.Contains(names, name) {
		return names
	}
	return append(names, name)
}

func (index categoryArticleIndex) namesForArticle(article news.Article) []string {
	if article.SourceURL != "" {
		if key, exists := index.sourceURLKeys[article.SourceURL]; exists {
			return index.categoriesByURL[key]
		}
		key, _ := categorySourceIdentity(article.SourceURL)
		return index.categoriesByURL[key]
	}
	_, host := categorySourceIdentity(article.Link)
	return index.categoriesByHost[host]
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
		if category.Name == categoryName {
			matcher := newCategorySourceMatcher(category.Sources)
			filtered := make([]news.Article, 0, len(articles))
			for _, article := range articles {
				if matcher.matches(article) {
					filtered = append(filtered, article)
				}
			}
			return filtered
		}
	}
	return slices.Clone(articles)
}

func (matcher categorySourceMatcher) matches(article news.Article) bool {
	if article.SourceURL != "" {
		if _, exists := matcher.sourceURLs[article.SourceURL]; exists {
			return true
		}
		key, _ := categorySourceIdentity(article.SourceURL)
		_, exists := matcher.sourceURLs[key]
		return key != "" && exists
	}
	_, host := categorySourceIdentity(article.Link)
	_, exists := matcher.hosts[host]
	return host != "" && exists
}

func categorySourceIdentity(raw string) (string, string) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.User != nil || parsed.Hostname() == "" {
		return "", ""
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", ""
	}

	host := strings.TrimPrefix(strings.ToLower(parsed.Hostname()), "www.")
	if host == "" {
		return "", ""
	}
	port := parsed.Port()
	if parsed.Scheme == "http" && port == "80" || parsed.Scheme == "https" && port == "443" {
		port = ""
	}
	parsed.Host = host
	if strings.Contains(host, ":") {
		parsed.Host = "[" + host + "]"
	}
	if port != "" {
		parsed.Host = net.JoinHostPort(host, port)
	}
	if parsed.Path == "" {
		parsed.Path = "/"
	}
	parsed.Fragment = ""
	parsed.RawFragment = ""
	return parsed.String(), host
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
