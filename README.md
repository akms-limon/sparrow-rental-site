# Sparrow rental site

## Prepared home page
Copy `conf/app.conf.example` to `conf/app.conf` and fill in the existing configuration values. Run commands from the project root with Go 1.26.2.

```sh
go run ./cmd/prepare-home
go run .
```

The preparation command downloads the configured CDN home JSON, replaces property block contents with named Go template actions, preserves other JSON fields, and atomically writes `data/home.json`. To prepare from an original local export instead:

```sh
go run ./cmd/prepare-home -input /path/to/original/home.json
```

The included prepared file was derived from the supplied original home JSON. Regenerate it when CDN design changes. `/` and `/home` read this file per request, fetch property data through existing services and render the prepared body directly. Missing local files produce an error rather than falling back to CDN. Header, footer, other pages and existing cache/singleflight behavior are unchanged. Other CDN pages with property components retain the legacy DOM replacement path. No new cache is introduced. Deploy the data, views, static and configuration directories alongside the executable, and run from the application root. Treat the CDN template source as trusted.

```sh
go test ./...
```
