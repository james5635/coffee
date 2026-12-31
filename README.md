# koffchak

Coffee shop management system: Go GraphQL API, PostgreSQL storage, and an Angular frontend.

## Stack

- **Backend:** Go, gqlgen, Gin, `database/sql` with pgx, sqlc, Goose
- **Frontend:** Angular 22, Apollo Client, GraphQL Code Generator
- **Storage:** SeaweedFS (S3-compatible) for product images
- **Tooling:** Docker Compose, Task

## Quick start

Requires Docker Compose, [Task](https://taskfile.dev/), Go matching [`backend/go.mod`](backend/go.mod), and Node.js/pnpm.

```sh
task bootstrap   # install backend/frontend deps + git hooks
task infra-up    # start Postgres + SeaweedFS
task seed        # migrations + demo data + product images
task dev         # backend :8030 + frontend :4200
```

Open [http://localhost:4200](http://localhost:4200). The GraphQL endpoint is [http://127.0.0.1:8030/query](http://127.0.0.1:8030/query) with the playground at [http://127.0.0.1:8030](http://127.0.0.1:8030).

Configuration: copy [`.env.example`](.env.example) to `.env`. The backend listen address resolves as `--host`/`--port` flags > `BACKEND_HOST`/`BACKEND_PORT` > `127.0.0.1:8030`. `DATABASE_URL` defaults to `postgres://coffee:coffee@localhost:5432/coffee?sslmode=disable`. The API has no built-in configuration fallbacks: `BACKEND_HOST`, `BACKEND_PORT`, `DATABASE_URL`, `JWT_SECRET`, `JWT_ISSUER`, `JWT_AUDIENCE`, `ID_SECRET`, `S3_ENDPOINT`, `S3_BUCKET`, `AWS_REGION`, `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY` must all be set (from `.env`, flags for host/port, or the process environment), otherwise startup logs an error and exits.

## Demo accounts

Created by `task seed`. Every account uses the password **`password123`**.

| Email | Role |
| --- | --- |
| `admin@coffee.local` | Admin |
| `cashier@coffee.local` | Cashier |
| `barista@coffee.local` | Barista |
| `customer@coffee.local` | Customer |

## API

The schema lives under [`backend/graphql/schema/`](backend/graphql/schema/) (split by domain). Implemented operations:

- Public menu browsing: categories, available products, modifier groups.
- Customer order placement (anonymous or authenticated); prices, line totals, and tax are computed server-side and snapshotted.
- Preparation of accepted orders and validated order status transitions.
- Offline payment/refund recording against order balances (records events; does not charge cards).
- Auth: `login`, `refreshToken`, `logout` (in-memory access token, HttpOnly refresh cookie).
- Staff sales reports (`salesSummary`), gated by `report.sales.read`.

Protected operations read the principal from the request context and fail closed without one; public menu reads and anonymous customer ordering are intentional exceptions. Inventory and staff administration workflows are not implemented yet.

## Common tasks

```sh
task verify         # full gate: check + test + build
task test           # backend + frontend test suites
task build
task generate       # regenerate sqlc code
task migrate        # apply Goose migrations
task seed           # migrations + demo data + object storage assets
task infra-up       # start Postgres + SeaweedFS
task infra-down     # stop them (volumes kept)
task deploy:api     # build and start the production stack (deploy/compose.yaml)
task deploy:migrate # apply Goose migrations to the deployed database
task deploy:seed    # seed demo data and product images
```

## Structure

```text
backend/
├── cmd/seed/    # Go seeder (demo data + product images)
├── db/          # migrations, SQL queries, generated sqlc code
├── graphql/     # GraphQL schema, generated code/models, resolvers
├── repository/  # PostgreSQL adapters and transaction-scoped ports
├── service/     # workflows, permissions, business types
├── storage/     # SeaweedFS (S3) object storage
└── utils/       # principal and token helpers
frontend/src/    # Angular app (pages, services, GraphQL documents)
```

Resolvers translate GraphQL inputs/outputs, services enforce business rules and permissions, repositories run the generated sqlc queries. Money is integer cents (`service.Money`) and is stored as `NUMERIC`.

## Deployment

`Jenkinsfile` drives deployment: install tools with `mise install` (versions in [`mise.toml`](mise.toml), including `goose`), then `task install`, `task check`, `task test`, `task build`, `task deploy:api`, `task deploy:migrate`, and optionally `task deploy:seed` (when `SEED_DEMO=true`). `task build` produces the static Go API binary (`backend/coffee-api`) and the Angular SSR bundle (`frontend/dist/frontend`); [`backend/Dockerfile`](backend/Dockerfile) and [`frontend/Dockerfile`](frontend/Dockerfile) are runtime-only and package those prebuilt artifacts (plus production pnpm dependencies) without compiling in Docker.

`task deploy:api` builds those runtime images and starts [`deploy/compose.yaml`](deploy/compose.yaml) (Postgres and SeaweedFS published for host-side tooling, backend, Angular SSR frontend, and Caddy on `:80`/`:443`). `task deploy:migrate` runs the mise-managed `goose` CLI and `task deploy:seed` runs `go run ./cmd/seed` to insert demo users (password `password123`), catalog, product images and orders. Both tasks run in the Jenkins container and reach Postgres and SeaweedFS via the internal Compose bridge at `docker:5432` and `docker:8333` (the `docker:dind` service hostname), so those ports are not published to the host. The deploy stack uses a separate `coffee-deploy` project so it never collides with the dev stack, and reads `.env` via `Taskfile.yml`; set real `POSTGRES_PASSWORD`, `JWT_SECRET`, `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY` on the Jenkins agent before deploying. Set `SERVER_NAME` to a domain for Caddy automatic HTTPS (Angular SSR's `NG_ALLOWED_HOSTS` follows it automatically), and keep `GIN_MODE=release` so the refresh cookie is `Secure` (plain HTTP testing needs `GIN_MODE=debug`). `compose.yaml` runs only local Postgres and SeaweedFS; the backend and frontend run on the host via `task dev`.

## Notes

- Product images are embedded in the Go seeder (`backend/cmd/seed/images/`), uploaded to `my-bucket/products/`, and served through the backend at `/products/*`. Login-screen backdrop photos are seeded the same way under `login-screen/` (first becomes active) and served at `/login-screen/*`; admins manage them from the **Login Screen** sidebar entry. [`config/s3.json`](config/s3.json) holds dev-only credentials (anonymous read; `admin/secret` for signed writes).
- After schema changes: `cd backend && go run github.com/99designs/gqlgen generate`. After query changes: `task generate`.
- The seed is idempotent (`task seed` can be run repeatedly).

## Documentation

Top-level guides in [`docs/`](docs/):

| File | What it covers |
| --- | --- |
| [`docs/architecture.md`](docs/architecture.md) | Runtime pieces, backend layering, request flow, data/configuration, code generation pipeline, testing and design decisions. |
| [`docs/functional-requirements.md`](docs/functional-requirements.md) | Product requirements (`FR-*`): actors, access matrix and what each module must do. |
| [`docs/business-rules.md`](docs/business-rules.md) | Authoritative invariants (`BR-*`) and their test mappings; wins when a requirement and a rule disagree. |
| [`docs/diagram.md`](docs/diagram.md) | Mermaid diagrams: data flow (DFD), UML use cases for the four roles, and entity–relationship (ERD) schema. |
| [`docs/development-workflow.md`](docs/development-workflow.md) | Setup, environment configuration, daily loop, Task reference, SDD/TDD, generated files, commits and troubleshooting. |
| [`docs/web-ui.md`](docs/web-ui.md) | Angular frontend stack, structure, routes/access, screens, auth/session model, styling conventions and testing expectations. |

Conventions (SDD/TDD, commit format) are in [`AGENTS.md`](AGENTS.md), durable product truth in [`PRODUCT.md`](PRODUCT.md), and the visual system in [`DESIGN.md`](DESIGN.md). `docs/superpowers/` is a gitignored local workspace for design docs, specs and plans.

## License

[MIT](LICENSE)
