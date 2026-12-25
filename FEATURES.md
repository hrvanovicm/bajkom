# FEATURES — Database schema & features (current state)

This document reflects the **current** codebase (before the refactor described in
`REFACTOR.txt`). It lists every MongoDB collection (table) with its fields, indexes and
embedded documents, and every feature/endpoint with its parameters.

- Database default name: `bajkom` (derived from `MONGODB_URI` path)
- All `_id` values are string UUIDs unless stated otherwise.
- Timestamps are UTC `time.Time`.
- `GeoJSONPoint` = `{ "type": "Point", "coordinates": [longitude, latitude] }`.

---

## 1. MongoDB collections (tables)

### 1.1 `events` — Event documents

| Field | Type | Notes |
|---|---|---|
| `_id` | string | UUID |
| `title` | string | required, max 160 |
| `description` | string, omitempty | max 2048 |
| `content` | string, omitempty | max 50000 |
| `sportTypes` | []string | non-empty; values: `mtb`, `road_cycling`, `gravel`, `hiking`, `running`, `other`; sorted |
| `startAt` | time.Time | required |
| `endAt` | time.Time | required, must be after `startAt` |
| `startLocationName` | string | required, max 160 |
| `startLocation` | GeoJSONPoint | geospatial |
| `registrationUrl` | string, omitempty | http/https, max 512 |
| `organizers` | []string | each max 255; sorted |
| `cancelledAt` | time.Time, omitempty | null = scheduled, set = cancelled |
| `createdAt` | time.Time | |
| `updatedAt` | time.Time | |
| `version` | int64 | optimistic locking (incremented on update) |
| `images` | []Image (embedded) | max 20; see below |
| `thumbnailId` | string, omitempty | id of one embedded image |
| `gpx` | GpxRoute (embedded) | optional; see below |

Derived: `status` = `scheduled` when `cancelledAt == nil`, else `cancelled`.

**Indexes:** `title:1`, `startAt:1`, `sportTypes:1`, `organizers:1`, `startLocation:2dsphere`.

**Embedded `images[]` (Image):**

| Field | Type | Notes |
|---|---|---|
| `id` | string | UUID |
| `key` | string | storage object key, e.g. `media/{id}/original.{ext}` |
| `url` | string | public URL |
| `contentType` | string | `image/png`, `image/jpeg`, `image/webp` |
| `size` | int64 | bytes, max 10 MB |
| `alt` | string, omitempty | max 255 |
| `createdAt` | time.Time | |

**Embedded `gpx` (GpxRoute):**

| Field | Type | Notes |
|---|---|---|
| `_id` | string | route id |
| `originalPath` | string | e.g. `routes/{routeId}/{mediaId}/original.gpx` |
| `originalFileName` | string, omitempty | |
| `lightPreviewPath` | string | `.../preview-light.png` |
| `darkPreviewPath` | string | `.../preview-dark.png` |
| `originalUrl` | string | |
| `lightPreviewUrl` | string | |
| `darkPreviewUrl` | string | |
| `stats` | Stats | see below |
| `bounds` | Bounds | see below |
| `points` | []Point | simplified, max 800 |
| `createdAt` | time.Time, omitempty | |

**Embedded `gpx.stats` (Stats):** `distanceMeters` (float64), `elevationGainMeters`
(float64), `elevationLossMeters` (float64), `minElevationMeters` (*float64),
`maxElevationMeters` (*float64), `pointCount` (int).

**Embedded `gpx.bounds` (Bounds):** `minLatitude`, `minLongitude`, `maxLatitude`,
`maxLongitude` (all float64).

**Embedded `gpx.points[]` (Point):** `latitude` (float64), `longitude` (float64),
`elevationMeters` (*float64, omitempty).

---

### 1.2 `event_subscriptions` — EventSubscription

| Field | Type | Notes |
|---|---|---|
| `_id` | string | deterministic UUIDv5 of `guestId|eventId` |
| `guestId` | string | required, max 100 |
| `eventId` | string | required |
| `createdAt` | time.Time | |

**Indexes:** `guestId:1`, `eventId:1`.

---

### 1.3 `device_tokens` — DeviceToken

| Field | Type | Notes |
|---|---|---|
| `_id` | string | the push token itself |
| `guestId` | string | required, max 100 |
| `platform` | string | `android`, `ios`, `web`, `desktop` |
| `createdAt` | time.Time | |

No extra indexes beyond `_id`.

---

### 1.4 `user_notifications` — UserNotification (in-app feed)

| Field | Type | Notes |
|---|---|---|
| `_id` | string | UUID |
| `guestId` | string | required |
| `eventId` | string | may be empty for non-event announcements |
| `type` | string | `created`, `updated`, `cancelled`, `deleted`, `announcement` |
| `eventTitle` | string, omitempty | |
| `title` | string | max 160 (announcement) |
| `body` | string | max 1000 (announcement) |
| `action` | string | `open_event`, `open_notifications` |
| `read` | bool | default false |
| `createdAt` | time.Time | |

**Indexes:** `guestId:1`, `eventId:1`, `createdAt:1`.

---

### 1.5 `guest_locations` — GuestLocation

| Field | Type | Notes |
|---|---|---|
| `_id` | string | `guestId` |
| `location` | GeoJSONPoint | |
| `updatedAt` | time.Time | |

**Indexes:** `location:2dsphere`.

---

### 1.6 `weather_forecasts` — storedForecast

| Field | Type | Notes |
|---|---|---|
| `_id` | string | `{date}:{lat}:{lon}` (e.g. `2026-01-01:44.00000:17.00000`) |
| `location` | GeoJSONPoint | event location |
| `forecastDate` | string | `YYYY-MM-DD` |
| `temperatureMin` | float64 | |
| `temperatureMax` | float64 | |
| `condition` | string | `clear`, `partly_cloudy`, `cloudy`, `fog`, `rain`, `snow`, `thunder` |
| `uvIndexMax` | float64 | |
| `showersMax` | float64 | |
| `rainMax` | float64 | |
| `maxWindSpeed10M` | float64 | |
| `fetchedAt` | time.Time | |

**Indexes:** `location:2dsphere`, `forecastDate:1`.

---

### 1.7 `search_index` — unified search Document (Atlas Search)

| Field | Type | Notes |
|---|---|---|
| `_id` | string | `{domain}:{entityId}` |
| `domain` | string | currently only `events` |
| `entityId` | string | entity `_id` |
| `title` | string | |
| `subtitle` | string, omitempty | event start location name |
| `body` | string, omitempty | joined description + content |
| `sportTypes` | []string, omitempty | |
| `organizers` | []string, omitempty | |
| `location` | GeoJSONPoint, omitempty | |
| `startAt` | time.Time, omitempty | |
| `updatedAt` | time.Time | |

**Atlas Search index:** name `search_index`, dynamic mappings off; field types:
`domain` stringFacet, `entityId` stringFacet, `title` string, `subtitle` string, `body`
string, `sportTypes` stringFacet, `organizers` stringFacet, `location` geo, `startAt` date,
`updatedAt` date.

> `media` has **no collection** — image metadata is embedded in `events.images[]`. Route
> data is embedded in `events.gpx`.

---

## 2. HTTP API (features)

Base prefix `/api/v1`. Responses are JSON. Errors use the shared error body:
`{ code, message, fieldErrors, correlationId, timestamp }`. Every request gets an
`X-Correlation-Id` header (generated if absent).

### 2.1 Health

| Method | Path | Params | Result |
|---|---|---|---|
| GET | `/healthz` | — | `{ "status": "ok" }` |

### 2.2 Events

| Method | Path | Params | Result |
|---|---|---|---|
| GET | `/api/v1/events/recommended` | filters (below) + `size` (default 3, 1–100) | list of event views |
| GET | `/api/v1/events` | filters + `page` (default 1), `size` (default 20, max 100), `sort` (default `startAt,asc`) | paged event views |
| POST | `/api/v1/events` | `CreateRequest` body (below) | `201` + event view, `Location` header |
| GET | `/api/v1/events/{id}` | path `id` | event view |
| PUT | `/api/v1/events/{id}` | path `id` + `UpdateRequest` body (same as create) | event view |
| POST | `/api/v1/events/{id}/cancel` | path `id` | event view |
| DELETE | `/api/v1/events/{id}` | path `id` | `204` (also deletes stored media/GPX objects) |

**List filters / `SearchParams`:**

| Param | Type | Notes |
|---|---|---|
| `page` | int | ≥1, default 1 |
| `size` | int | 1–100, default 20 |
| `sort` | string | `field[,asc|desc]`; multiple separated by `;`. Fields: `id`, `title`, `startAt`, `endAt`, `startLocationName`, `createdAt`, `updatedAt`, `version`, `near` (aliases: `created`→`createdAt`, `nearest`→`near`) |
| `q` | string | text; case-insensitive regex over title, description, content, startLocationName, sportTypes, organizers |
| `id` | []string (repeatable) | event UUIDs |
| `sportType` | []string (repeatable) | validated sport values |
| `organizer` | []string (repeatable) | |
| `startAt` | RFC3339 string | lower bound on `startAt` |
| `endAt` | RFC3339 string | upper bound on `startAt` (must be ≥ `startAt`) |
| `near` | `lat,lng,radiusKm` | geo radius filter, sorted by distance (`$geoNear`) |
| `status` | []string (repeatable) | `scheduled`, `cancelled` |

**`CreateRequest` / `UpdateRequest` (EventRequest):**

| Field | Type | Validation |
|---|---|---|
| `title` | string | required, max 160 |
| `description` | *string | max 2048 |
| `content` | *string | max 50000 |
| `sportTypes` | []string | at least one valid sport value |
| `startAt` | time.Time | required |
| `endAt` | time.Time | must be after `startAt` |
| `startLocationName` | string | required, max 160 |
| `latitude` | float64 | valid coordinate |
| `longitude` | float64 | valid coordinate |
| `registrationUrl` | *string | http/https, max 512 |
| `organizers` | []string | each max 255 |

**Event view (`EventView`):**
- `id`, `status`, `cancelledAt`, `createdAt`, `updatedAt`, `version`
- `details`:
  - `title`, `description`, `content`, `sportTypes`
  - `startAt`, `endAt`, `startLocationName`
  - `startLocation`: `{ latitude, longitude }`
  - `registrationUrl`, `organizers`
  - `images`: `[{ id, url, alt, isThumbnail }]`
  - `gpx`: `{ id, fileName, originalUrl, lightPreviewUrl, darkPreviewUrl, stats{...}, bounds{...} }`
  - `weather`: `{ temperatureMin, temperatureMax, condition, uvIndexMax, showersMax, rainMax, maxWindSpeed10M }` (nearest stored forecast within 5 km for the event date; nullable)
  - `thumbnailUrl`: string, nullable

### 2.3 Event media (images embedded in an event)

| Method | Path | Params / Body | Result |
|---|---|---|---|
| GET | `/api/v1/events/{eventId}/media` | path `eventId` | list of media views |
| POST | `/api/v1/events/{eventId}/media` | body `{ url, alt?, thumbnail? }` — downloads image by URL | `201` + media view, `Location` header |
| PUT | `/api/v1/events/{eventId}/media/{mediaId}/thumbnail` | path params | media view |
| DELETE | `/api/v1/events/{eventId}/media/{mediaId}` | path params | `204` |

Notes: image must be PNG/JPEG/WebP, ≤ 10 MB, max 20 images per event. First image becomes
the thumbnail automatically; removing the thumbnail promotes the next image.

### 2.4 Event GPX route

| Method | Path | Params / Body | Result |
|---|---|---|---|
| POST | `/api/v1/events/{eventId}/media/gpx` | multipart `file` (≤ 16 MB upload; route ≤ 15 MB) | `201` + GpxView |
| GET | `/api/v1/events/{eventId}/media/gpx` | path `eventId` | full GpxRouteView (`gpx` + `points[]`) |
| DELETE | `/api/v1/events/{eventId}/media/gpx` | path `eventId` | `204` |

Notes: GPX is parsed, simplified (max 800 points), stats/bounds computed, and two
1200×800 preview PNGs (light + dark) are rendered and stored alongside the original.

### 2.5 Search

| Method | Path | Params | Result |
|---|---|---|---|
| GET | `/api/v1/search` | `q` (or `text`), `domain` (repeatable), `page` (default 1), `size` (default 20), `near` (`lat,lng,radiusKm`), plus facet filters `sportType`, `organizer`, `id` | hydrated result items |

Behavior: MongoDB Atlas `$search` over `search_index` with a compound query (phrase + fuzzy
text on title/subtitle/body/sportTypes/organizers, boosted title) and filters (domain,
sportTypes, organizers, entityId, geoWithin). Hits are hydrated per domain via resolvers
(currently only `events`). Index is updated on event create/update/cancel/delete.

### 2.6 Guest location

| Method | Path | Params / Body | Result |
|---|---|---|---|
| PUT | `/api/v1/guests/location` | body `{ guestId, latitude, longitude }` | location view (upsert) |
| GET | `/api/v1/guests/location` | query `guestId` | location view |
| DELETE | `/api/v1/guests/location` | query `guestId` | `204` |

Validation: `guestId` required, max 100; latitude/longitude valid ranges.

### 2.7 Subscriptions & notifications

| Method | Path | Params / Body | Result |
|---|---|---|---|
| PUT | `/api/v1/events/{eventId}/subscription` | query `guestId` | subscription view (idempotent) |
| DELETE | `/api/v1/events/{eventId}/subscription` | query `guestId` | `204` |
| GET | `/api/v1/events/{eventId}/subscription` | query `guestId` | bool (subscribed) |
| GET | `/api/v1/subscriptions` | query `guestId`, `page` (default 1), `size` (default 20) | paged upcoming followed events |
| POST | `/api/v1/devices` | body `{ guestId, platform, token }` | `204` |
| GET | `/api/v1/notifications` | query `guestId` | latest feed (max 200, newest first) |
| POST | `/api/v1/notifications/{id}/read` | query `guestId`, path `id` | `204` |

**Subscription view:** `{ eventId, eventTitle, startAt, status, createdAt }`.
**Notification view:** `{ id, eventId, type, eventTitle, title, body, action, read, createdAt }`.

**Platform values:** `android`, `ios`, `web`, `desktop`.

**Event change fan-out (via NATS subject `NATS_SUBJECT`, default `bajkom.events`):**
- On event created/updated/cancelled/deleted, a change event is published.
- `notifications` subscriber: notifies followers (feed entry + FCM push; desktop tokens
  skipped); on `created` also notifies guests within `NEARBY_NOTIFY_RADIUS_KM` (default
  20 km) of the event; on `deleted` removes subscriptions.
- `weather` subscriber: on `created`/`updated` refreshes the event forecast.
- `search` subscriber: upserts/deletes the `search_index` document.

**Announcements (`SendAnnouncement`, internal — not exposed via HTTP; used by the chat bot):**
targets an event's followers or all known guests (`eventId` empty), stores feed entries and
pushes. Returns `{ recipients, pushed }`.

### 2.8 Weather (internal, no HTTP endpoint)

- Provider: Open-Meteo daily forecast (7 days): `weather_code`, `temperature_2m_max/min`,
  `uv_index_max`, `showers_sum`, `rain_sum`, `wind_speed_10m_max`; timezone
  `WEATHER_ZONE` (default `Europe/Sarajevo`).
- On event create/update: fetches the forecast for the event location and upserts
  `weather_forecasts` by date/coordinate.
- Event views resolve the nearest stored forecast within 5 km for the event date.

### 2.9 Chat & AI (present now; slated for removal in `REFACTOR.txt`)

- Telegram admin bot (`internal/chat`) — gated by `TELEGRAM_ENABLED`.
- Commands: `/list`, `/show <id>`, `/thumb <id>`, `/notify <id|all> <message>`,
  `/delete <id>`, `/cancel <id>`, `/help`.
- Natural-language event administration via DeepSeek planner (`internal/ai`); actions:
  `list`, `get/show`, `create/add`, `update/edit`, `delete/remove`, `cancel`,
  `thumbnail/addimage/image`, `notify/push/announce`, `help`.
- Telegram photos are stored as event images/thumbnail; natural-language announcements
  call `SendAnnouncement`.
- AI config: `DEEPSEEK_API_KEY`, `DEEPSEEK_BASE_URL`, `DEEPSEEK_MODEL`,
  `DEEPSEEK_TEMPERATURE`.

---

## 3. Runtime services & configuration

- **MongoDB** (`MONGODB_URI`, default `mongodb://bajkom:bajkom@localhost:27017/bajkom?authSource=admin`).
- **NATS** (`NATS_URL`, `NATS_SUBJECT`) — event-change broker (to be removed in refactor).
- **S3-compatible storage** (`S3_ENDPOINT`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `S3_BUCKET`,
  `S3_REGION`, `S3_PATH_STYLE_ACCESS`, `S3_PUBLIC_URL`) — media + GPX objects.
- **Open-Meteo** (`OPEN_METEO_BASE_URL`, `OPEN_METEO_TIMEOUT`, `WEATHER_ZONE`).
- **FCM push** (`FCM_ENABLED`, `FCM_PROJECT_ID`, `FCM_CREDENTIALS_FILE`).
- **Notifications** (`NEARBY_NOTIFY_RADIUS_KM`).
- **Telegram** (`TELEGRAM_ENABLED`, `TELEGRAM_BOT_TOKEN`, `TELEGRAM_ALLOWED_USER_IDS`,
  `TELEGRAM_POLL_TIMEOUT`).
- **Server/CORS/Log**: `SERVER_PORT` (8080), `CORS_ALLOWED_ORIGINS` (`*`), `LOG_LEVEL`.
- **Auth**: none currently (Keycloak is added by the refactor).

Object storage key layout:
- Images: `media/{mediaId}/original.{png|jpg|webp}`
- GPX: `routes/{routeId}/{mediaId}/original.gpx`, `preview-light.png`, `preview-dark.png`
