# Sparrow rental site

## Prepared home page
Copy `conf/app.conf.example` to `conf/app.conf` and fill in the existing configuration values. Run commands from the project root with Go 1.26.2.

```sh
go run .
```

Every application startup downloads the configured CDN home JSON, replaces property block contents with named Go template actions, preserves other JSON fields, and atomically writes `data/home.json`. The server starts only after preparation succeeds. If refresh fails, startup fails and the previous file is preserved. No periodic refresh occurs. The manual preparation command remains available: `go run ./cmd/prepare-home`. To prepare from an original local export instead:

```sh
go run ./cmd/prepare-home -input /path/to/original/home.json
```

The included prepared file was derived from the supplied original home JSON. Restart the application to refresh it when CDN design changes. `/` and `/home` read this file per request, fetch property data through existing services and render the prepared body directly. Missing local files produce an error rather than falling back to CDN. Header, footer and all non-home pages are fetched from the configured CDN using the existing JSON cache and singleflight. Only the prepared home JSON is read locally. Other CDN pages with property components retain the legacy DOM replacement path. No new cache is introduced. Deploy the data, views, static and configuration directories alongside the executable, and run from the application root. Treat the CDN template source as trusted.

```sh
go test ./...
```

### Dynamic property sections
Every valid property block receives a slug from the 12-entry pool in `services/location_pool.go`, in component order. The pool wraps for additional blocks. No keyword lookup or CDN location slug is required. Property requests share the existing JSON cache and are limited to four concurrent section loads across requests. At startup, local property images are discovered in `static/img/property-slider`; each rendered card receives a random image from that pool. Restart to discover newly added images. Missing image files cause a startup error. These images are demo placeholders, not verified property photographs.

### Property API response cache

Property requests use a separate in-memory JSON cache with a fixed 30-minute TTL from insertion, lazy expiration, and existing singleflight request coalescing. The key includes the request URL (including query parameters) and optional Origin. HTTP failures and invalid JSON are not cached. The cache holds at most 256 entries and 64 MiB of response payloads; oldest entries are evicted as needed. No Redis or background worker is used. Restart clears the cache. Page/header/footer caching and startup home preparation are unchanged. Images are still selected during rendering.

### Home content preservation
Startup preprocessing replaces only property block inner HTML using tokenizer byte offsets. Other decoded HTML and JSON values are preserved; JSON formatting may differ. Runtime renders only property templates. The page title uses CDN page metadata with the header site name as fallback.

### Browse and property details
`/refine?search=San+Francisco` uses the supported local slug pool and existing cached listing API. Filters use existing API parameters; pagination uses NextCursor. `/property/:name/:id` resolves an item through paginated USA listings until a dedicated detail endpoint is available. Only fields present in the listing response are displayed; local gallery images are illustrative. Date availability and server-side sorting are not implemented. Home search buttons and Enter navigate to refine. Existing CDN header/footer and theme CSS are reused.
