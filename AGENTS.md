# Agent Instructions

## Project shape

- **Project name:** koffchak — a coffee shop management system
- `backend/` is a Go GraphQL API backed by PostgreSQL. `frontend/` is an Angular app (Apollo Client + GraphQL Code Generator for the GraphQL transport).
- A tracked `pre-push` hook (`.githooks/`, installed with `task hooks:install` via `core.hooksPath`) runs `task verify` before every push; skip with `--no-verify` when needed.
- Commit messages follow the format: `<type>(<scope>): <subject>` — e.g., `feat(backend): add order cancellation`, `fix(frontend): resolve prep queue race`, `chore(deps): update go modules`.
- **Spec-Driven Development (SDD)**: Spec before code. For multi-step or user-facing work, write a short spec in `docs/superpowers/specs/` covering the problem, the desired behavior, acceptance criteria, edge cases, and what is explicitly out of scope. Implement to the spec; each acceptance criterion should map to a test. If implementation forces the design to change, update the spec in the same change so it never drifts from the code.
- **Test-Driven Development (TDD)**: Red → Green → Refactor for every behavior change. Write one failing test that expresses the next requirement (red), make it pass with the simplest correct code (green), then clean up with the suite staying green (refactor). Start every bug fix with a failing regression test, and keep tests behavioral (public surface, not internals). Backend tests are Go `*_test.go` files next to the code; frontend tests are Vitest/Angular `*.spec.ts` files. Integration tests that need PostgreSQL skip when no database is available.
- Object storage is SeaweedFS (`compose.yaml`, service `seaweedfs`, `weed mini`, S3 API on `:8333`): `my-bucket/products/` holds product images seeded from `assets/products/` via `task objects:seed` (also run as part of `task seed`). The Angular dev proxy forwards `/products/*` to the backend (generated from `BACKEND_URL` by `frontend/scripts/proxy-config.mjs`), and the backend streams them from the bucket; production hosts need the same route. `config/s3.json` carries anonymous Read plus dev-only admin credentials.
- Keep backend dependencies flowing from GraphQL resolvers to `service/` to `repository/` to generated `db/` queries. Services own business rules; `repository/` exposes the generated query rows through narrow ports.
- Put shared business types in `backend/service/types.go` and request identity helpers in `backend/utils/auth/`. `backend/db/models.go` is sqlc output and the only persistence model source; do not hand-write types in `backend/db/`.
- Protected service operations read the principal from context and check permissions there. Public menu reads and guest order creation are intentional exceptions. The bearer middleware (`backend/main.go` — `bearerMiddleware`) populates the principal from the Phase 1 JWT; protected operations work with a valid token and fail closed without one.

## Backend data and API changes

- Treat `backend/db/migrations/` as the schema source of truth and use Goose migrations for schema changes. Update sqlc queries in `backend/db/queries/`; generated `backend/db/*.sql.go` files are outputs.
- Treat `backend/graphql/schema/*.graphqls` as the GraphQL schema source of truth (split by domain). `backend/graphql/generated/generated.go` and `backend/graphql/model/models_gen.go` are generated outputs; keep resolver behavior in the matching `backend/graphql/resolver/*.resolvers.go` files.
- Money is represented as integer cents by `service.Money`; the database stores it as `NUMERIC` and generated rows expose it as a decimal string. Keep calculations decimal-safe and source prices/totals from server-side logic.
- Read `Taskfile.yml` for the canonical local development, generation, migration, seed, and build tasks. `task backend`/`task dev` default `DATABASE_URL` to the local Compose DSN (override by exporting `DATABASE_URL`); `task verify` runs the full gate (backend `go test ./...` + build; frontend tests, build, and codegen freshness). Backend-specific generator configuration lives in `backend/sqlc.yaml` and `backend/gqlgen.yml`.

## Frontend changes

- Follow the existing Angular structure under `frontend/src/` and use the scripts in `frontend/package.json` for frontend workflows.
- Keep API-facing UI behavior consistent with the GraphQL schema in `backend/graphql/schema/*.graphqls`.
- GraphQL documents live in `frontend/src/graphql/operations/*.graphql`; `frontend/src/graphql/generated/` is committed output of `npm run codegen` (from the backend SDL). `npm test` fails when generated output is stale. Never hand-edit generated files.
- Staff screens hide actions the current user cannot perform, from decoded access-token claims (`report.sales.read`, `payment.accept`, `payment.refund`, `order.read.preparation_queue`, `order.update_status`), with an authentication-only fallback when the claim is absent; the backend service layer remains the permission boundary.

## Testing (mandatory)

Every implementation ships with tests in the same change. There is no "tests later". This applies to new features, bug fixes, refactors, config/build changes that alter behavior, and any other code change that can regress. A change without tests is not done.

## Verification

- Run `task verify` only when the change can affect shipped behavior, or when you are about to declare a non-trivial change done or push it.
- While iterating, run the focused tests instead: `task backend:test`, `task frontend:test`, or a single test file (e.g. `cd backend && go test ./service -run TestName`).

## Safety

- Ask before deleting or rewriting anything you didn't create.
- Never commit secrets.
- Don't commit build output.

## Definition of done

- Tests written and committed for the change (see "Testing (mandatory)"), including a regression test for any bug fix.
- For changes that affect shipped behavior, `task verify` is green. Docs-only changes need neither tests nor `task verify` unless they describe behavior changed in the same work.
- No secrets files in the diff.

## Documentation

- `README.md` — runbook, shipped scope, product roles and permission model; `docs/plans.md` records broader product planning. Consult them when changing role behavior or product scope.
- `PRODUCT.md` — durable product truth (users, positioning, constraints, principles). Read before changing scope, positioning, or anything user-facing in a way that outlives the task.
- `DESIGN.md` — the visual design system (North Star "The Counter at Dawn"; Brewed Honey accent on Roast Stone neutrals). Read before UI work; `.impeccable/design.json` is its sidecar.
- `docs/superpowers/` is gitignored — local agent workspace with design docs and implementation plans for past phases.
- The seed is idempotent (`notes='report-demo'` rows) — `task seed` may be run repeatedly; demo accounts use password `password123`. `task unseed` removes all seed data (DB rows and the SeaweedFS bucket) — destructive in intent.
