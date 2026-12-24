# Sparrow Rental Site

A Go/Beego-powered rental-property discovery website that renders CDN-managed pages and enriches property sections with listings from a separately deployed Property API.

## Getting started

### 1. Clone the repository

```bash
git clone https://github.com/akms-limon/sparrow-rental-site.git
cd sparrow-rental-site
```

### 2. Install dependencies

Install Go (the repository specifies Go 1.26.2) and Git before proceeding.

```bash
go mod download
```

### 3. Copy the configuration template

```bash
cp conf/app.conf.example conf/app.conf
```

### 4. Configure the application

Open your local `conf/app.conf` and supply the appropriate configuration values for your environment. Obtain the required CDN settings from the project maintainer.

The tracked `conf/app.conf.example` is the configuration template. The actual `conf/app.conf` is environment-specific and excluded by `.gitignore`. Do not commit it or publish its contents.

### 5. Run the application

```bash
go run .
```

Open `http://localhost:8080/`. Run commands from the repository root. Startup requires access to the configured CDN and the bundled local property images; live listings also require a reachable Property API.

### 6. Live website

- **Website:** https://sparrow-rental-site.onrender.com/
- **Public Property API:** https://limon-property-api.onrender.com

> **Project status:** Demo/integration project. Listings and images are not guaranteed to represent real-time availability or verified property photos. Documentation reflects the supplied repository snapshot (23 December 2026).

## Table of contents

1. [Getting started](#getting-started)
2. [Overview](#overview)
3. [Technology stack](#technology-stack)
4. [Architecture and request lifecycle](#architecture-and-request-lifecycle)
5. [Project structure](#project-structure)
6. [Features](#features)
7. [Configuration reference](#configuration-reference)
8. [Run, test, and build](#run-test-and-build)
9. [Routes and page rendering](#routes-and-page-rendering)
10. [CDN home-page preprocessing](#cdn-home-page-preprocessing)
11. [Property API integration](#property-api-integration)
12. [Location mapping](#location-mapping)
13. [Partner support](#partner-support)
14. [Property cards and images](#property-cards-and-images)
15. [Caching and performance](#caching-and-performance)
16. [Error handling](#error-handling)
17. [Deployment](#deployment)
18. [Limitations and next steps](#limitations-and-next-steps)
19. [Troubleshooting](#troubleshooting)

## Overview

Sparrow Rental Site combines two sources of content:

- **CDN page JSON:** page layout, HTML, CSS/JS references, metadata, header, footer, and configurable property blocks.
- **Custom Property API:** location-specific property listings, metadata, amenities, prices, and partner identifiers. The API is a separate Go service backed by PostgreSQL; this website does **not** connect directly to its database.

The Go application renders server-side templates. The home page is preprocessed from CDN JSON at startup, while property cards are populated dynamically at request time. Other pages use the CDN page-loading and DOM replacement flow.

## Technology stack

| Layer | Technology | Purpose |
| --- | --- | --- |
| Server | Go (repository README specifies Go 1.26.2) | Application runtime |
| Web framework | Beego v2 | HTTP routing, configuration, templates, static files |
| Rendering | Go `html/template`, Beego templates | HTML generation and reusable property components |
| HTML parsing | `goquery` | Dynamic replacement of property sections on non-home pages |
| Data | JSON over HTTP | CDN pages and Property API responses |
| Caching | In-process Go caches, singleflight | Request reuse and coalescing |
| Frontend | HTML, CSS, JavaScript | Cards, sliders, navigation, favorites, smooth scrolling |
| External data storage | PostgreSQL (in the separate Property API) | Listings and location hierarchy |
| Deployment | Render | Hosted web service and separately hosted API |

## Architecture and request lifecycle

```text
                       Browser
                          |
                          v
                 Sparrow Rental Site
                       (Beego)
                          |
                   PageController
                          |
                      PageService
                    /      |      \
                   /       |       \
         CDN header/footer |    Property TilesService
                           |             |
                   Page JSON/HTML        PropertyService
                   (home: local)             |
                           |          JSON response cache
                           |             |
                           |        Property API (Render)
                           |             |
                           |        PostgreSQL (API-side)
                           v             v
                        HTML templates + property cards
                                   |
                                   v
                             Browser response
```

**Application startup:**

1. Read `conf/app.conf` and validate required configuration.
2. Download the home JSON from the configured CDN.
3. Replace property-block inner markup with named Go template actions and atomically save `data/home.json`.
4. Initialize HTTP clients, caches, property services, local image pool, and templates.
5. Register routes and static assets, then start Beego.

**Page request:**

1. Route the incoming path through `PageController`.
2. Load the page, header, and footer (concurrently in `PageService`).
3. For `/` or `/home`, read the prepared `data/home.json`; for other pages, fetch CDN JSON.
4. Resolve property blocks to configured location slugs and request property data.
5. Render reusable cards and the final page template.

## Project structure

```text
sparrow-rental-site/
├── main.go                       # Application entry point
├── go.mod / go.sum                # Go module and dependencies
├── conf/
│   └── app.conf.example          # Configuration template
├── config/
│   └── config.go                 # Config parsing and validation
├── controllers/
│   └── page.go                   # Page controller and HTTP errors
├── routers/
│   └── router.go                 # Catch-all GET route
├── server/
│   └── server.go                 # Startup, dependencies, routing
├── cache/
│   └── cache.go                  # JSON cache implementation
├── cmd/
│   └── prepare-home/main.go      # Manual home preparation CLI
├── internal/preprocess/
│   ├── file.go                   # Fetch and atomic output
│   └── home.go                   # Property-block template rewriting
├── services/
│   ├── json_service.go           # Remote JSON loading
│   ├── page_service.go           # Page/header/footer orchestration
│   ├── location_service.go       # Location-related service logic
│   ├── location_pool.go          # 12 configured USA location slugs
│   ├── property_service.go       # Property API integration
│   ├── property_image.go         # Property image handling
│   └── tiles_service.go          # Property block/card rendering
├── models/                       # Page, location, property, tile models
├── utils/                        # URL, HTML, property and image helpers
├── data/
│   ├── home.json                 # Prepared home JSON
│   ├── header.json               # Bundled JSON reference
│   └── footer.json               # Bundled JSON reference
├── views/
│   ├── index.tpl                 # Main page shell
│   ├── 404.tpl                   # Not-found page
│   └── components/
│       ├── property-card.tpl     # Individual property card
│       └── property-tiles.tpl    # Property grid/section
└── static/
    ├── css/property-tiles.css
    ├── js/
    │   ├── favourites.js
    │   ├── property-navigation.js
    │   ├── property-slider.js
    │   └── smooth-scroll.js
    └── img/
        ├── partners-logo/       # Booking, Vrbo, Expedia logos
        └── property-slider/      # Local demo property images
```

The repository also contains Go unit tests for caching, preprocessing, location pooling, and property-image utilities.

## Features

- CDN-driven pages with reusable site header and footer.
- Server-side page rendering with Beego templates.
- Home page prepared from CDN JSON at each application startup.
- Dynamic property sections powered by a separate Property API.
- USA location hierarchy (country, state, city, neighborhood).
- Property cards showing listing metadata such as name, price, type, amenities, ratings, and location when provided.
- Partner branding for Booking.com, Vrbo, and Expedia.
- Local demo image pool and browser-side property sliders.
- Frontend scripts for favorites, navigation, and smooth scrolling.
- In-memory response caching, singleflight, and bounded property-section concurrency.
- Explicit 404 and upstream-error handling.

> Some UI features are presentation/demo behaviors; this repository is not a booking engine, payment processor, or live inventory confirmation service.

## Configuration reference

| Key | Required by config loader | Meaning |
| --- | --- | --- |
| `appname` | Beego application setting | Application name |
| `httpport` | Beego application setting | Local listening port |
| `runmode` | Beego application setting | Development/production mode |
| `base_url` | Yes | CDN preview root; application appends site identifier |
| `origin_url` | Yes | Site hostname; first hostname segment identifies CDN site |
| `property_api_base_url` | Optional in loader, needed for live listings | Property API origin |
| `travel_api_origin` | Optional | Origin header for property API requests, if needed |
| `image_base_url` | Optional | Base for image URL construction where applicable |

Keep environment-specific values in the ignored local configuration file. The public Property API currently does not require an `x-api-key` header.

## Run, test, and build

From the repository root:

```bash
# Start locally (prepares the home page first)
go run .

# Run unit tests
go test ./...

# Build a binary
go build -o sparrow-rental-site .

# Run the binary
./sparrow-rental-site
```

Open `http://localhost:8080/` (or the port in your configuration).

To refresh the prepared home page manually:

```bash
go run ./cmd/prepare-home
```

To prepare from an exported local JSON file:

```bash
go run ./cmd/prepare-home -input /path/to/original/home.json
```

Always run from the project root because template, static, data, and configuration paths are relative.

## Routes and page rendering

| Route | Behavior |
| --- | --- |
| `GET /` | Home page from prepared local JSON |
| `GET /home` | Same home-page preparation/rendering path |
| `GET /<page>` | Load corresponding CDN JSON and render page |
| `GET /static/...` | Serve local static assets |
| Unknown page | Render custom 404 template |

`/header` and `/footer` are not directly exposed as pages. The catch-all controller rejects reserved/static paths rather than treating them as CDN pages.

A typical CDN page JSON contains `head` metadata (including CSS/JS file references) and `body.content` HTML. The page shell combines that data with shared header/footer content. The CDN source must be trusted because HTML is rendered into the site.

## CDN home-page preprocessing

The homepage is intentionally handled differently from ordinary CDN pages:

- At **every startup**, fetch the CDN `home.json`.
- Locate property blocks and replace their **inner HTML** with Go template actions.
- Preserve other page HTML and JSON fields; JSON whitespace/formatting may change.
- Write the prepared result atomically to `data/home.json`.
- Fail startup if the refresh fails, preserving the previously written file.
- Read the prepared file on every home request; there is no automatic periodic refresh.

Restart the server to pick up changes to the CDN home design. A local prepared file does not silently replace a failed startup fetch. Non-home pages retain the older dynamic DOM-replacement approach.

## Property API integration

**Base:** `https://limon-property-api.onrender.com`

**Endpoint:**

```http
GET /v1/category/details/:location?items=1
```

Locations use colon-separated slugs, for example:

```bash
curl -s 'https://limon-property-api.onrender.com/v1/category/details/usa:california:san-francisco?items=1' | jq '{GeoInfo, Result: {Count: .Result.Count, Items: .Result.Items}}'
```

The site converts slash-style location paths to colon-separated API paths when necessary. The supplied `PropertyService` sets `items=1` and requests listings; it does **not** currently pass all available API filters through the page UI.

### Expected response shape

```json
{
  "GeoInfo": {
    "LocationSlug": "usa/california/san-francisco",
    "Breadcrumbs": [
      {"Name": "USA", "Slug": "usa", "Type": "country"},
      {"Name": "California", "Slug": "usa/california", "Type": "state"},
      {"Name": "San Francisco", "Slug": "usa/california/san-francisco", "Type": "city"}
    ]
  },
  "Result": {
    "Count": 1,
    "Items": [
      {
        "ID": "BC-10001",
        "GeoInfo": {"City": "San Francisco", "Categories": []},
        "Property": {
          "PropertyName": "Example Property",
          "PropertySlug": "example-property",
          "CachePrice": 150,
          "PropertyType": "Apartment",
          "Amenities": {},
          "Counts": {"Bedroom": 2, "Bathroom": 1}
        },
        "Partner": {"ID": "10001"}
      }
    ]
  }
}
```

*The JSON above illustrates the data contract; it is not a claim about a currently stored property or count.*

The property loader merges `Result.Items` with any `Result.Sections[*].Items`, skips missing IDs, deduplicates by property ID, and excludes activity-type records. A missing `Published` field does not automatically invalidate a listing. Additional validation occurs before rendering.

### API-supported filters (for direct API consumers)

| Parameter | Example | Notes |
| --- | --- | --- |
| `items` | `1` | `1` includes listings; `0` metadata/count only |
| `limit` | `20` | API default 20; supported 1–100 |
| `cursor` | `<cursor>` | Cursor pagination |
| `pet_friendly` | `true` | Pet-friendly listings |
| `eco_friendly` | `true` | Eco-friendly listings |
| `guests` | `2` | Occupancy filter |
| `min_price` | `100` | Minimum price |
| `max_price` | `250` | Maximum price |
| `amenities` | `10,27` | Comma-separated amenity IDs |
| `property_type` | `1-2-4-5` | Dash-separated type IDs |

Example direct API request:

```bash
curl -G 'https://limon-property-api.onrender.com/v1/category/details/usa:california:san-francisco' \
  --data-urlencode 'items=1' \
  --data-urlencode 'limit=20' \
  --data-urlencode 'pet_friendly=true' \
  --data-urlencode 'eco_friendly=true' \
  --data-urlencode 'guests=2' \
  --data-urlencode 'min_price=100' \
  --data-urlencode 'max_price=250' \
  --data-urlencode 'amenities=10,27' \
  --data-urlencode 'property_type=1-2-4-5'
```

These are **API capabilities**, not a statement that the site already has complete filtering controls, cursor infinite scroll, or search-refinement UI.

## Location mapping

The homepage assigns each valid property component a location from a fixed 12-entry pool in `services/location_pool.go`, using the component index. If there are more components than entries, the pool wraps around. This implementation does not perform a keyword-to-slug lookup.

| Level | Supported example slugs |
| --- | --- |
| Country | `usa` |
| State | `usa:california`, `usa:florida` |
| City | `usa:california:san-francisco`, `usa:california:los-angeles`, `usa:florida:destin` |
| Neighborhood | `usa:california:san-francisco:fisherman-s-wharf`, `usa:california:san-francisco:union-square`, `usa:california:los-angeles:hollywood`, `usa:california:los-angeles:venice`, `usa:florida:destin:crystal-beach`, `usa:florida:destin:holiday-isle` |

The separate API is responsible for retrieving listings associated with a selected location and its applicable hierarchy. Each property may include its own geographical categories/breadcrumbs.

## Partner support

The site recognizes provider identity from the property `ID` prefix:

| Prefix | Provider | Example |
| --- | --- | --- |
| `BC-` | Booking.com | `BC-10001` |
| `HA-` | Vrbo | `HA-10002` |
| `EP-` | Expedia | `EP-10003` |

Partner logo assets are available under `static/img/partners-logo/`. The provider prefix is a display/integration convention; partner redirect behavior depends on the listing data and application templates. Adding a new provider requires corresponding mapping, branding, and valid provider data.

## Property cards and images

`views/components/property-card.tpl` and `property-tiles.tpl` are the reusable property UI components. Supporting files include:

- `static/css/property-tiles.css` for card presentation.
- `static/js/property-slider.js` for image interactions.
- `static/js/favourites.js` for favorite UI behavior.
- `static/js/property-navigation.js` for property links/navigation.
- `static/js/smooth-scroll.js` for scrolling behavior.

At startup, the application discovers images in `static/img/property-slider/`. Each rendered card receives an image selected from that local pool. The included `slide-*.jpg` files are **demo placeholders**, not verified images of the API properties. Add files and restart the server to refresh the discovered image set. If required local images are missing, startup fails.

## Caching and performance

The project uses **two in-process caching paths**:

1. **Page/header/footer JSON:** existing shared JSON cache and singleflight request coalescing.
2. **Property API JSON:** separate cache with a fixed **30-minute TTL** from insertion, lazy expiry, maximum **256 entries**, and maximum **64 MiB** response payload capacity. Entries are evicted when limits are reached.

Cache keys account for request URL (including query string) and optional Origin. HTTP errors and invalid JSON are not cached. A process restart clears the caches; no Redis or background cache worker is required.

Property section loads are limited to **four concurrent operations** using a semaphore. The server HTTP client has a **15-second timeout**. Home-page preprocessing occurs at startup rather than on every page request.

## Error handling

- Invalid/missing page: custom `404.tpl` and HTTP 404.
- Upstream page-loading failure: HTTP 502 (`Unable to load page`).
- Upstream timeout: HTTP 504.
- Missing required configuration: startup error.
- Failed CDN home refresh: startup error; previous local prepared file remains intact.
- Missing local property image pool or failed template initialization: startup error.
- Property API failures should be investigated in server logs; card-section behavior is governed by `TilesService`.

## Deployment

The project is deployed as a Render web service:

**Production site:** https://sparrow-rental-site.onrender.com/

Typical deployment steps:

1. Push source to the connected Git repository.
2. Configure the Render service to use the Go runtime/build process.
3. Build with `go build -o sparrow-rental-site .`.
4. Start with `./sparrow-rental-site` from the project root.
5. Supply a production `conf/app.conf` or a secure deployment-time configuration mechanism.
6. Ensure `data/`, `views/`, `static/`, and `conf/` are included in the deployment.
7. Ensure the service can reach the CDN and Property API before startup.
8. Set the port as required by the hosting environment; the current config uses `httpport = 8080`.

**Important:** Render service-specific build/start commands, port wiring, and secret injection should be verified against the actual Render dashboard. The supplied repository does not include a `render.yaml` manifest. Startup downloads and rewrites `data/home.json`, so the application working directory must be writable.

## Limitations and next steps

The following are known boundaries or potential future enhancements, **not claims of completed functionality**:

- Replace fixed homepage location rotation with configurable per-block location mapping.
- Build a complete search/refine page with interactive filters.
- Add loading skeletons and error/empty states for search results.
- Implement cursor-based infinite/lazy loading in the site (the API already supports cursors).
- Improve property detail-page design and data mapping.
- Replace random demo images with verified per-property imagery.
- Add end-to-end browser tests and monitoring.
- Consider distributed caching only if scaling needs justify it.
- Add booking/availability integration only after establishing provider-specific agreements and APIs.

## Troubleshooting

**`bee: command not found`**  
The Beego CLI is not necessary for this project. Use `go run .`.

**`conf/app.conf` missing or required key missing**  
Copy `conf/app.conf.example`, then configure `base_url` and `origin_url` and the API base URL.

**Server fails before listening**  
Check CDN reachability, home preprocessing errors, local property images, and template files. Startup intentionally stops on preparation failures.

**No property cards appear**  
Test the Property API directly with `curl`, confirm the location slug exists, inspect `Result.Items`, and check server logs. Also check filtering/deduplication and activity-type exclusions.

**Images are repeated or do not match listings**  
Expected with the current local placeholder image pool. They are not provider-verified images.

**Port already in use**  
Stop the other process or change `httpport` in `conf/app.conf`.

**New CDN design not visible**  
Restart the application to re-prepare `data/home.json`. Other page JSON may still be affected by in-memory caching.

---

**Sparrow Rental Site** — a server-rendered rental-property discovery demo integrating CDN-managed pages, a custom Go Property API, and multiple listing-provider brands.
