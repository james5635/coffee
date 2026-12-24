# Development Workflow

How to set up, change, test and ship code in this repository. Architecture is described in [architecture.md](architecture.md); conventions are in [`AGENTS.md`](../AGENTS.md).

## 1. Prerequisites

- Go matching [`backend/go.mod`](../backend/go.mod)
- Node.js and pnpm (Angular CLI is a project dependency)
- Docker with Compose (PostgreSQL + SeaweedFS)
- [Task](https://taskfile.dev/) (`go-task`)
- `goose` (migrations) and `sqlc` (query generation) for backend data changes

## 2. First-time setup

```sh
task bootstrap   # install backend/frontend deps + git hooks (pre-push runs task verify)
task infra-up    # start PostgreSQL and SeaweedFS
task seed        # apply migrations, seed demo data, upload product images
task dev         # run backend (:8030) and frontend (:4200)
```

Open http://localhost:4200. The GraphQL playground is at http://127.0.0.1:8030.

Demo accounts (all with password `password123`): `owner@coffee.local`, `manager@coffee.local`, `cashier@coffee.local`, `barista@coffee.local`, `customer@coffee.local`.

## 3. Environment configuration

Copy `.env.example` to `.env` and adjust values. The root `Taskfile.yml` loads `.env` (`dotenv`), and `pnpm start` reads it via `--env-file-if-exists`.

- Backend listen address: `--host`/`--port` flags > `BACKEND_HOST`/`BACKEND_PORT` > `127.0.0.1:8030`.
- `BACKEND_URL` is the target of the frontend dev proxy (`/query` and `/products`).
- `DATABASE_URL` defaults to `postgres://coffee:coffee@localhost:5432/coffee?sslmode=disable`.
- SeaweedFS credentials: `S3_ENDPOINT`, `S3_BUCKET`, `AWS_REGION`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` (dev-only, see `config/s3.json`).

`.env` is gitignored; never commit secrets.

## 4. Daily loop

1. Start infrastructure once: `task infra-up`.
2. Run both apps: `task dev` (or `task backend:dev` / `task frontend:dev` separately).
3. Make a small change, run focused tests, repeat.
4. Run `task verify` before declaring the change done or pushing.

## 5. Task reference

Root tasks (`task --list-all`):

| Task | Purpose |
| --- | --- |
| `dev` | Run backend and frontend |
| `install` | Install backend and frontend dependencies |
| `build` / `clean` | Build both / remove build outputs |
| `test` / `check` / `verify` | Both test suites / vet + typecheck / check + test + build |
| `generate` | Run sqlc |
| `migrate` / `rollback` | Apply/roll back Goose migrations |
| `seed` | Migrate, then run the Go seeder (demo data + product images) |
| `postgres` / `seaweedfs` / `infra-up` / `infra-down` | Local infrastructure |
| `bootstrap` | Install dependencies + git hooks |
| `hooks:install` | Install the tracked pre-push hook |

Namespaced tasks: `backend:{dev,build,install,generate,test,check}`, `frontend:{dev,build,install,test,check}`.

## 6. Testing

- Backend: `task backend:test` (or `cd backend && go test ./...`).
- Frontend: `task frontend:test` (runs `codegen:check` first, then Vitest).
- Focused runs:
  ```sh
  cd backend && go test ./service -run TestBuildReportPlan
  cd frontend && npx ng test --watch=false --include='src/app/pages/order/order.component.spec.ts'
  ```
- Integration tests that need PostgreSQL skip automatically when no database is reachable. With `task infra-up` running, they exercise the real database.

## 7. Verification and the pre-push hook

`task verify` = `task check` (Go vet, TypeScript typecheck) + `task test` + `task build`.

Run it when the change affects shipped behavior or before calling a non-trivial change done. The tracked `.githooks/pre-push` hook runs it on every push; bypass with `git push --no-verify` only in an emergency.

## 8. SDD and TDD

- **Spec first** for multi-step or user-facing work: write a short spec (problem, behavior, acceptance criteria, edge cases, out of scope) in `docs/superpowers/specs/`.
- **Test first** for every behavior change: red (one failing test) → green (simplest correct code) → refactor with the suite green.
- Bug fixes start with a failing regression test.
- Keep tests behavioral (public surface), not tied to internals.

## 9. Recipes

### Change the database schema

```sh
# 1. add a Goose migration in backend/db/migrations/
# 2. update queries in backend/db/queries/*.sql
task generate           # sqlc -> backend/db/*.sql.go + models.go
task migrate
```

Then update repository ports/adapters, services, resolvers and tests.

### Change the GraphQL API

```sh
# 1. edit the domain file in backend/graphql/schema/*.graphqls
cd backend && go run github.com/99designs/gqlgen generate
```

Implement the resolver in `graphql/resolver/*.resolvers.go` (helpers go in `*_mapping.go`, because gqlgen rewrites the resolver files), then regenerate the frontend:

```sh
cd frontend && pnpm run codegen   # commit src/graphql/generated/
```

### Add a service operation

1. Add the port method to `backend/repository/interfaces.go` and the adapter.
2. Add the query to `backend/db/queries/` and run `task generate` if needed.
3. Implement the service method with validation and a permission check (`requirePermission`).
4. Expose it in `graphql/schema/*.graphqls`, regenerate, and implement the resolver.
5. Add tests for the rule (service) and the mapping (resolver).

### Change the seed data

Seeding goes through the service layer (`backend/cmd/seed/seed.go`). Extend the relevant service, then the seeder's orchestration. Run `task seed` (it requires the local database and SeaweedFS).

### Frontend change

1. Add/update the operation in `frontend/src/graphql/operations/`.
2. `pnpm run codegen`.
3. Implement the component/service change and its `*.spec.ts` test.

## 10. Generated files (never edit by hand)

| Command | Output |
| --- | --- |
| `task generate` (sqlc) | `backend/db/models.go`, `backend/db/*.sql.go` |
| `gqlgen generate` | `backend/graphql/generated/generated.go`, `backend/graphql/model/models_gen.go`, `backend/graphql/resolver/*.resolvers.go` |
| `pnpm run codegen` | `frontend/src/graphql/generated/*.ts` |

## 11. Commits

- Format: `<type>(<scope>): <subject>` (e.g. `feat(backend): add order cancellation`).
- Keep commits focused; include tests in the same commit.
- Never commit secrets or build output.

## 12. Definition of done

- Tests written and committed, including a regression test for bug fixes.
- `task verify` green for behavior changes.
- Docs updated when behavior, schema or workflows changed.
- No secrets or generated build artifacts in the diff.

## 13. Troubleshooting

| Symptom | Fix |
| --- | --- |
| `connect to database: connection refused` | `task infra-up` (Postgres container must publish 5432) |
| Frontend requests hit the wrong backend | Set `BACKEND_URL` in `.env`, then restart `pnpm start` (the proxy config is generated on start) |
| `undefined: ...` after adding resolver helpers | Helpers must live in `*_mapping.go`, not in generated `*.resolvers.go` |
| Port already in use | `--port` flag or `BACKEND_PORT` |
| Stale GraphQL types in the frontend | `pnpm run codegen` |
| Codegen check fails in `pnpm test` | Regenerate and commit the frontend generated files |
