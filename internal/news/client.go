package news

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	defaultAPIURL              = "https://look-news-api.onrender.com"
	requestTimeout             = 90 * time.Second
	maximumErrorResponseLength = 1 << 20
)

type apiError struct {
	Detail   string         `json:"detail"`
	Errors   []apiErrorItem `json:"errors"`
	Instance string         `json:"instance"`
	Status   int            `json:"status"`
	Title    string         `json:"title"`
	Type     string         `json:"type"`
}

type apiErrorItem struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

// Client calls the Look News API and validates RSS feed URLs.
type Client struct {
	baseURL                   string
	httpClient                *http.Client
	cache                     httpResponseCache
	backgroundUpdateMu        sync.RWMutex
	backgroundUpdateHandler   func([]string, Response)
	backgroundActivityHandler func([]string, bool)
}

var _ Service = (*Client)(nil)

// NewClient creates an API client using the configured backend.
func NewClient() *Client {
	baseURL := strings.TrimSpace(os.Getenv("LOOK_NEWS_BACKEND_URL"))
	if baseURL == "" {
		baseURL = defaultAPIURL
	}

	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: requestTimeout,
		},
	}
}

// SetBackgroundUpdateHandler registers a callback for successful background revalidations.
func (c *Client) SetBackgroundUpdateHandler(handler func([]string, Response)) {
	c.backgroundUpdateMu.Lock()
	c.backgroundUpdateHandler = handler
	c.backgroundUpdateMu.Unlock()
}

// SetBackgroundRevalidationHandler registers a callback for background cache
// revalidations, reporting both start and finish, including failed requests.
func (c *Client) SetBackgroundRevalidationHandler(handler func([]string, bool)) {
	c.backgroundUpdateMu.Lock()
	c.backgroundActivityHandler = handler
	c.backgroundUpdateMu.Unlock()
}

func (c *Client) notifyBackgroundRevalidation(sources []string, active bool) {
	c.backgroundUpdateMu.RLock()
	handler := c.backgroundActivityHandler
	c.backgroundUpdateMu.RUnlock()
	if handler != nil {
		handler(slices.Clone(sources), active)
	}
}

// FetchArticles retrieves and sorts articles from the configured RSS sources.
func (c *Client) FetchArticles(ctx context.Context, sources []string) (Response, error) {
	if len(sources) == 0 {
		return Response{}, errors.New("nenhuma fonte RSS foi configurada")
	}

	baseURL, err := url.Parse(c.baseURL)
	if err != nil {
		return Response{}, fmt.Errorf("analisar URL da API: %w", err)
	}
	if baseURL.Scheme == "" || baseURL.Host == "" {
		return Response{}, fmt.Errorf("URL da API inválida: %q", c.baseURL)
	}

	endpoint := baseURL.JoinPath("news")
	query := endpoint.Query()
	for _, source := range sources {
		query.Add("sources", source)
	}
	endpoint.RawQuery = query.Encode()
	sources = slices.Clone(sources)

	requestContext, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	return c.fetchArticles(requestContext, endpoint.String(), sources)
}

func apiErrorMessage(body []byte) string {
	response, err := decodeJSON[apiError](bytes.NewReader(body))
	if err == nil {
		if message := response.message(); message != "" {
			return message
		}
	}

	responses, err := decodeJSON[[]apiError](bytes.NewReader(body))
	if err != nil {
		return ""
	}
	messages := make([]string, 0, len(responses))
	for _, response := range responses {
		if message := response.message(); message != "" {
			messages = append(messages, message)
		}
	}
	return strings.Join(messages, "; ")
}

func (e apiError) message() string {
	if e.Detail != "" {
		return e.Detail
	}
	if len(e.Errors) > 0 {
		messages := make([]string, 0, len(e.Errors))
		for _, item := range e.Errors {
			if item.Reason != "" {
				messages = append(messages, item.Reason)
			}
		}
		if len(messages) > 0 {
			return strings.Join(messages, "; ")
		}
	}
	return e.Title
}

func decodeJSON[T any](reader io.Reader) (T, error) {
	var value T
	if err := json.NewDecoder(reader).Decode(&value); err != nil {
		return value, err
	}
	return value, nil
}
