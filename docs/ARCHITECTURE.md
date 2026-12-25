# Tokoku architecture

| | |
|---|---|
| **Status** | Living document, updated as the project grows |
| **Last updated** | 25 Dec 2026 |
| **Owner** | aliefadha |
| **Scope** | Tokoku – MVP (Linear project P-ENG-5) |
| **Linear copy** | "Tokoku architecture" document on the Tokoku – MVP project (kept identical) |

## 1. Overview

Tokoku is a single company's online store: one company sells its own products to buyers, and its staff manage products and orders from an admin area. It is not a multi-seller marketplace.

"Tokoku" is a placeholder name. The codebase is meant to be reused for other companies, so anything store-specific (name, branding, currency, payment keys) belongs in configuration, never in code.

The system has two kinds of users:

- **Buyers** browse products, check out and track orders on the storefront.
- **Admins** manage products, stock and orders in the admin area.

## 2. System overview

```mermaid
flowchart LR
    B[Browser] --> W["SvelteKit web app<br/>storefront + admin<br/>:5173"]

    subgraph services["Go services"]
        C["catalog<br/>:8080"]
        I["identity"]
        V["inventory"]
        O["ordering"]
        P["payment"]
        N["notification"]
    end

    W -->|"HTTP, server side"| C
    W -.-> I & V & O & P

    C --> CDB[("tokoku_catalog")]
    I -.-> IDB[("tokoku_identity")]
    V -.-> VDB[("tokoku_inventory")]
    O -.-> ODB[("tokoku_ordering")]
    P -.-> PDB[("tokoku_payment")]
    P -.-> GW["Payment gateway<br/>to be decided"]
    N -.-> EM["Email provider<br/>to be decided"]

    classDef planned stroke-dasharray: 5 5
    class I,V,O,P,N,IDB,VDB,ODB,PDB,GW,EM planned
```

**Solid** boxes and lines exist today; **dashed** ones are planned. Each service owns its database, and no service reads another's. How services talk to each other (HTTP, gRPC or events) is not decided yet (§11), so the diagram shows no service-to-service lines; the notification service will be triggered by ordering once that is decided.

- The browser only talks to the **SvelteKit app**. SvelteKit calls the Go services **from the server**, so services are never exposed to the internet, need no CORS setup, and secrets never reach the browser.
- Each backend capability is a **Go microservice** with **its own PostgreSQL database**.
- When a service is down, the web app degrades gracefully: the storefront shows a friendly error page and the admin area shows the service as unavailable, instead of crashing.

Today only the `catalog` service exists, as a skeleton with a health check. Each other service is added when the issue that needs it starts (see §5).

## 3. Tech stack

| Layer | Choice |
|---|---|
| Frontend | SvelteKit (Svelte 5, runes mode), TypeScript, pnpm, Node.js 22 |
| Backend | Go 1.26, standard library HTTP router, one module per service |
| Database | PostgreSQL 18, accessed with `pgx` (connection pool) |
| Local infrastructure | Docker Compose |
| Source control and CI | GitHub, GitHub Actions |
| Project management | Linear (team ENG, two-week cycles) |
| Hosting | To be decided |
| Payment gateway | To be decided in milestone 2 (for example Midtrans or Xendit) |

## 4. Repository layout

One monorepo holds the frontend, every service and the local infrastructure.

```
tokoku/
├── .githooks/commit-msg      Commit message check (Conventional Commits)
├── .github/workflows/        CI: the Conventional Commits check
├── compose.yaml              Local PostgreSQL
├── docs/                     This document
├── services/                 Backend, one folder per Go service
│   └── catalog/
│       ├── main.go
│       ├── go.mod, go.sum    Its own Go module
│       └── .env.example      Template for its local settings
└── web/                      SvelteKit app
    └── src/
        ├── lib/server/       Server-only code (service addresses, later secrets)
        └── routes/
            ├── (storefront)/ Buyer pages, served at /
            └── admin/        Admin pages, served at /admin
```

**Inside a service.** A service starts as a single `main.go`. When it gets real features, it grows into:

```
services/<name>/
├── main.go          Starts the service: config, database, routes
├── internal/        Code only this service can import (Go enforces it)
│   ├── <feature>/   For example product/: handlers, storage, types
│   └── platform/    Shared plumbing: database, config
└── migrations/      SQL that creates and changes its tables
```

**Adding a service:**

1. Create `services/<name>/` with its own `go.mod` (`github.com/aliefadha/tokoku/services/<name>`).
2. Give it the next free port and, if it stores data, its own database (§6).
3. Add `GET /api/health` that checks its database (§8).
4. Add a `.env.example` and run steps to the README, and update §5 and §7 of this document.

## 5. Services

| Service | Responsibility | Port | Database | Created in | Status |
|---|---|---|---|---|---|
| catalog | Products, variants, categories | 8080 | `tokoku_catalog` | ENG-64 (skeleton), ENG-41 (first features) | Skeleton |
| identity | Admin login, later buyer accounts | TBD | `tokoku_identity` | ENG-40 | Planned |
| inventory | Stock levels and reservations | TBD | `tokoku_inventory` | ENG-44 / ENG-60 | Planned |
| ordering | Cart, checkout, orders, fulfilment | TBD | `tokoku_ordering` | Milestone 2 | Planned |
| payment | Gateway, payment page, results | TBD | `tokoku_payment` | Milestone 2 | Planned |
| notification | Order emails | TBD | none planned | Milestones 2–3 | Planned |

## 6. Data and databases

- **One database per service** (decision D2). Locally, all databases run on one PostgreSQL server started by `compose.yaml`.
- A service connects **only to its own database**. Data owned by another service is requested through that service's API, never read from its tables.
- Database names follow `tokoku_<service>`.
- Each service will manage its own schema with SQL migrations in `services/<name>/migrations/`, starting with ENG-41.
- **Access:** today catalog connects as the PostgreSQL admin user. When the second service is added, an init script will create one user per database, so each service can only reach its own data.

**Data model.** The entity-relationship diagram is written during ENG-41 (Product, Variant, Category) and extended in milestone 2 (Cart, Order, Payment) and milestone 3 (buyer accounts).

## 7. Configuration and environments

Services read their settings from **environment variables**. Locally, each service loads them from a `.env` file in its own folder. `.env` is never committed; `.env.example` documents every variable with safe local values. A variable already set in the shell takes precedence over `.env`.

| Component | Setting | Local value |
|---|---|---|
| web | Port | 5173 |
| catalog | Port | 8080 |
| catalog | `DATABASE_URL` (required) | `postgres://tokoku_admin:…@127.0.0.1:5435/tokoku_catalog?sslmode=disable` |
| PostgreSQL | Port | 5435 on the host (5432 in the container), bound to `127.0.0.1` only |

PostgreSQL uses host port 5435 so it doesn't clash with a locally installed PostgreSQL. The local password in `compose.yaml` is for development only.

**Production** is not set up yet. Before the first deployment: choose hosting, store secrets in the host's secret manager (not `.env` files), use real credentials with `sslmode=require`, and move the web app's catalog address (currently hardcoded in `web/src/lib/server/catalog.ts`) into an environment variable.

**Reusing Tokoku for another company.** The name currently appears in the Go module paths, the database names and user, and the docs. Store-specific settings will be added as configuration, so setting up a new company is a configuration change, not a code change.

## 8. API conventions

These apply to every service, so the web app can treat all services the same way (decision D3).

**URLs.** Every endpoint starts with `/api/`. Collections use plural nouns, IDs go in the path, and the action is the HTTP method:

| Action | Request |
|---|---|
| List | `GET /api/products` |
| Get one | `GET /api/products/{id}` |
| Create | `POST /api/products` |
| Update | `PATCH /api/products/{id}` |
| Delete | `DELETE /api/products/{id}` |
| Nested | `POST /api/products/{id}/variants` |

**Responses.** JSON with `Content-Type: application/json`.

- Field names are `snake_case` (`cost_price`, `created_at`).
- Lists are always arrays, `[]` when empty, never `null`.
- Money is an **integer in whole rupiah** (`"price": 150000`), never a float.
- Times are ISO 8601 / RFC 3339 strings in UTC (`"2026-12-25T07:00:00Z"`).
- Internal fields such as cost price are never included in buyer-facing responses.

**Errors.** Every error uses one shape. `code` is stable and meant for code; `message` is meant for people. Stack traces, SQL and other internals are logged, never returned.

```json
{ "error": { "code": "validation_failed", "message": "Price must be greater than zero." } }
```

| Status | Used for |
|---|---|
| 200 / 201 / 204 | Success / created / success with no body |
| 400 | Malformed request |
| 401 / 403 | Not logged in / not allowed |
| 404 | Not found |
| 409 | Conflicts with existing data (for example a duplicate SKU) |
| 422 | Well-formed but invalid (for example a negative price) |
| 500 | Unexpected error |
| 503 | A dependency, such as the database, is unavailable |

**Health checks.** Every service exposes `GET /api/health`: `200 {"status":"ok"}` when the service and its database work, `503` when a dependency is down. It pings the database, so "healthy" means the service can actually do its job.

*Current gap: the health check's 503 still returns plain text; it moves to the error shape when the shared error helper is written in ENG-41.*

## 9. Development workflow

1. Pick a Linear issue and move it to In Progress.
2. Branch from `main` using the issue's branch name from Linear (for example `alifadha/eng-41-create-a-product`). The issue ID links the branch and PR to the issue.
3. Commit using **Conventional Commits** without a scope: `type: description`, with types `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`.
4. Open a pull request with a Conventional Commit title and review the diff.
5. **Squash and merge.** The PR title becomes the single commit on `main`. Delete the branch.
6. Mark the issue Done only when its whole "Done when" list is met, not merely when code merges.

**Enforcement.** `main` is protected and only accepts pull requests whose checks pass. The commit message rule is checked locally by `.githooks/commit-msg` (enable once per clone with `git config core.hooksPath .githooks`) and on GitHub by the required *Conventional Commits* check, which validates the PR title and every commit.

**Code style.** Go code is formatted with `gofmt` and handles every error. The web app is formatted with Prettier and checked with `pnpm lint` and `pnpm check`. Data is fetched in `+page.server.ts`, never from the browser. Documentation is updated in the same pull request as the code it describes.

## 10. Decisions

### D1. Backend as Go microservices (21 Dec 2026)

- **Decision:** build the backend as Go microservices, with a SvelteKit frontend.
- **Alternative considered:** a modular monolith, one Go application with strict module boundaries. It is simpler to build and run, and can be split into services later.
- **Reasons:** the project is a deliberate way to learn microservices in practice. Separate services can also be deployed and scaled independently, for example scaling the catalog for browsing traffic without touching payments.
- **Consequences:**
  - More setup and operations work per service (build, run, deploy, monitor), so services are created only when an issue needs them, starting with catalog.
  - Stock reservation spans ordering, inventory and payment, so it cannot be one database transaction. The coordination approach (for example a saga with events) must be decided before ENG-60 Hold stock while I pay.
  - How services communicate must be decided before the second service is created (ENG-40).

### D2. PostgreSQL, one database per service (25 Dec 2026)

- **Decision:** each service owns its own PostgreSQL database. For now, all of them run on one PostgreSQL server.
- **Alternative considered:** one shared database with a schema per service. It is simpler to operate, but services can quietly start depending on each other's tables.
- **Reasons:** keep services independent and avoid coupling through tables. Without shared tables, a service can change its schema without coordinating with others, which removes a whole class of unnecessary complexity as the system grows.
- **Consequences:**
  - No joins across services; data from another service comes through its API (or, later, events).
  - Each database is added only when its service is created.
  - Per-service database users are added with the second service.
  - A database can later move to its own server by changing only its connection string.

### D3. Shared API conventions (25 Dec 2026)

- **Decision:** all services follow the conventions in §8: REST-style URLs under `/api/`, `snake_case` JSON, money as integer rupiah, ISO 8601 UTC times, and one error shape.
- **Reasons:** the web app talks to many services; shared conventions make them behave like one API and avoid per-service special cases. Integer money avoids floating-point rounding errors.
- **Consequences:** existing endpoints are aligned in ENG-41, when the first real endpoints are built.

### D4. Conventional Commits and squash merges (25 Dec 2026)

- **Decision:** commit messages and PR titles follow Conventional Commits, enforced locally and in CI; pull requests are squash-merged.
- **Reasons:** a readable, consistent history on `main` with one commit per issue, which is easy to scan and revert. Enforcing it in CI means a mistake can't slip through.
- **Consequences:** branch commits must also pass the check; the required check blocks merging until they do.

## 11. Open questions and planned sections

| Topic | Decide or write by |
|---|---|
| Data model (ERD) | ENG-41 Create a product |
| Service-to-service communication (HTTP, gRPC or events) | Before ENG-40 Admin login |
| Stock reservation coordination (for example a saga) | Before ENG-60 Hold stock while I pay |
| Payment flow (sequence diagram) and gateway choice | When ENG-52 Pay for an order is planned |
| Testing strategy and CI checks | When the first tests are added |
| Hosting and deployment | Before the first deployment |
