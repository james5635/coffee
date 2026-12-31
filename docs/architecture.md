# Architecture

## 1. Overview

koffchak is a coffee shop management system made of three runtime pieces plus local infrastructure:

```text
Browser
  │
  ▼
Angular frontend (SSR, :4200 in dev)
  │  /query, /products, /login-screen  (dev proxy -> BACKEND_URL)
  ▼
Go backend (GraphQL API, default 127.0.0.1:8030)
  ├── PostgreSQL     (business data, via database/sql + pgx)
  └── SeaweedFS      (product images and files, S3 API on :8333)
```

- **Backend:** Go module `github.com/james5635/coffee/backend` in `backend/`.
- **Frontend:** Angular application in `frontend/` (Apollo Client, GraphQL Code Generator).
- **Infrastructure:** PostgreSQL 17 and SeaweedFS, started with Docker Compose (`compose.yaml`) and driven by Task (`Taskfile.yml`).

The backend is a GraphQL API built with gqlgen. The frontend talks to it over HTTP; in development the Angular dev server proxies `/query`, `/products` and `/login-screen` to the backend (see `frontend/scripts/proxy-config.mjs`).

## 2. Backend layering

Dependencies point downward. A layer may import the layers below it, never above.

```text
main.go / config.go / media.go        composition root, CLI, HTTP wiring
        │
        ▼
graphql/  (resolver)                  transport: GraphQL schema, resolvers, mapping
        │
        ▼
service/                             business rules, permissions, business types
        │
        ▼
repository/                          ports + PostgreSQL adapters
        │
        ▼
db/                                  sqlc-generated queries and row types
        │
        ▼
PostgreSQL
```

`storage/` (SeaweedFS) and `utils/` (identity, tokens, money) are leaf packages used by the layers above.

### 2.1 `backend/db/` — persistence primitives

- `migrations/` is the schema source of truth (Goose migrations).
- `queries/*.sql` holds the SQL statements, annotated for sqlc.
- `*.sql.go` and `models.go` are **generated** by sqlc (`backend/sqlc.yaml`); never hand-edit them.
- Row types mirror the database: `sql.Null*` for nullable columns, decimal strings for `NUMERIC`, plain strings for enums stored as `TEXT`.

### 2.2 `backend/repository/` — ports and adapters

- `interfaces.go` declares narrow ports consumed by services (`MenuRepository`, `OrderRepository`, `PaymentRepository`, `ReportsRepository`, `AuthRepository`, `InventoryRepository`, plus transaction-scoped `OrderTx`/`PaymentTx`).
- Adapters (`menu.go`, `orders.go`, `payments.go`, `auth.go`, `reports.go`, `inventory.go`, `store.go`) wrap generated sqlc queries, map `sql.ErrNoRows` to `ErrNotFound`, and own transaction boundaries (`WithinOrderTx`, `WithinPaymentTx`).
- Adapters return **generated `db` row types** (or small composites of them), not a parallel model. There is no `repository/models.go`.

### 2.3 `backend/service/` — business rules

- Services own validation, permissions, state machines and calculations: `AuthService`, `MenuService`, `OrderService`, `PaymentService`, `ReportsService`, `InventoryService`, `SettingsService`, `MediaService`.
- Shared business vocabulary lives next to its domain: `Money`/`TaxRate` aliases and decimal helpers in `money.go`, order views and constants in `orders.go`, report aggregates in `reports.go`, payment types in `payments.go`, menu views in `menu.go`, contracts in `contracts.go`.
- Protected operations read the caller from the context (`utils.PrincipalFromContext`) and check permissions (`requirePermission`). Public reads and anonymous customer order placement are intentional exceptions.
- The service layer is the permission boundary; the GraphQL layer never authorizes by itself.

### 2.4 `backend/graphql/` — transport

- `schema/*.graphqls` is the GraphQL schema source of truth, split by domain (`auth`, `catalog`, `orders`, `payments`, `reports`, `base`). Root `Query`/`Mutation` are declared in `base.graphqls` and extended by each domain file.
- `generated/generated.go` and `model/models_gen.go` are **generated** by gqlgen; never hand-edit.
- `resolver/*.resolvers.go` are generated per schema file (`follow-schema` layout) and contain the resolver implementations. gqlgen rewrites these files, so non-resolver helpers live in companion `*_mapping.go` files (helper functions such as `graphID`, `nullableString`, and the per-domain GraphQL mappers).
- `resolver/resolver.go` defines the dependency-injection struct (`Resolver`) that holds the services; `errors.go` maps service errors to GraphQL error codes.

### 2.5 `backend/storage/` and `backend/utils/`

- `storage` wraps the AWS SDK v2 S3 client for SeaweedFS: path-style requests, bucket creation, put/get/delete.
- `utils` holds dependency-free primitives: access principal and context helpers (`principal.go`), JWT and refresh-token helpers (`token.go`), and decimal money parsing/formatting (`money.go`). Package name is `utils`; it must not import `service` or `repository`.
- `backend/lib/` is reserved for generic, dependency-free helpers if `utils` no longer fits.

### 2.6 `backend/cmd/` and the root command

- `main.go` builds the cobra root command (`koffchak`) with `--host`/`--port` flags, opens the database, wires services and resolvers, and starts Gin.
- `config.go` resolves the listen address with precedence **flag > environment > default** (`BACKEND_HOST`/`BACKEND_PORT`, defaults `127.0.0.1:8030`).
- `media.go` serves public media at `/products/*` and `/login-screen/*` from SeaweedFS (same handler, per-prefix).
- `cmd/seed/` is a separate `main` package that seeds demo data through the service layer.

## 3. Request flow

Example: a GraphQL query.

```text
POST /query
  │
  ├─ bearerMiddleware (main.go)
  │    verifies the access token, stores the principal in the context
  │
  ├─ gqlgen handler (graphqlHandler)
  │    parses the document, executes against generated/generated.go
  │
  ├─ resolver (graphql/resolver)
  │    converts GraphQL input, calls a service, maps the result
  │
  ├─ service
  │    checks permission and business rules
  │
  ├─ repository adapter
  │    runs generated sqlc queries inside (optional) transactions
  │
  ▼
PostgreSQL
```

Errors from the service layer are converted by `resolver.ErrorPresenter` into GraphQL errors with a stable `extensions.code` (for example `FORBIDDEN`, `NOT_FOUND`, `INVALID_STATE`, `INSUFFICIENT_BALANCE`, `BAD_USER_INPUT`).

A refresh-token cookie is issued or cleared by inspecting the buffered GraphQL response (`refreshCookieAction` in `main.go`).

Media flow: `GET /products/<name>` → `mediaHandler` → `storage.Store.Get("products/<name>")` → SeaweedFS. Login-screen images use the same handler under `login-screen/`; writes happen through `MediaService` during seeding (and admin uploads via `LoginScreenService`).

## 4. Frontend

```text
frontend/src/app/
├── auth/       # guard and auth flow
├── layout/     # workspace shell
├── pages/      # login, menu, order, prep, payments, reports, ...
├── services/   # Apollo GraphQL service, auth state, order service
└── utils/      # money, payments, jwt, product errors
```

- GraphQL documents live in `src/graphql/operations/*.graphql`; `src/graphql/generated/` is committed output of `pnpm run codegen` (schema read from `backend/graphql/schema/*.graphqls`).
- The access token is kept in memory; the refresh token is an HttpOnly cookie.
- Staff screens hide actions the user lacks permission for, but the backend remains the boundary.
- SSR is enabled (`src/server.ts`, `src/main.server.ts`).

## 5. Data and configuration

| Concern | Representation |
| --- | --- |
| Money | `service.Money` (int64 cents) in Go; `NUMERIC` as decimal strings in generated rows; GraphQL exposes decimal strings |
| Tax rate | `service.TaxRate` (five-decimal scale, 100000 = 100%) |
| Time | stored UTC, displayed in the shop timezone |
| IDs | GraphQL `ID` strings; internal int64 sequence |
| Enums | `TEXT` with `CHECK` constraints in PostgreSQL; string constants in Go |

Configuration is environment-first (`backend/config.go`, `storage.ConfigFromEnv`), documented in `.env.example`. The frontend dev proxy reads `BACKEND_URL` when `pnpm start` runs.

## 6. Code generation pipeline

```text
db/migrations/*.sql ──┐
                     ├─ sqlc ──► db/models.go, db/*.sql.go
db/queries/*.sql  ───┘

graphql/schema/*.graphqls ── gqlgen ──► graphql/generated/generated.go,
                                        graphql/model/models_gen.go,
                                        graphql/resolver/*.resolvers.go

graphql/schema/*.graphqls + src/graphql/operations/*.graphql
        └─ graphql-codegen ──► src/graphql/generated/{schema,graphql}.ts
```

Generated files are committed and must never be edited by hand. Regeneration commands are listed in [development-workflow.md](development-workflow.md).

## 7. Testing

- Backend: Go tests next to the code. Repository and seeder integration tests connect to the local PostgreSQL and **skip** when it is unavailable.
- Frontend: Vitest/Angular specs (`*.spec.ts`).
- `task verify` runs checks, tests and builds for both sides; the pre-push hook enforces it.

## 8. Design decisions and trade-offs

- **No separate `domain` package.** Business types live in `service`; repository adapters return generated `db` rows. This keeps the dependency direction simple (`service → repository → db`). A `domain` package would be needed only if the repository itself had to return domain entities.
- **Schema split by domain** keeps each GraphQL file and its generated resolver file small.
- **Mapping helpers are separate from generated resolver files** because gqlgen discards non-resolver code when regenerating.
- **Generated code is committed** so reviews show API and query changes.
- **Money is integer cents in business code** to avoid floating point.

Conventions for agents and contributors are in [`AGENTS.md`](../AGENTS.md); workflows in [development-workflow.md](development-workflow.md).
