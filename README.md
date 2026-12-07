![Laravel Go Google Search Console](banners/laravel-go-google-search-console.png)

# Laravel Go Google Search Console

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-google-search-console?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-google-search-console/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-google-search-console/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-google-search-console/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-google-search-console?style=flat-square)](LICENSE.md)

[Google Search Console](https://developers.google.com/webmaster-tools) API client for [Laravel for Go](https://go.laravel.com): search analytics by query, page and country, URL inspection, and listing, submitting and deleting sitemaps.

Go port of [jeffersongoncalves/laravel-google-search-console](https://github.com/jeffersongoncalves/laravel-google-search-console).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-google-search-console
```

```go
import googlesearchconsole "github.com/jeffersongoncalves/laravel-go-google-search-console"

laravel.Options{
	Packages: []laravel.Package{googlesearchconsole.New()},
}
```

| Env | Default | |
|---|---|---|
| `GOOGLE_SEARCH_CONSOLE_ACCESS_TOKEN` | | OAuth access token with the `webmasters` scope |
| `GOOGLE_SEARCH_CONSOLE_SITE_URL` | | Default property: `https://example.com/` or `sc-domain:example.com` |
| `GOOGLE_SEARCH_CONSOLE_TIMEOUT` | `8` | Seconds |

## Usage

```go
gsc := googlesearchconsole.From(ctx)

rows, err := gsc.SearchAnalyticsByQuery(ctx, googlesearchconsole.Range{
	StartDate: "2026-11-01", EndDate: "2026-11-28", Limit: 10,
}) // empty dates: the 28 days ending 3 days ago; rows have keys, clicks, impressions, ctr, position
gsc.SearchAnalyticsByPage(ctx, googlesearchconsole.Range{})
gsc.SearchAnalyticsByCountry(ctx, googlesearchconsole.Range{SiteURL: "sc-domain:example.com"})
gsc.SearchAnalytics(ctx, "device", googlesearchconsole.Range{})

gsc.InspectURL(ctx, "https://example.com/pricing", "")
gsc.Sitemaps(ctx, "")
gsc.SubmitSitemap(ctx, "https://example.com/sitemap.xml", "")
gsc.DeleteSitemap(ctx, "https://example.com/old.xml", "")
```

An empty site URL means the configured one. Errors come back as `error`: `ErrMissingSiteURL` (nothing sent), `*APIError` with Google's message, status and body, or the HTTP error. `googlesearchconsole.WithConfig(cfg)` builds a client without the env.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
