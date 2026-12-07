// Package googlesearchconsole is a Google Search Console API client for Laravel for Go: search
// analytics by query, page and country, URL inspection, and listing, submitting and deleting
// sitemaps.
package googlesearchconsole

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/httpclient"
)

// Config is the client config, read from GOOGLE_SEARCH_CONSOLE_* env vars.
type Config struct {
	// AccessToken (GOOGLE_SEARCH_CONSOLE_ACCESS_TOKEN): an OAuth token with the webmasters scope.
	AccessToken string
	// SiteURL (GOOGLE_SEARCH_CONSOLE_SITE_URL) is the default property: https://example.com/ or
	// sc-domain:example.com.
	SiteURL string
	// Timeout (GOOGLE_SEARCH_CONSOLE_TIMEOUT, seconds), default 8.
	Timeout time.Duration
	BaseURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{Timeout: 8 * time.Second, BaseURL: "https://searchconsole.googleapis.com"}
}

// ErrMissingSiteURL is returned, before sending anything, when no site URL is given or configured.
var ErrMissingSiteURL = errors.New("No Google Search Console site URL provided. Pass one or set GOOGLE_SEARCH_CONSOLE_SITE_URL.")

// APIError is a call Google refused: its error.message, the HTTP status and the whole body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return e.Message }

// Client is the package and the client.
type Client struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Client {
	c := &Client{configure: configure, config: DefaultConfig()}
	for _, f := range configure {
		f(&c.config)
	}
	return c
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Client { return &Client{config: cfg} }

// Register reads GOOGLE_SEARCH_CONSOLE_* and installs the client.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.AccessToken = env.String("GOOGLE_SEARCH_CONSOLE_ACCESS_TOKEN", "")
	cfg.SiteURL = env.String("GOOGLE_SEARCH_CONSOLE_SITE_URL", "")
	cfg.Timeout = time.Duration(env.Int("GOOGLE_SEARCH_CONSOLE_TIMEOUT", 8)) * time.Second
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

// encode is PHP rawurlencode: everything but A-Z a-z 0-9 - _ . ~.
func encode(value string) string {
	var b strings.Builder
	for _, c := range []byte(value) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("-_.~", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func (c *Client) site(siteURL string) (string, error) {
	if siteURL != "" {
		return siteURL, nil
	}
	if c.config.SiteURL != "" {
		return c.config.SiteURL, nil
	}
	return "", ErrMissingSiteURL
}

func (c *Client) send(ctx context.Context, method, path string, body any) (map[string]any, error) {
	req := httpclient.BaseURL(strings.TrimRight(c.config.BaseURL, "/")).Timeout(c.config.Timeout).AcceptJSON()
	if c.config.AccessToken != "" {
		req = req.Token(c.config.AccessToken)
	}
	if body != nil {
		req = req.JSON(body)
	}
	res, err := req.Send(ctx, method, path)
	if err != nil {
		return nil, err
	}
	data, _ := res.JSON[map[string]any]()
	if res.Failed() {
		message := fmt.Sprintf("Google Search Console API error (HTTP %d).", res.Status)
		if e, ok := data["error"].(map[string]any); ok {
			if m, ok := e["message"].(string); ok {
				message = m
			}
		}
		return nil, &APIError{Status: res.Status, Message: message, Body: data}
	}
	return data, nil
}

func list(data map[string]any, key string) []map[string]any {
	items, _ := data[key].([]any)
	rows := []map[string]any{}
	for _, item := range items {
		if row, ok := item.(map[string]any); ok {
			rows = append(rows, row)
		}
	}
	return rows
}

// Range is a search analytics query. Empty dates mean the 28 days ending 3 days ago (Search
// Console's data lag).
type Range struct {
	// SiteURL is the property; the configured one when empty.
	SiteURL string
	// StartDate and EndDate are YYYY-MM-DD.
	StartDate, EndDate string
	// Limit is the row limit, default 100.
	Limit int
}

// SearchAnalytics returns rows (keys, clicks, impressions, ctr, position) grouped by dimension
// (query, page, country, device, date, searchAppearance).
func (c *Client) SearchAnalytics(ctx context.Context, dimension string, r Range) ([]map[string]any, error) {
	site, err := c.site(r.SiteURL)
	if err != nil {
		return nil, err
	}
	end := date.Now(ctx).AddDate(0, 0, -3)
	start, finish := end.AddDate(0, 0, -28).Format(time.DateOnly), end.Format(time.DateOnly)
	if r.StartDate != "" {
		start = r.StartDate
	}
	if r.EndDate != "" {
		finish = r.EndDate
	}
	limit := r.Limit
	if limit <= 0 {
		limit = 100
	}
	data, err := c.send(ctx, http.MethodPost, "/webmasters/v3/sites/"+encode(site)+"/searchAnalytics/query",
		map[string]any{"startDate": start, "endDate": finish, "rowLimit": limit, "dimensions": []string{dimension}})
	if err != nil {
		return nil, err
	}
	return list(data, "rows"), nil
}

func (c *Client) SearchAnalyticsByQuery(ctx context.Context, r Range) ([]map[string]any, error) {
	return c.SearchAnalytics(ctx, "query", r)
}

func (c *Client) SearchAnalyticsByPage(ctx context.Context, r Range) ([]map[string]any, error) {
	return c.SearchAnalytics(ctx, "page", r)
}

func (c *Client) SearchAnalyticsByCountry(ctx context.Context, r Range) ([]map[string]any, error) {
	return c.SearchAnalytics(ctx, "country", r)
}

// InspectURL returns the index status of one URL of the property (siteURL empty = configured).
func (c *Client) InspectURL(ctx context.Context, url, siteURL string) (map[string]any, error) {
	site, err := c.site(siteURL)
	if err != nil {
		return nil, err
	}
	return c.send(ctx, http.MethodPost, "/v1/urlInspection/index:inspect", map[string]any{"inspectionUrl": url, "siteUrl": site})
}

func (c *Client) sitemapsPath(siteURL string) (string, error) {
	site, err := c.site(siteURL)
	return "/webmasters/v3/sites/" + encode(site) + "/sitemaps", err
}

// Sitemaps lists the property's sitemaps.
func (c *Client) Sitemaps(ctx context.Context, siteURL string) ([]map[string]any, error) {
	path, err := c.sitemapsPath(siteURL)
	if err != nil {
		return nil, err
	}
	data, err := c.send(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	return list(data, "sitemap"), nil
}

// SubmitSitemap submits a sitemap to the property.
func (c *Client) SubmitSitemap(ctx context.Context, sitemapURL, siteURL string) error {
	path, err := c.sitemapsPath(siteURL)
	if err != nil {
		return err
	}
	_, err = c.send(ctx, http.MethodPut, path+"/"+encode(sitemapURL), nil)
	return err
}

// DeleteSitemap removes a sitemap from the property.
func (c *Client) DeleteSitemap(ctx context.Context, sitemapURL, siteURL string) error {
	path, err := c.sitemapsPath(siteURL)
	if err != nil {
		return err
	}
	_, err = c.send(ctx, http.MethodDelete, path+"/"+encode(sitemapURL), nil)
	return err
}
