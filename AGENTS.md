# Bajkom back-end Architecture guidelines.

Minimal, modular, low-bloat architecture for the **Bajkom** platform.

## 1. Repository Layout

```text
{root}/
├── bajkom/                # Go Backend (Echo + MongoDB + Atlas Vector Search)
│   ├── cmd/               # Entrypoints (main.go)
│   ├── infra/             # Infrastructure & platform wiring
│   │   ├── config/        # Env & app configuration
│   │   ├── dbm/           # MongoDB client, indexes, Atlas Vector Search setup
│   │   ├── platform/      # Logger, validator, Keycloak auth middleware, OTel/Prometheus
│   │   └── server/        # Echo HTTP server, graceful shutdown, Swagger mount
│   ├── internal/          # Modular business & core domains
│   ├── pkg/               # Exportable, standalone libraries (e.g., gpxutils, thumbgen)
│   └── shared/            # Common structs & helpers (Paged, CursorPaged, SearchCriteria, UUID)
└── frontend/              # Web & Android apps (Planned)
```

---

## 2. Core Principles

* **Minimal & Reusable:** Less code, minimal abstraction, no boilerplate bloat. Prefer trusted third-party libraries over custom implementations.
* **No Code Comments:** Code should be self-documenting. The **only** exception is minimal `swag` annotations in `api.go`.
* **IDs:** All entity IDs use **UUID** (`google/uuid`).
* **Storage:** **MongoDB** only (no cache layer for now). Use **MongoDB Atlas Vector Search** for semantic/vectorized search.
* **Auth & RBAC:** Validate Keycloak roles and permissions inside `api.go` on every protected endpoint using `infra/platform` middleware.
* **Logging & Observability:** Log everything; `infra/platform` controls output verbosity based on `debug` vs `production` mode. Expose **Prometheus** metrics and **Grafana** dashboards/alerting.

---

## 3. Domain Module Structure (`internal/{domain}/`)

Keep domains flat—**no subfolders** inside a domain (optional exception: a single file/subfolder strictly for `contract.go` if needed).

| File | Responsibility |
| :--- | :--- |
| `{domain}.go` | Domain struct with **public fields** (no getters). Include `Validate()` and behavior methods only when logic is complex/reusable (e.g., `Cancel()`). |
| `validator.go` | Pure functions returning `error` (e.g., `ValidateTitle(string) error`). Reused in `{domain}.Validate()` and registered globally. |
| `error.go` | Domain-specific sentinel errors (e.g., `ErrEventNotFound`, `ErrEventAlreadyCancelled`). |
| `command.go` | State-mutating service methods. Define input struct **directly above** each method (`CreateParams` → `Create()`). |
| `query.go` | Read-only service methods & MongoDB projection views (`EventSummaryView`, `EventDetailsView`). Include `Find()`, `List()`, `ListPaged()`, `ListCursorPaged()`. |
| `contract.go` | Optional interface/service accepting custom Echo context and delegating to `query.go` or `command.go`. |
| `api.go` | Echo HTTP handlers, Keycloak role/permission checks, request binding/validation, and **minimal `swag` comments** (only summary + route—no error/return spam). |
| `module.go` | Wires the domain: `RegisterRoutes()` and `RegisterValidators()` (registers `{Domain}{Field}` tags, e.g., `validate:"EventTitle"`). |

---

## 4. Query, Pagination & Search Standards

* **Shared Criteria:** All `List*` methods accept a common `shared.SearchCriteria`. Keep code minimal without restricting useful filter params.
* **Pagination (`shared/`):**
  * `ListPaged()` → Offset pagination using `shared.Paged[T]` and shared page math helpers.
  * `ListCursorPaged()` → Cursor-based pagination for infinite scroll (`shared.CursorPaged[T]`).
* **Views:** Embed projection structs directly inside `query.go` alongside the query functions that map to MongoDB.

---

## 5. Common Internal Domains

| Domain | API | Responsibility |
| :--- | :--- | :--- |
| `search` | Yes | Plug-and-play cross-domain search powered by MongoDB Atlas Vector Search. |
| `route` | No | Defines route models and GPX extraction logic (via `pkg/gpxutils`) to embed directly into other domain models. |
| `media` | No | Stores only `{ id, path, driver (default: s3), alt, mime, size }`. Embedded into other domain models. |

### Media & Thumbnails
* Always generate a **`.jpg` thumbnail** on upload using a standalone library wrapper in `pkg/` (e.g., `pkg/thumbgen`).
* Standard retrieval paths:
  * Original: `/media/{uuid}`
  * Thumbnail: `/media/{uuid}/thumbnail`

---

## 6. Swag Convention (`api.go`)

Keep handler annotations strictly minimal:

```go
// @Summary Create Event
// @Router /events [post]
func (h *Handler) Create(c echo.Context) error { ... }
```

---

## 7. Quick Checklist for New Domains

1. Add flat folder `internal/{domain}/` with `{domain}.go`, `validator.go`, `error.go`, `command.go`, `query.go`, `api.go`, `module.go`.
2. Register validators (`{Domain}{Param}`) and routes in `module.go`.
3. Enforce Keycloak role/permission checks in `api.go`.
4. Use `shared.SearchCriteria`, `shared.Paged[T]`, `shared.CursorPaged[T]`, and UUIDs.
5. Move any reusable, domain-agnostic logic into `pkg/`.
