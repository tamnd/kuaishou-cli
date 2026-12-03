// Package kuaishou is the library behind the ks command line:
// the HTTP client, request shaping, and the typed data models for Kuaishou
// (快手) — China's second-largest short-video platform.
//
// The GraphQL endpoint at https://www.kuaishou.com/graphql is publicly
// accessible without authentication for trending and feed data. Search via
// visionSearchPhoto works best with a browser cookie set via KS_COOKIE or
// the --cookie flag.
//
// The Client rate-limits itself to one request per Rate duration and retries
// transient failures (429, 5xx) with exponential back-off.
package kuaishou

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const (
	// DefaultUserAgent mimics a browser so the GraphQL API returns data.
	DefaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) " +
		"AppleWebKit/537.36 (KHTML, like Gecko) " +
		"Chrome/120.0.0.0 Safari/537.36"

	// Host is the site this client talks to.
	Host = "www.kuaishou.com"

	// GraphQLURL is the endpoint for all GraphQL queries.
	GraphQLURL = "https://www.kuaishou.com/graphql"

	// VideoURLPrefix is prepended to a photo ID to form the canonical URL.
	VideoURLPrefix = "https://www.kuaishou.com/video/"
)

// ErrNotFound signals that the requested video or resource does not exist.
var ErrNotFound = fmt.Errorf("kuaishou: not found")

// ErrRateLimited signals that the server is rate-limiting or blocking the client.
var ErrRateLimited = fmt.Errorf("kuaishou: rate limited or blocked")

// Config holds constructor parameters for Client.
type Config struct {
	GraphQLURL string
	UserAgent  string
	Cookie     string
	Rate       time.Duration
	Retries    int
	Timeout    time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		GraphQLURL: GraphQLURL,
		UserAgent:  DefaultUserAgent,
		Rate:       500 * time.Millisecond,
		Retries:    3,
		Timeout:    30 * time.Second,
	}
}

// Client is a rate-limited HTTP client for the Kuaishou GraphQL API.
type Client struct {
	cfg  Config
	http *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client configured with cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// pace enforces the minimum gap between requests.
func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	elapsed := time.Since(c.last)
	if elapsed < c.cfg.Rate {
		time.Sleep(c.cfg.Rate - elapsed)
	}
	c.last = time.Now()
}

// gqlRequest is the JSON body sent to the GraphQL endpoint.
type gqlRequest struct {
	OperationName string         `json:"operationName"`
	Variables     map[string]any `json:"variables"`
	Query         string         `json:"query"`
}

// post sends a GraphQL request and JSON-decodes the response into v.
func (c *Client) post(ctx context.Context, req gqlRequest, v any) error {
	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("kuaishou: marshal: %w", err)
	}

	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		respBody, retry, err := c.doPost(ctx, body)
		if err == nil {
			return json.Unmarshal(respBody, v)
		}
		lastErr = err
		if !retry {
			return err
		}
	}
	return lastErr
}

func (c *Client) doPost(ctx context.Context, body []byte) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.GraphQLURL, bytes.NewReader(body))
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Referer", "https://www.kuaishou.com/")
	req.Header.Set("Origin", "https://www.kuaishou.com")
	if c.cfg.Cookie != "" {
		req.Header.Set("Cookie", c.cfg.Cookie)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, true, ErrRateLimited
	}
	if resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("kuaishou: http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("kuaishou: http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}
