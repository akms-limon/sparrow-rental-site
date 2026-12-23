# Sparrow rental site

## Prepared home page
Copy `conf/app.conf.example` to `conf/app.conf` and fill in the existing configuration values. Run commands from the project root with Go 1.26.2.

```sh
go run .
```

Every application startup downloads the configured CDN home JSON, replaces property block contents with named Go template actions, preserves other JSON fields, and atomically writes `data/home.json`. The server starts only after preparation succeeds, even when offline_mode is enabled (which still controls other pages and header/footer). If refresh fails, startup fails and the previous file is preserved. No periodic refresh occurs. The manual preparation command remains available: `go run ./cmd/prepare-home`. To prepare from an original local export instead:

```sh
go run ./cmd/prepare-home -input /path/to/original/home.json
```

The included prepared file was derived from the supplied original home JSON. Restart the application to refresh it when CDN design changes. `/` and `/home` read this file per request, fetch property data through existing services and render the prepared body directly. Missing local files produce an error rather than falling back to CDN. Header, footer, other pages and existing cache/singleflight behavior are unchanged. Other CDN pages with property components retain the legacy DOM replacement path. No new cache is introduced. Deploy the data, views, static and configuration directories alongside the executable, and run from the application root. Treat the CDN template source as trusted.

```sh
go test ./...
```
