package news

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestDecodeNewsResponse(t *testing.T) {
	t.Parallel()

	const body = `{"articles":[{"author":"Marina Temkin","date":"2026-11-25T22:44:32Z","link":"https://techcrunch.com/2026/11/25/example/","published":"Wed, 25 Nov 2026 22:44:32 +0000","source":"TechCrunch","summary":"A sample summary.","terms":["science"],"title":"A sample headline"}],"total":1}`

	var response Response
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatalf("decode API response: %v", err)
	}
	if response.Total != 1 || len(response.Articles) != 1 {
		t.Fatalf("unexpected response totals: total=%d articles=%d", response.Total, len(response.Articles))
	}
	article := response.Articles[0]
	if article.Title != "A sample headline" || article.Published != "Wed, 25 Nov 2026 22:44:32 +0000" {
		t.Fatalf("unexpected article fields: %#v", article)
	}
	if want := time.Date(2026, time.November, 25, 22, 44, 32, 0, time.UTC); !article.Date.Equal(want) {
		t.Fatalf("article date = %s, want %s", article.Date, want)
	}
}

func TestNewsClientUsesSourcesQueryParameter(t *testing.T) {
	t.Parallel()

	sources := []string{"https://one.example/feed.xml", "https://two.example/rss"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/news" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if _, ok := r.URL.Query()["criterion"]; ok {
			t.Errorf("request unexpectedly includes criterion: %s", r.URL.RawQuery)
		}
		if got := r.URL.Query()["sources"]; !slices.Equal(got, sources) {
			t.Errorf("sources = %#v, want %#v", got, sources)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"articles":[],"total":0}`))
	}))
	t.Cleanup(server.Close)

	client := &Client{baseURL: server.URL, httpClient: server.Client()}
	response, err := client.FetchArticles(context.Background(), sources)
	if err != nil {
		t.Fatalf("fetch articles: %v", err)
	}
	if response.Total != 0 || response.Articles == nil {
		t.Fatalf("unexpected empty response: %#v", response)
	}
}

func TestNewsClientSortsArticlesNewestFirst(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"articles":[{"date":"2026-01-01T00:00:00Z","title":"older"},{"date":"2026-11-01T00:00:00Z","title":"newer"}],"total":2}`))
	}))
	t.Cleanup(server.Close)

	client := &Client{baseURL: server.URL, httpClient: server.Client()}
	response, err := client.FetchArticles(context.Background(), []string{"https://one.example/feed.xml"})
	if err != nil {
		t.Fatalf("fetch articles: %v", err)
	}
	if got := response.Articles[0].Title; got != "newer" {
		t.Fatalf("newest article = %q, want %q", got, "newer")
	}
}

func TestNewsClientIncludesHTTPErrorDetail(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"detail":"service is warming up"}`))
	}))
	t.Cleanup(server.Close)

	client := &Client{baseURL: server.URL, httpClient: server.Client()}
	_, err := client.FetchArticles(context.Background(), []string{"https://one.example/feed.xml"})
	if err == nil || !strings.Contains(err.Error(), "service is warming up") {
		t.Fatalf("error = %v, want API detail", err)
	}
}

func TestNewsClientIncludesArrayHTTPErrorDetail(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`[{"detail":"sources is required"}]`))
	}))
	t.Cleanup(server.Close)

	client := &Client{baseURL: server.URL, httpClient: server.Client()}
	_, err := client.FetchArticles(context.Background(), []string{"https://one.example/feed.xml"})
	if err == nil || !strings.Contains(err.Error(), "sources is required") {
		t.Fatalf("error = %v, want API error-array detail", err)
	}
}
