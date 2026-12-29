// Package bcapi provides a client for the BestChange v2 market data API.
package bcapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client can be shared by multiple goroutines.
type Client struct {
	key  string
	http *http.Client
}

// NewClient makes no requests. A nil HTTP client selects a 15 second timeout.
func NewClient(key string, client *http.Client) (*Client, error) {
	key = strings.TrimSpace(key)
	if key == "" || key == "." || key == ".." || strings.ContainsAny(key, "/\\\r\n") {
		return nil, errors.New("bestchange: invalid API key")
	}
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	// The key is part of the URL. Never follow redirects or expose raw HTTP errors.
	c := *client
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Client{key: key, http: &c}, nil
}

// HTTPError reports a non-200 response without the request URL or body.
type HTTPError struct{ StatusCode int }

func (e *HTTPError) Error() string { return fmt.Sprintf("bestchange: HTTP %d", e.StatusCode) }

var ErrResponse = errors.New("bestchange: invalid API response")

func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://bestchange.app/v2/"+url.PathEscape(c.key)+"/"+path, nil)
	if err != nil {
		return errors.New("bestchange: invalid request")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return requestError(ctx, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return &HTTPError{resp.StatusCode}
	}
	const limit = 32 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return requestError(ctx, err)
	}
	if len(data) > limit || json.Unmarshal(data, out) != nil {
		return ErrResponse
	}
	return nil
}

func requestError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return context.DeadlineExceeded
	}
	return errors.New("bestchange: request failed")
}
