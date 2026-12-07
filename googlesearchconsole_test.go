package googlesearchconsole_test

import (
	"errors"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-google-search-console"
)

func gsc(site string) *googlesearchconsole.Client {
	cfg := googlesearchconsole.DefaultConfig()
	cfg.AccessToken, cfg.SiteURL = "ya29", site
	return googlesearchconsole.WithConfig(cfg)
}

func TestQueriesAndSitemaps(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{googlesearchconsole.New()}})
	http := httpclienttest.New(client).
		Respond("*/searchAnalytics/*", httpclienttest.JSON(map[string]any{"rows": []any{map[string]any{"keys": []string{"laravel"}, "clicks": 10}}})).
		Respond("*/sitemaps", httpclienttest.JSON(map[string]any{"sitemap": []any{map[string]any{"path": "https://acme.com/sitemap.xml"}}})).
		Respond("*", httpclienttest.JSON(map[string]any{}))
	ctx := client.Context()
	c := gsc("https://acme.com/")

	rows, err := c.SearchAnalyticsByQuery(ctx, googlesearchconsole.Range{StartDate: "2026-11-01", EndDate: "2026-11-28", Limit: 10})
	if err != nil || len(rows) != 1 || rows[0]["clicks"] != float64(10) {
		t.Fatalf("rows = %v, %v", rows, err)
	}
	if maps, err := c.Sitemaps(ctx, ""); err != nil || len(maps) != 1 {
		t.Errorf("sitemaps = %v, %v", maps, err)
	}
	if err := c.SubmitSitemap(ctx, "https://acme.com/sitemap.xml", "sc-domain:acme.com"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SearchAnalyticsByPage(ctx, googlesearchconsole.Range{}); err != nil {
		t.Fatal(err)
	}

	sent := http.Sent()
	if sent[0].URL != "https://searchconsole.googleapis.com/webmasters/v3/sites/https%3A%2F%2Facme.com%2F/searchAnalytics/query" ||
		!sent[0].HasHeader("Authorization", "Bearer ya29") {
		t.Errorf("sent[0] = %s %v", sent[0].URL, sent[0].Header)
	}
	body, _ := sent[0].JSON[map[string]any]()
	if !reflect.DeepEqual(body, map[string]any{"dimensions": []any{"query"}, "endDate": "2026-11-28", "rowLimit": float64(10), "startDate": "2026-11-01"}) {
		t.Errorf("body = %v", body)
	}
	if sent[2].Method != "PUT" || sent[2].URL != "https://searchconsole.googleapis.com/webmasters/v3/sites/sc-domain%3Aacme.com/sitemaps/https%3A%2F%2Facme.com%2Fsitemap.xml" {
		t.Errorf("sent[2] = %s %s", sent[2].Method, sent[2].URL)
	}
	defaults, _ := sent[3].JSON[map[string]any]()
	if start, _ := defaults["startDate"].(string); len(start) != 10 || defaults["rowLimit"] != float64(100) {
		t.Errorf("defaults = %v", defaults)
	}
}

func TestErrors(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{})
	httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]any{
		"error": map[string]any{"code": 403, "message": "User does not have sufficient permission"}}).WithStatus(403))
	ctx := client.Context()

	if _, err := gsc("").Sitemaps(ctx, ""); !errors.Is(err, googlesearchconsole.ErrMissingSiteURL) {
		t.Errorf("err = %v", err)
	}
	_, err := gsc("https://acme.com/").InspectURL(ctx, "https://acme.com/a", "")
	var api *googlesearchconsole.APIError
	if !errors.As(err, &api) || api.Status != 403 || api.Message != "User does not have sufficient permission" {
		t.Errorf("err = %v", err)
	}
}
