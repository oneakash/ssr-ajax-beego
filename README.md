# RBO Feature Destination Slider & AJAX Property Tiles (`rbo-feature-slider`)

A Beego (MVC) web application modeled after the Rent By Owner home feature section (`#js-feature-area`). It pairs server-side rendered (SSR) destination hero content and slides (for SEO-friendly first paint) with a secured JSON API that fetches live property listings asynchronously and renders up to four property tiles per destination.

## Architecture & Key Features

* **Hybrid SSR + AJAX Rendering**
  * `GET /` renders the feature hero section, destination slides, slider controls, tile placeholder, and a second SSR-only **Popular Destinations** section via Go templates (`views/index.tpl`).
  * Changing the active destination slide (and on initial page load) updates hero metadata and fetches property tiles via AJAX from `GET /api/v1/destination-properties/:location`.
* **Destination Seed Data & Initial Ordering**
  * Destination entries are loaded from `static/location_destinations.json` and shuffled on initial load so visitors experience varied destination ordering across visits.
* **Secured JSON API & Concurrency**
  * `GET /api/v1/destination-properties/:location` validates the `X-Api-Key` header using constant-time comparison and requires a non-empty `:location` route parameter.
  * Upstream TravelAPI calls run inside a goroutine with channel result collection, `context.WithTimeout` / HTTP client timeouts, and structured JSON error responses (`400`, `401`, `502`, `504`) without panicking.
* **Client Caching, Debouncing & Image Formatting**
  * Rapid slide changes are debounced (`250ms`) with in-flight request cancellation (`AbortController`) and per-destination client-side caching.
  * Image URLs are constructed consistently using the configured image service base URL and target dimensions (e.g., `1920x775` for hero slides and `400x260` for property tiles), with local static asset normalization and safe fallback handling.
* **Responsive Layout & Shared ES6 Slider**
  * A reusable vanilla ES6 `createSlider` utility (`static/js/slider.js`) powers slider navigation, indicator dots, touch/drag support, wrap-around sliding, and slide-change callbacks.
  * Desktop renders a 4-column row of up to 4 property tiles per location; mobile viewports (`<= 768px`) stack the 4 tiles cleanly with responsive hero typography.

## Project Structure

```text
rbo-feature-slider/
├── conf/
│   └── app.conf                  # Application & TravelAPI configuration (placeholders/env)
├── config/                       # Configuration helpers & defaults
├── controllers/
│   ├── default.go                # MainController (SSR page route GET /)
│   ├── api.go                    # APIController (GET /api/v1/destination-properties/:location)
│   └── api_test.go               # Unit tests for GetDestinationProperties
├── middleware/
│   ├── image_service.go          # Image URL formatting & request context middleware
│   └── image_service_test.go     # Unit tests for BuildListingImageURL
├── models/
│   └── dto.go                    # Seed, Destination, Upstream & API response DTOs
├── routers/
│   └── router.go                 # Beego route registrations
├── services/
│   └── travel_client.go          # Async TravelAPI client (goroutines, channels, timeouts)
├── static/
│   ├── css/feature.css           # Hero, 4-tile desktop grid, and mobile styles
│   ├── js/
│   │   ├── app.js                # Hero sync, debounced AJAX fetch, cache & 4-tile renderer
│   │   └── slider.js             # Reusable ES6 createSlider module
│   └── location_destinations.json
├── views/
│   └── index.tpl                 # Go HTML template (SSR hero, slider & Popular Destinations)
├── main.go                       # Template helpers, middleware filter & Beego startup
└── go.mod
```

## Configuration (`conf/app.conf`)

Configure the application via `conf/app.conf` or environment variables—**never commit real API keys or private/upstream URLs to source control or documentation**:

```ini
appname = rbo-feature-slider
httpport = 8080
runmode = dev

# API authentication key required for /api/v1/destination-properties/:location
api_key = REPLACE_WITH_YOUR_API_KEY

# TravelAPI & Image Service settings (use placeholder/environment values in docs)
TravelAPI::BaseURL = [https://example-travel-api.invalid](https://example-travel-api.invalid)
TravelAPI::Origin = example.invalid
TravelAPI::TimeoutSeconds = 8

API::image_service_url = [https://example-image-service.invalid](https://example-image-service.invalid)
```

## Running Locally

1. **Install dependencies**
   ```bash
   go mod tidy
   ```
2. **Set configuration values** in `conf/app.conf` (or export environment variables as configured in `config/`).
3. **Start the server**
   * Using Go directly:
     ```bash
     go run .
     ```
   * Or using the Beego CLI watcher:
     ```bash
     bee run
     ```
4. **Open in browser:** Visit `http://localhost:8080`.

## Running Tests

Execute the Go unit test suite from the project root:

```bash
go test -v ./middleware ./controllers
```

## Design Trade-Offs & Notes

* **Wrap-Around Navigation:** `createSlider` uses wrap-around (`wrap: true`) so users can cycle continuously through featured destinations without hitting a dead end.
* **SSR vs. AJAX Boundary:** Hero copy, destination slides, and the Popular Destinations block render server-side for immediate first paint and crawlability, while property tiles load via AJAX so changing destinations updates inventory smoothly without full page reloads.
* **Bounded Tile Count:** Each location renders at most `4` property tiles to keep the desktop row balanced and mobile scrolling focused.