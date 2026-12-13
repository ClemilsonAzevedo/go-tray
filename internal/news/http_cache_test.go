package news

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewsClientReusesFreshCachedResponse(t *testing.T) {
	t.Parallel()

	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.Header().Set("Cache-Control", "max-age=60, stale-while-revalidate=300")
		w.Header().Set("ETag", `"news-v1"`)
		_, _ = w.Write([]byte(`{"articles":[{"title":"cached"}],"total":1}`))
	}))
	t.Cleanup(server.Close)

	client := &Client{baseURL: server.URL, httpClient: server.Client()}
	sources := []string{"https://one.example/feed.xml"}
	var fetchedAt time.Time
	for range 2 {
		response, err := client.FetchArticles(context.Background(), sources)
		if err != nil {
			t.Fatalf("fetch articles: %v", err)
		}
		if got := response.Articles[0].Title; got != "cached" {
			t.Fatalf("article title = %q, want cached", got)
		}
		if response.FetchedAt.IsZero() {
			t.Fatal("cached response has no fetch timestamp")
		}
		if fetchedAt.IsZero() {
			fetchedAt = response.FetchedAt
		} else if !response.FetchedAt.Equal(fetchedAt) {
			t.Fatalf("fresh cache timestamp = %s, want original fetch time %s", response.FetchedAt, fetchedAt)
		}
	}
	if requests != 1 {
		t.Fatalf("request count = %d, want 1 while the response is fresh", requests)
	}
}

func TestNewsClientRevalidatesCachedResponseWithETag(t *testing.T) {
	t.Parallel()

	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if requests == 1 {
			w.Header().Set("Cache-Control", "max-age=0")
			w.Header().Set("ETag", `"news-v1"`)
			_, _ = w.Write([]byte(`{"articles":[{"title":"cached"}],"total":1}`))
			return
		}

		if got := r.Header.Get("If-None-Match"); got != `"news-v1"` {
			t.Errorf("If-None-Match = %q, want %q", got, `"news-v1"`)
		}
		w.Header().Set("Cache-Control", "max-age=60")
		w.Header().Set("ETag", `"news-v1"`)
		w.WriteHeader(http.StatusNotModified)
	}))
	t.Cleanup(server.Close)

	client := &Client{baseURL: server.URL, httpClient: server.Client()}
	sources := []string{"https://one.example/feed.xml"}
	var firstFetchedAt time.Time
	var validatedFetchedAt time.Time
	for index := range 2 {
		response, err := client.FetchArticles(context.Background(), sources)
		if err != nil {
			t.Fatalf("fetch articles: %v", err)
		}
		if got := response.Articles[0].Title; got != "cached" {
			t.Fatalf("article title = %q, want cached", got)
		}
		if index == 0 {
			firstFetchedAt = response.FetchedAt
		} else {
			if response.FetchedAt.Before(firstFetchedAt) {
				t.Fatalf("304 validation time = %s, want no earlier than initial response time %s", response.FetchedAt, firstFetchedAt)
			}
			validatedFetchedAt = response.FetchedAt
		}
	}
	response, err := client.FetchArticles(context.Background(), sources)
	if err != nil {
		t.Fatalf("fetch revalidated response: %v", err)
	}
	if !response.FetchedAt.Equal(validatedFetchedAt) {
		t.Fatalf("fresh response timestamp = %s, want 304 validation time %s", response.FetchedAt, validatedFetchedAt)
	}
	if requests != 2 {
		t.Fatalf("request count = %d, want initial request and one conditional revalidation followed by a fresh cache hit", requests)
	}
}

func TestNewsClientRevalidatesStaleResponseInBackground(t *testing.T) {
	t.Parallel()

	requests := 0
	revalidationStarted := make(chan struct{})
	releaseRevalidation := make(chan struct{})
	revalidationResponded := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if requests == 1 {
			w.Header().Set("Cache-Control", "max-age=0, stale-while-revalidate=60")
			w.Header().Set("ETag", `"news-v1"`)
			_, _ = w.Write([]byte(`{"articles":[{"title":"stale"}],"total":1}`))
			return
		}
		if requests != 2 {
			t.Errorf("unexpected request count %d", requests)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if got := r.Header.Get("If-None-Match"); got != `"news-v1"` {
			t.Errorf("If-None-Match = %q, want %q", got, `"news-v1"`)
		}
		close(revalidationStarted)
		select {
		case <-releaseRevalidation:
		case <-r.Context().Done():
			return
		}
		w.Header().Set("Cache-Control", "max-age=60, stale-while-revalidate=300")
		w.Header().Set("ETag", `"news-v2"`)
		_, _ = w.Write([]byte(`{"articles":[{"title":"fresh"}],"total":1}`))
		close(revalidationResponded)
	}))
	t.Cleanup(server.Close)

	client := &Client{baseURL: server.URL, httpClient: server.Client()}
	sources := []string{"https://one.example/feed.xml"}
	initial, err := client.FetchArticles(context.Background(), sources)
	if err != nil {
		t.Fatalf("initial fetch: %v", err)
	}
	if got := initial.Articles[0].Title; got != "stale" {
		t.Fatalf("initial title = %q, want stale", got)
	}

	type fetchResult struct {
		response Response
		err      error
	}
	result := make(chan fetchResult, 1)
	go func() {
		response, err := client.FetchArticles(context.Background(), sources)
		result <- fetchResult{response: response, err: err}
	}()

	select {
	case fetched := <-result:
		if fetched.err != nil {
			t.Fatalf("stale fetch: %v", fetched.err)
		}
		if got := fetched.response.Articles[0].Title; got != "stale" {
			t.Fatalf("stale-while-revalidate title = %q, want stale", got)
		}
	case <-time.After(time.Second):
		close(releaseRevalidation)
		t.Fatal("stale response waited for background revalidation")
	}

	select {
	case <-revalidationStarted:
	case <-time.After(time.Second):
		close(releaseRevalidation)
		t.Fatal("background revalidation did not start")
	}
	close(releaseRevalidation)
	select {
	case <-revalidationResponded:
	case <-time.After(time.Second):
		t.Fatal("background revalidation did not finish its response")
	}

	deadline := time.Now().Add(time.Second)
	for {
		client.cache.mu.Lock()
		inFlight := len(client.cache.revalidations) != 0
		client.cache.mu.Unlock()
		if !inFlight {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("background revalidation remained in flight")
		}
		time.Sleep(time.Millisecond)
	}

	updated, err := client.FetchArticles(context.Background(), sources)
	if err != nil {
		t.Fatalf("fetch updated response: %v", err)
	}
	if got := updated.Articles[0].Title; got != "fresh" {
		t.Fatalf("updated title = %q, want fresh", got)
	}
	if requests != 2 {
		t.Fatalf("request count = %d, want initial request and background revalidation", requests)
	}
}

func TestNewsClientPublishesBackgroundRevalidation(t *testing.T) {
	t.Parallel()

	type backgroundUpdate struct {
		sources  []string
		response Response
	}
	updates := make(chan backgroundUpdate, 1)
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		if requests == 1 {
			w.Header().Set("Cache-Control", "max-age=0, stale-while-revalidate=60")
			w.Header().Set("ETag", `"news-v1"`)
			_, _ = w.Write([]byte(`{"articles":[{"title":"stale"}],"total":1}`))
			return
		}

		w.Header().Set("Cache-Control", "max-age=60, stale-while-revalidate=300")
		w.Header().Set("ETag", `"news-v2"`)
		_, _ = w.Write([]byte(`{"articles":[{"title":"fresh"}],"total":1}`))
	}))
	t.Cleanup(server.Close)

	client := &Client{baseURL: server.URL, httpClient: server.Client()}
	sources := []string{"https://one.example/feed.xml"}
	client.SetBackgroundUpdateHandler(func(gotSources []string, response Response) {
		updates <- backgroundUpdate{sources: gotSources, response: response}
	})
	if _, err := client.FetchArticles(context.Background(), sources); err != nil {
		t.Fatalf("initial fetch: %v", err)
	}
	if response, err := client.FetchArticles(context.Background(), sources); err != nil || response.Articles[0].Title != "stale" {
		t.Fatalf("stale fetch = %#v, %v; want stale response", response, err)
	}

	select {
	case update := <-updates:
		if !slices.Equal(update.sources, sources) {
			t.Errorf("updated sources = %#v, want %#v", update.sources, sources)
		}
		if len(update.response.Articles) != 1 || update.response.Articles[0].Title != "fresh" {
			t.Errorf("updated response = %#v, want fresh article", update.response)
		}
	case <-time.After(time.Second):
		t.Fatal("background revalidation did not publish its response")
	}
}

func TestNewsClientSignalsBackgroundRevalidationStartAndFinish(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name       string
		statusCode int
	}{
		{name: "success", statusCode: http.StatusOK},
		{name: "failure", statusCode: http.StatusServiceUnavailable},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var requests atomic.Int32
			requestStarted := make(chan struct{})
			releaseResponse := make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if requests.Add(1) == 1 {
					w.Header().Set("Cache-Control", "max-age=0, stale-while-revalidate=60")
					_, _ = w.Write([]byte(`{"articles":[{"title":"cached"}],"total":1}`))
					return
				}
				close(requestStarted)
				<-releaseResponse
				w.Header().Set("Cache-Control", "max-age=60")
				if test.statusCode != http.StatusOK {
					w.WriteHeader(test.statusCode)
					_, _ = w.Write([]byte(`{"detail":"revalidation failed"}`))
					return
				}
				_, _ = w.Write([]byte(`{"articles":[{"title":"fresh"}],"total":1}`))
			}))
			t.Cleanup(server.Close)

			client := &Client{baseURL: server.URL, httpClient: server.Client()}
			sources := []string{"https://example.com/feed.xml"}
			type activity struct {
				sources []string
				active  bool
			}
			activities := make(chan activity, 2)
			client.SetBackgroundRevalidationHandler(func(gotSources []string, active bool) {
				activities <- activity{sources: gotSources, active: active}
			})
			if _, err := client.FetchArticles(context.Background(), sources); err != nil {
				t.Fatalf("initial fetch: %v", err)
			}
			if response, err := client.FetchArticles(context.Background(), sources); err != nil || response.Articles[0].Title != "cached" {
				t.Fatalf("stale fetch = %#v, %v; want cached article", response, err)
			}

			select {
			case event := <-activities:
				if !event.active || !slices.Equal(event.sources, sources) {
					t.Fatalf("revalidation start event = %+v, want active for configured sources", event)
				}
			case <-time.After(time.Second):
				t.Fatal("background revalidation start was not reported")
			}
			select {
			case <-requestStarted:
			case <-time.After(time.Second):
				t.Fatal("background request did not start")
			}
			close(releaseResponse)
			select {
			case event := <-activities:
				if event.active || !slices.Equal(event.sources, sources) {
					t.Fatalf("revalidation finish event = %+v, want inactive for configured sources", event)
				}
			case <-time.After(time.Second):
				t.Fatal("background revalidation finish was not reported")
			}
		})
	}
}
