package news

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNormalizeSourceURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  string
		valid bool
	}{
		{input: " <https://example.com/feed.xml> ", want: "https://example.com/feed.xml", valid: true},
		{input: "example.com/feed.xml", want: "https://example.com/feed.xml", valid: true},
		{input: "example.com", want: "https://example.com/", valid: true},
		{input: "ftp://example.com/feed.xml", valid: false},
		{input: "https://example.com/a b", valid: false},
		{input: "", valid: false},
	}
	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			got, err := NormalizeSourceURL(test.input)
			if test.valid {
				if err != nil || got != test.want {
					t.Fatalf("NormalizeSourceURL(%q) = %q, %v; want %q", test.input, got, err, test.want)
				}
				return
			}
			if err == nil {
				t.Fatalf("NormalizeSourceURL(%q) unexpectedly succeeded: %q", test.input, got)
			}
		})
	}
}

func TestValidateRSSFeed(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		contentType string
		body        string
		status      int
		wantErr     bool
	}{
		{name: "rss content", contentType: "application/xml", body: "<rss version=\"2.0\"></rss>", status: http.StatusOK},
		{name: "atom body", contentType: "text/plain", body: "<feed xmlns=\"http://www.w3.org/2005/Atom\"></feed>", status: http.StatusOK},
		{name: "html page", contentType: "text/html", body: "<html></html>", status: http.StatusOK, wantErr: true},
		{name: "not found", contentType: "text/plain", body: "missing", status: http.StatusNotFound, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", test.contentType)
				w.WriteHeader(test.status)
				_, _ = w.Write([]byte(test.body))
			}))
			defer server.Close()

			err := validateRSSFeed(context.Background(), server.Client(), server.URL)
			if (err != nil) != test.wantErr {
				t.Fatalf("validateRSSFeed() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}
