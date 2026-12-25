# Architecture — bajkom-go application

This file is the single source of truth for the application architecture. It is written for
**other agents** to execute. It contains the architecture, conventions, module specs, and a
phased build plan with disjoint write scopes so multiple agents can work in parallel.

Do NOT implement anything in this file. Each agent reads only the section(s) assigned to it
and the "Global conventions" section.

---

## 0. Goals

Build a Clean layered Go application that:

- Uses **Echo** for HTTP, **google wire** for DI, **S3 + local storage** for media,
  **MongoDB** for persistence, **Keycloak** for auth, **Prometheus + Grafana** for
  metrics/alerts.
- Communicates in-process through the custom Echo context (no message broker, no NATS).
- Includes an **`internal/auth`** module (Keycloak) with role/permission enforcement.
- Includes the modules: auth, events, media, route, search, user, notifications, weather.
- Extracts reusable code into `pkg/`, shared cross-module code into `shared/`, and
  infrastructure into `infra/`.

---

## 1. Directory structure

```
bajkom-go/
├── cmd/
│   └── bajkomd/                     # composition root
│       ├── main.go
│       ├── wire.go                  # wireinject
│       ├── wire_gen.go              # generated (do not hand-edit)
│       ├── providers.go             # provider funcs (storage, weather, auth, push, ...)
│       └── context.go               # rich per-request context + factory
├── infra/
│   ├── config/
│   │   ├── config.go
│   │   └── env.go
│   ├── database/
│   │   ├── db.go                    # DB handle / interface
│   │   └── mongo.go                 # mongo connect + database name
│   ├── platform/
│   │   ├── http_server.go           # echo server + router + middleware
│   │   ├── logger.go                # slog
│   │   ├── custom_context.go        # base Context + Base + SetClaims + middleware
│   │   └── metrics.go               # prometheus registry + /metrics + request metrics
│   └── auth/
│       └── keycloak.go              # keycloak verifier + RequirePermission middleware
├── internal/
│   ├── auth/                        # keycloak-backed auth module
│   ├── events/
│   ├── media/
│   ├── notifications/
│   ├── route/
│   ├── search/
│   ├── user/
│   └── weather/
├── pkg/
│   ├── filesystem/                  # reusable local FS helpers
│   ├── geo/                         # pure geo helpers
│   ├── gpxutils/                    # parse + preview render
│   └── pagination/                  # pagination helpers
├── shared/
│   ├── apierror.go                  # API error model + generic constructors
│   ├── auth.go                      # Claims, Permission constants, HasPermission
│   ├── context.go                   # AppContextKey + generic FromContext[T]
│   ├── eventchange.go               # ChangeType + Event (in-process fan-out payload)
│   ├── sport.go                     # SportType
│   └── weather.go                   # Forecast
├── keycloak/
│   └── realm-export.json            # realm + client + roles/permissions
├── monitoring/
│   ├── prometheus.yml
│   ├── alert.rules.yml
│   └── grafana/
│       ├── provisioning/...         # datasource + dashboards
│       └── dashboards/bajkom.json
├── Dockerfile
├── docker-compose.yml               # mongo + minio + keycloak + prometheus + grafana + app
├── .dockerignore
├── .env.example
└── go.mod / go.sum
```

---

## 2. Global conventions (read this first)

### 2.1 Layering and import direction (CRITICAL — avoids import cycles)

- `pkg/*`            → self-contained, reusable libraries. MUST NOT import `internal/`,
  `infra/`, or `shared/`. May import stdlib + third-party libs only. Return plain `error`
  (never `apierror`).
- `shared/*`         → app-wide shared types/helpers. May import `pkg/*` and third-party
  libs. MUST NOT import `internal/*` (no cycles). `shared/apierror.go` lives here.
- `infra/*`          → infrastructure. May import `pkg/*` and `shared/*`. MUST NOT import
  `internal/*`.
- `internal/*`       → feature modules. May import `pkg/*`, `shared/*`, `infra/*`, and other
  `internal/*` modules **only in one direction** (no cycles).

The events ↔ search / events ↔ notifications / events ↔ weather cross-dependencies are
resolved with **local interfaces** defined in `events` (see 2.5), never with circular
imports.

### 2.2 No comments (STRICT)

The only comments allowed in the entire codebase are the **swag OpenAPI annotations** in
`api.go` files (see 2.6). No package doc comments, no inline comments, no TODO/FIXME.
Code must be self-documenting through names.

### 2.3 Module file layout

Every `internal/{module}` has these files (only create the files the module actually needs;
a module with no public HTTP API omits `api.go`):

| File           | Purpose                                                                 |
|----------------|-------------------------------------------------------------------------|
| `{domain}.go`  | Domain/entity model, mongo-bound (`bson` tags). Public fields + setters with validation. |
| `api.go`       | Echo handlers. A request struct above each handler (e.g. `CreateRequest`). Swag annotations. |
| `query.go`     | Read functions only (package-level funcs). Views (mongo-bound). `ListParams`/`SearchCriteria` at the bottom. |
| `command.go`   | Write functions only (package-level funcs). Params structs above each func. |
| `validator.go` | `ValidateXxx(...)` funcs + validator-library tag funcs.                     |
| `module.go`    | `Context` interface, `FromContext`, thin `Query`/`Command` facades, `Boot(...)`. |
| `errors.go`    | One sentinel/custom error per failure the module can produce.             |
| `util.go`      | Small helpers used only by this module.                                   |

Rule: **no subfolders** inside a module unless it genuinely exceeds ~10 files and needs
grouping. Keep modules flat otherwise.

### 2.4 query.go / command.go — functions, not services

`query.go` and `command.go` contain **only package-level functions**. No `Service`,
`Command`, or `Query` struct with dependencies. Every function signature is:

```
func <Action><Domain>(ctx Context, params <Xxx>Params) (<result>, error)
```

Example (`command.go`):

```go
type CreateParams struct {
    Title   string
    StartAt time.Time
    // ...
}

func Create(ctx Context, p CreateParams) (DetailsView, error) {
    // use ctx.DB(), ctx.Clock(), ctx.Log(), ctx.EventsCmd(), etc.
}
```

Cross-module ergonomics (`ctx.MediaCmd().Create(...)`) are provided by **thin facades**
defined in `module.go`. The facades are empty structs whose methods delegate to these
functions and hold no state or business logic:

```go
type Command struct{}
func (Command) Create(ctx Context, p CreateParams) (DetailsView, error) { return Create(ctx, p) }
```

### 2.5 Custom Echo context

The context exposes DB, logger, config, clock, metrics, claims, and every module's
query/command facade.

Base context (`infra/platform/custom_context.go`):

```go
type Context interface {
    echo.Context
    DB() *mongo.Database
    Log() *slog.Logger
    Cfg() *config.Config
    Clock() time.Time
    Metrics() *Metrics
    Claims() *shared.Claims
    RequestID() string
}

type Base struct {
    echo.Context
    db      *mongo.Database
    log     *slog.Logger
    cfg     *config.Config
    clock   func() time.Time
    metrics *Metrics
}
// Base implements Context. Claims() reads from echo context store (set by auth middleware).
```

Rich context (`cmd/bajkomd/context.go`):

```go
type Context struct {
    *platform.Base
    auth             *auth.Command
    eventsCmd        *events.Command
    eventsQuery      *events.Query
    mediaCmd         *media.Command
    mediaQuery       *media.Query
    routesCmd        *route.Command
    searchCmd        *search.Command
    weatherCmd       *weather.Command
    notificationsCmd *notifications.Command
    userCmd          *user.Command
}
func (c *Context) EventsCmd() *events.Command { return c.eventsCmd }
func (c *Context) MediaCmd() *media.Command   { return c.mediaCmd }
func (c *Context) RoutesCmd() *route.Command  { return c.routesCmd }
func (c *Context) AuthCmd() *auth.Command     { return c.auth }
// ... one accessor per service; accessors are the only public surface
```

Each module declares the **narrow** `Context` interface it needs (in its `module.go`) and a
`FromContext` helper:

```go
// internal/events/module.go
type Context interface {
    platform.Context
    EventsCmd() *Command
    MediaCmd() *media.Command
    RoutesCmd() *route.Command
}

func FromContext(c echo.Context) (Context, bool) {
    ctx, ok := shared.FromContext[Context](c)
    return ctx, ok
}
```

`shared/context.go`:

```go
const AppContextKey = "bajkom.app"

func FromContext[T any](c echo.Context) (T, bool) {
    v, ok := c.Get(AppContextKey).(T)
    return v, ok
}
```

A middleware in `infra/platform/http_server.go` creates a **per-request** rich `*Context`
(via a factory supplied by wire), stores it with `c.Set(shared.AppContextKey, ctx)`, and
continues. Handlers retrieve it via their module's `FromContext` and pass it to
`query.go`/`command.go` functions. The `*Context` type (in `cmd/bajkomd`) implements every
module's `Context` interface.

Naming of accessors on the rich context MUST follow: `{Module}Cmd()` for commands and
`{Module}Query()` for queries (singular module name), matching the facade fields.

### 2.6 api.go — Echo handlers + OpenAPI

- Each handler closes over nothing; it reads the context via `FromContext`.
- A request struct is declared immediately above each handler (e.g. `CreateRequest`).
- Validate with Echo's `Validate()` (bind + validate in one).
- Swag annotations use **only** `@Summary <name>` and `@Router <method> <path>`. No other
  fields (no params/response descriptions).

```go
// CreateRequest
type CreateRequest struct {
    Title   string    `json:"title" validate:"required,eventsTitle"`
    StartAt time.Time `json:"startAt" validate:"required"`
}

// CreateEvent
// @Summary Create event
// @Router /api/v1/events [post]
func createHandler() echo.HandlerFunc {
    return func(c echo.Context) error {
        ctx, ok := FromContext(c)
        if !ok { return shared.ErrMissingContext() }
        var req CreateRequest
        if err := c.Bind(&req); err != nil { return err }
        if err := c.Validate(&req); err != nil { return err }
        view, err := Create(ctx, req.toParams())
        if err != nil { return err }
        return c.JSON(http.StatusCreated, view)
    }
}
```

### 2.7 Domain model (`{domain}.go`)

- One struct per aggregate/entity, `bson` tags, mongo-bound directly.
- All fields **public**; also provide `SetXxx(v) error` setters that validate.
- Use `_id` (string UUID), `createdAt`, `updatedAt`, and `version` (optimistic locking)
  on mutable documents.

```go
type Event struct {
    ID      string `bson:"_id"`
    Title   string `bson:"title"`
    // ...
    Version int64  `bson:"version"`
}
func (e *Event) SetTitle(v string) error {
    n, err := validateTitle(v)
    if err != nil { return err }
    e.Title = n
    return nil
}
```

### 2.8 validator.go

For each field, produce:
1. `func Validate<Field>(v <T>) error` — reusable by the domain setters.
2. A validator-library hook registered as a custom tag `{domain}{Field}` (e.g. `eventsTitle`).

```go
var Validators = map[string]validator.Func{
    "eventsTitle": func(fl validator.FieldLevel) bool { return ValidateTitle(fl.Field().String()) == nil },
}

func ValidateTitle(v string) error { ... }
```

`module.go` Boot registers `Validators` with the shared validator instance (see 4.3).

### 2.9 errors.go

Each failure gets its own error constructor. The wire shape and generic constructors live
in `shared/apierror.go`; module-specific errors live in the owning module's `errors.go` and
build on those constructors:

```go
// shared/apierror.go — generic constructors
NotFound(message string) error
Validation(message string) error
MalformedRequest(message string) error
ConcurrentModification(message string) error
Internal(message string) error
SearchInvalid(message string) error
Unauthorized(message string) error
Forbidden(message string) error
```

```go
// internal/events/errors.go
func EventNotFound(id string) error { return apierror.NotFound("Event " + id + " not found") }
func EventAlreadyCancelled(id string) error { return apierror.Conflict("Event " + id + " already cancelled") }
```

Module-specific constructors (e.g. `EventAlreadyCancelled`, `EventCancelled`) MUST live in
their module's `errors.go`, never in `shared/apierror.go`.

### 2.10 module.go — Boot

`Boot` takes required infra deps, registers routes on the echo group and registers
custom validators:

```go
func Boot(e *echo.Echo, cfg *config.Config) {
    for tag, fn := range Validators { platform.RegisterValidation(tag, fn) }
    g := e.Group("/api/v1/events")
    g.GET("", listHandler())
    // ...
}
```

`cmd/bajkomd` calls each module's `Boot`. Route registration happens in `Boot`, not in
`cmd` (with the exception of health/metrics which live in `infra/platform`).

### 2.11 MongoDB best practices

- Collections are constants, plural/snake_case (`events`, `media`, `search_index`,
  `guest_locations`, `weather_forecasts`, `subscriptions`, `device_tokens`,
  `notifications`).
- `_id` is a string UUID. Never `bson.ObjectID` unless justified.
- Use `bson` struct tags, `omitempty` for optional fields.
- Optimistic concurrency via `version` + `ReplaceOne` with `{_id, version}` filter.
- Views in `query.go` are mongo-bound (`bson` tags) and decoded directly from the driver;
  use `$project` when reshaping, do **not** create separate `*_mapper.go` files.
- Indexes are declared in `module.go` (or a small `EnsureIndexes` in `util.go`/`module.go`),
  called once at startup from `cmd`.

---

## 3. pkg/ and shared/ split

### 3.1 pkg/ (pure, reusable, no app deps)

- `pkg/geo` — geo types and helpers; returns plain `fmt.Errorf`/`errors` errors.
- `pkg/pagination` — page/size parsing and slicing.
- `pkg/gpxutils` — `Parse` + `RenderPreview` + `Point/Bounds/Stats`; returns plain errors.
- `pkg/filesystem` — `Write`, `Read`, `Delete`, `EnsureDir`, `SanitizeFileName`,
  `NormalizePath`. Used by the media **local** storage driver.

No package in `pkg/` may import `shared/`, `infra/`, or `internal/`.

### 3.2 shared/ (app-wide shared, may import pkg)

- `shared/apierror.go` — API error model + generic constructors.
- `shared/weather.go` — `Forecast`.
- `shared/sport.go` — `SportType`.
- `shared/eventchange.go` — `ChangeType` + `Event` (in-process fan-out payload).
- `shared/auth.go` — `Claims`, `Role`, all `Permission` constants, `HasPermission`.
- `shared/context.go` — `AppContextKey` + generic `FromContext[T]`.

No package in `shared/` may import `internal/`.

---

## 4. infra/ spec

### 4.1 config (`infra/config/config.go`, `env.go`)

Config sections: `Server`, `CORS`, `Mongo`, `S3`, `Weather`, `Notifications(FCM)`, `Log`,
plus:

- `Keycloak` — `URL`, `Realm`, `ClientID`, `ClientSecret`, `Issuer`.
- `Storage` — `Driver` (`local`|`s3`), `LocalDir`, plus S3 fields.
- `Observability` — `MetricsEnabled bool`, `MetricsPath` (default `/metrics`).
- `Search` — optional `EmbeddingsEnabled bool` (default false; no embedder by default).

`Validate()` validates every section at startup. `.env.example` mirrors every variable.
No NATS, Telegram, or AI config exists.

### 4.2 database (`infra/database/db.go`, `mongo.go`)

- `db.go` defines a small `DB` wrapper (or just `*mongo.Database` + `Disconnect`).
- `mongo.go` contains the mongo-specific connect logic (`ConnectMongo`, database name
  resolution).

### 4.3 platform

- `logger.go` — `NewLogger` (slog).
- `custom_context.go` — base `Context` + `Base` + `SetClaims` + `Claims()` (see 2.5).
- `http_server.go` — `NewServer(cfg, log, metrics)` returns `*echo.Echo`; applies:
  recover, CORS, request-logging, request-metrics, correlation-id, and the
  per-request context factory middleware. Sets Echo `Validator` to a shared
  `validator.Validate` instance, and provides `RegisterValidation(tag, fn)`.
  Registers `GET /healthz` and `GET /metrics`.
- `metrics.go` — Prometheus registry (default + custom), `RequestMetrics` middleware,
  `Metrics` struct exposed on the context, `/metrics` handler.

### 4.4 auth (`infra/auth/keycloak.go`)

- Keycloak JWT verifier (JWKS), returning `*shared.Claims`.
- `RequirePermission(perm shared.Permission) echo.MiddlewareFunc` and `RequireAdmin()`.
- Middleware validates Bearer token, builds `Claims`, calls `platform.SetClaims(c, claims)`,
  and rejects with `apierror.Unauthorized()`/`apierror.Forbidden()`.

`infra/auth` is a leaf infra package: imports `shared`, `config`, echo, and a JWT/OIDC lib
(`github.com/coreos/go-oidc/v3/oidc` preferred). It MUST NOT import `internal/*`.

---

## 5. Module specs

### 5.1 events (`internal/events`)

Domain: `Event` (ID, Title, Description*, Content*, SportTypes, StartAt, EndAt,
StartLocationName, StartLocation (GeoJSON), RegistrationURL*, Organizers, MediaIDs []string,
ThumbnailID*, GpxID*, CancelledAt*, CreatedAt, UpdatedAt, Version). Media is referenced by
ID through the `media` module.

Files:
- `event.go` — entity + setters (`SetTitle`, `SetSportTypes`, `SetTimeRange`, `Cancel`, etc.).
- `api.go` — routes: list, recommended, get, create, update, cancel, delete, and media/gpx
  sub-routes (delegating to `media`/`route`).
- `query.go` — `List(ctx, ListParams)`, `Get(ctx, id)`, `Recommended(ctx, params, limit)`.
  Views: `SummaryView`, `DetailsView`, `ImageView`, `GpxView`, `WeatherView` (mongo-bound).
  `ListParams` + `SearchCriteria` at bottom.
- `command.go` — `Create`, `Update`, `Cancel`, `Delete`, `AddMedia`, `RemoveMedia`,
  `SetThumbnail`, `AttachGpx`, `RemoveGpx`. Params structs above each.
- `validator.go` — `ValidateTitle`, `ValidateSportTypes`, `ValidateOrganizers`, etc. Tags:
  `eventsTitle`, `eventsSportTypes`, ...
- `module.go` — `Context` interface (`EventsCmd`, `MediaCmd`, `RoutesCmd`), `FromContext`,
  facades, `Boot`, indexes.
- `errors.go` — `EventNotFound`, `EventAlreadyCancelled`, `EventCancelled`, `MaxImagesExceeded`,
  `ImageNotInEvent`, `GpxNotFound`.
- `util.go` — geojson↔latlng, weather view building, document projection helpers.

Event fan-out: define in `event.go`/`module.go`:

```go
type ChangeListener interface {
    HandleEventChange(ctx Context, e shared.EventChange)
}
```

`command.go` functions call each registered `ChangeListener` after create/update/cancel/
delete. Listeners are injected via wire (see 7). `events` does NOT import search/weather/
notifications.

Search integration lives in `events`: `SearchResolver` (implements `search.Resolver`) and
`SearchIndexer` (wraps `search.Indexer`, implements `events.ChangeListener`). `events`
imports `search` (one-directional; `search` must NOT import `events`).

### 5.2 media (`internal/media`)

Domain: `Media` document: `ID`, `Driver` (`local`|`s3`), `Path`, `Size`, `Mime`, `URL`,
`Alt*`, `CreatedAt`, `UpdatedAt`. Stored in `media` collection.

Files:
- `media.go` — entity + setters (`SetMime`, `SetPath`, ...).
- `storage.go` — `Storage` interface: `Put/Get/Delete/URL`.
- `storage_local.go` — `LocalStorage` using `pkg/filesystem`.
- `storage_s3.go` — `S3Storage` using aws-sdk-go-v2.
- `api.go` — `POST /api/v1/media` (upload), `GET /api/v1/media/{id}`, `DELETE /api/v1/media/{id}`.
- `query.go` — `Get`, `List`; `MediaView`/`MediaSummaryView` (mongo-bound).
- `command.go` — `Upload`, `Create`, `Delete`; `UploadParams`.
- `validator.go` — `ValidateMime`, `ValidateSize`; tags `mediaMime`, ...
- `module.go` — `Context`, `FromContext`, facades, `Boot` (selects driver by config).
- `errors.go` — `MediaNotFound`, `MediaTooLarge`, `UnsupportedMime`, `StorageError`.
- `util.go` — mime detection, filename sanitize (delegates to `pkg/filesystem`).

`events` references media by ID; `events`'s media handlers call `media.Upload`/`media.Delete`
through `ctx.MediaCmd()`.

### 5.3 route (`internal/route`)

Domain: `GpxRoute`. Parsing and preview rendering live in `pkg/gpxutils`; `route` handles
only the entity and storage orchestration. No public HTTP API (no `api.go`).

Files: `route.go`, `query.go` (`Get`), `command.go` (`BuildRoute`, `DeleteRoute`),
`validator.go`, `module.go` (`Context`, facades, `Boot`), `errors.go`, `util.go`.

### 5.4 search (`internal/search`)

Single-field search across all modules using MongoDB Atlas.

- Endpoint: `GET /api/v1/search?q=<text>` (plus optional `domain`, `page`, `size`, `near`,
  and facet filters).
- Unified `search_index` collection with `Document` (includes optional `embedding` field).
- `query.go` — `Search(ctx, SearchParams)`; `SearchCriteria` at bottom.
- `command.go` — `Index(ctx, doc)`, `Delete(ctx, domain, id)`.
- `search.go` — `Document`, `Result`, `Resolver` interface (`events` implements it).
- `index.go` or `util.go` — Atlas Search index definition + `$search`/`$vectorSearch` stages.
- `module.go` — `Context`, `FromContext`, facades, `Boot`, EnsureIndexes.

Vector search: define an `Embedder` interface (provider pattern) with a nil/no-op default
(no embedder by default). When an embedder is configured, populate `embedding` and use
`$vectorSearch`; otherwise fall back to Atlas `$search` full-text. Atlas Search/Vector
Search requires MongoDB Atlas (M10+); local docker Mongo is for CRUD only.

`search` imports only `pkg/geo`, `pkg/pagination`, `shared/*`, `infra/*`. It must NOT import
`internal/events` (avoids cycle). Resolvers are injected via wire.

### 5.5 weather (`internal/weather`)

Uses the canonical provider pattern:

- `weather.go` — `Coordinates`, `DailyForecast`, `Provider` interface, stored-forecast
  entity (split into `forecast.go` if the module exceeds ~10 files).
- `openmeteo.go` — `OpenMeteoProvider` implements `Provider`.
- `command.go` — `RefreshEvent(ctx, eventID)`.
- `query.go` — `ResolveWeather(ctx, lat, lng, at)`.
- `listener.go` — `Listener` implements `events.ChangeListener`.
- `validator.go`, `module.go`, `errors.go`, `util.go`.

Provider injected via wire and exposed on the context (`ctx.WeatherCmd()`). `weather`
imports `events` (for `Find` + `ChangeListener`) — one-directional.

### 5.6 user (`internal/user`)

Guest locations. Files: `user.go` (`GuestLocation` + `GuestLocationView`), `api.go`,
`query.go`, `command.go`, `validator.go`, `module.go`, `errors.go`, `util.go`.

### 5.7 notifications (`internal/notifications`)

Files: `notification.go` (entities: `EventSubscription`, `DeviceToken`, `UserNotification`),
`api.go`, `query.go`, `command.go`, `push.go` (`PushSender` interface + `FcmSender` +
`NoopSender`), `listener.go` (`Notifier` implements `events.ChangeListener`),
`validator.go`, `module.go`, `errors.go`, `util.go`.

`Notifier` handles event-change fan-out for notifications; it is injected as an
`events.ChangeListener`.

### 5.8 auth (`internal/auth`)

- `auth.go` — `User` domain, `Provider` interface (`GetUserInfo`, `ExchangeToken`,
  `RefreshToken`, `Logout`).
- `keycloak.go` — `KeycloakProvider` implementing `Provider` (uses `infra/auth` verifier +
  Keycloak OIDC endpoints).
- `api.go` — `POST /api/v1/auth/token`, `GET /api/v1/auth/me`, `POST /api/v1/auth/logout`.
- `query.go` — `Me(ctx)` returning current user from `ctx.Claims()`.
- `command.go` — `ExchangeToken`, `Logout`.
- `validator.go`, `module.go`, `errors.go` (`Unauthorized`, `Forbidden`, `InvalidToken`),
  `util.go`.

`shared/auth.go` holds `Claims` + `Permission` constants. `infra/auth/keycloak.go` holds the
verifier + `RequirePermission` middleware (leaf). `internal/auth` provides the OIDC business
endpoints and is injected via the context (`ctx.AuthCmd()`).

---

## 6. Keycloak — roles & permissions

Permissions are modeled as **client roles** on client `bajkom-api`. `Admin` is a **realm
role** that is a composite of every permission (and thus grants all).

Permission constants (in `shared/auth.go`):

```
events.list  events.read  events.create  events.update  events.delete  events.cancel
events.recommended
events.media.list  events.media.add  events.media.remove  events.media.thumbnail
events.gpx.attach  events.gpx.read  events.gpx.remove
search.read
media.upload  media.read  media.delete
user.location.write  user.location.read  user.location.delete
notifications.subscribe  notifications.unsubscribe  notifications.list
notifications.read  notifications.mark_read
devices.register  announcements.send
auth.token  auth.me
```

Role: `Admin` (realm role, composite of all above). No other roles for now.

`keycloak/realm-export.json` must contain:
- Realm `bajkom` (enabled).
- Client `bajkom-api` (confidential, `serviceAccountsEnabled`, standard flow, direct access
  grants enabled), with the permission client-roles listed above.
- Realm role `Admin` with composites referencing all permission client-roles.
- (Optional) public client `bajkom-frontend` for the UI.

The `RequirePermission` middleware checks: if `Admin` ∈ `realm_access.roles` → allow;
otherwise require the specific permission ∈ `resource_access["bajkom-api"].roles`.

Map each protected route to its permission in `module.go` `Boot` (apply
`auth.RequirePermission(shared.PermXxx)`). Health/metrics are public.

---

## 7. Dependency injection (wire)

`cmd/bajkomd/wire.go` builds (via providers in `providers.go`):

- config, logger, db, metrics, echo server.
- media storage driver (choose `local` vs `s3` by `cfg.Storage.Driver`).
- weather provider (`OpenMeteoProvider`).
- auth provider (`KeycloakProvider`) + verifier.
- push sender (`FcmSender`/`NoopSender`).
- each module's `Query`/`Command` facades.
- `events.ChangeListener` slice ← `events.SearchIndexer`, `notifications.Notifier`,
  `weather.Listener` (bind concrete → `events.ChangeListener`).
- `search.Resolver` slice ← `events.SearchResolver` (bind concrete → `search.Resolver`).
- `*Context` factory (per-request) used by the context middleware.

Run `wire` to regenerate `wire_gen.go`; never hand-edit `wire_gen.go`.

`main.go`: load config → validate → connect mongo → build app via wire → start echo server →
graceful shutdown.

---

## 8. Observability (Prometheus + Grafana)

- `infra/platform/metrics.go`: Prometheus registry, `http_requests_total`,
  `http_request_duration_seconds`, `http_requests_in_flight` (labels: method, path, status).
  Expose on `GET /metrics`.
- `monitoring/prometheus.yml`: scrape `bajkomd` on `/metrics`; include alert rules file.
- `monitoring/alert.rules.yml`: e.g. high error rate (`5xx > 5% over 5m`), high latency,
  service down.
- `monitoring/grafana/`: provisioning datasource (Prometheus) + a `bajkom.json` dashboard
  (request rate, error rate, p99 latency, mongo health).

Tracing is optional; if included, use OpenTelemetry OTLP — but do not overengineer. The
minimum required deliverable is Prometheus metrics + Grafana dashboard + alert rules.

---

## 9. Docker & docker-compose

- `Dockerfile`: multi-stage — `golang:1.27.5-alpine` build →
  `alpine:3.20` runtime, build `./cmd/bajkomd`, run as non-root.
- `docker-compose.yml` services:

- `mongo` (`mongo:7`) — auth root, volume, port 27017.
- `minio` (`minio/minio`) — S3-compatible local storage for media (port 9000/9001),
    `MINIO_ROOT_USER`/`MINIO_ROOT_PASSWORD`, bucket bootstrap.
- `keycloak` (`quay.io/keycloak/keycloak:26`) — `KEYCLOAK_ADMIN`/`KEYCLOAK_ADMIN_PASSWORD`,
    `--import-realm`, mount `./keycloak/realm-export.json`, port 8080/8443, depends on a DB
    (embedded `dev-file` or postgres).
- `bajkomd` — build from Dockerfile, env from `.env`, depends on mongo/minio/keycloak,
    port 8080.
- `prometheus` (`prom/prometheus`) — mount `monitoring/prometheus.yml` + alert rules,
    port 9090.
- `grafana` (`grafana/grafana`) — mount provisioning, port 3000.

- `.env.example` lists every variable (Keycloak, MinIO/S3, storage driver, observability,
  Mongo, Weather, FCM, server/CORS/log). No NATS, AI, or Telegram variables.

---

## 10. Dependencies (go.mod)

Required:
- `github.com/labstack/echo/v4`
- `github.com/go-playground/validator/v10`
- `github.com/swaggo/swag` + `github.com/swaggo/echo-swagger`
- `github.com/coreos/go-oidc/v3` (Keycloak OIDC)
- `github.com/prometheus/client_golang`
- `go.mongodb.org/mongo-driver`
- `github.com/google/uuid`
- `github.com/google/wire`
- `github.com/joho/godotenv`
- `github.com/tkrajina/gpxgo`
- `github.com/fogleman/gg`
- `firebase.google.com/go/v4` (FCM)
- `github.com/aws/aws-sdk-go-v2` (S3)
- `github.com/golang-jwt/jwt/v5` (if used)

Not allowed: `github.com/go-chi/chi/v5`, `github.com/go-chi/cors`,
`github.com/gorilla/schema`, `github.com/nats-io/nats.go` (+ `nkeys`, `nuid`),
`github.com/go-telegram-bot-api/telegram-bot-api/v5`.

Run `go mod tidy` after changes.

---

## 11. Commands agents must run

```
go mod tidy
go generate ./...            # or: wire ./cmd/bajkomd
swag init -g cmd/bajkomd/main.go -o docs
gofmt -w .
go build ./...
go vet ./...
```

---

## 12. Phased build plan (parallelizable, disjoint scopes)

Each agent works on a disjoint set of files. Contracts (interfaces in sections 2/4/5/7) are
defined here, so agents can proceed in parallel once the skeleton + go.mod are in place.

### Agent 0 — Foundation & contracts (DO FIRST, alone)
Scope: `go.mod`, `shared/*`, `infra/config/*`, `infra/database/*`,
`infra/platform/*`, `infra/auth/*`, `pkg/*`, `cmd/bajkomd/{main,providers,wire,context}.go`.
Deliver a compiling skeleton (no business logic yet; modules stubbed or absent). This
establishes the base `Context`, `Base`, `FromContext`, `http_server.go`, `metrics.go`,
`apierror.go`, and the `pkg` packages. Everything else depends on this.

### Agent 1 — events module
Scope: `internal/events/*` only (plus wiring changes it needs, coordinated with Agent 0).

### Agent 2 — media + route modules
Scope: `internal/media/*`, `internal/route/*`, `pkg/filesystem/*` (if not done in Agent 0),
`pkg/gpxutils/*`.

### Agent 3 — search + weather + user + notifications modules
Scope: `internal/search/*`, `internal/weather/*`, `internal/user/*`,
`internal/notifications/*`.

### Agent 4 — auth module + Keycloak
Scope: `internal/auth/*`, `keycloak/realm-export.json`, permission constants in
`shared/auth.go` (coordinate with Agent 0), and applying `RequirePermission` middleware to
route groups (coordinate with Agent 1/2/3).

### Agent 5 — Ops (Docker, monitoring, env)
Scope: `Dockerfile`, `docker-compose.yml`, `.dockerignore`, `.env.example`,
`monitoring/*`.

Ordering: Agent 0 first. Then Agents 1–5 in parallel. Agents 1–4 must coordinate route
permission wiring; final integration is a follow-up agent that runs wire + swag + build and
fixes cross-module compile issues.

---

## 13. Acceptance checklist

- [ ] No NATS, Telegram, chi, or gorilla dependencies or references anywhere.
- [ ] `go.mod` contains only the dependency set in section 10.
- [ ] `go build ./...`, `go vet ./...` pass.
- [ ] Structure matches section 1; modules flat (no subfolders unless >10 files).
- [ ] Every module has `{domain}.go`, `query.go`, `command.go`, `validator.go`, `module.go`,
      `errors.go`, `util.go` (+ `api.go` where public HTTP exists).
- [ ] `query.go`/`command.go` contain only package-level functions (facades only in `module.go`).
- [ ] Cross-module calls go through `ctx.{Module}Cmd()`/`ctx.{Module}Query()`.
- [ ] No comments except swag annotations in `api.go`.
- [ ] `docker-compose.yml` boots mongo + minio + keycloak + prometheus + grafana + app.
- [ ] `keycloak/realm-export.json` has realm `bajkom`, client `bajkom-api`, permissions, and
      `Admin` composite role.
- [ ] `/metrics` exposes Prometheus metrics; Grafana dashboard + alert rules present.
- [ ] `swag init` produces OpenAPI docs with only name+path annotations.
