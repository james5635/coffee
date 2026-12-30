# Agent Instructions — koffchak

Coffee shop management system. Go GraphQL API on PostgreSQL, Angular frontend.

## Quick reference

| Need | Command |
|---|---|
| Full gate (vet, tests, build, codegen freshness) | `task verify` |
| Backend tests (focused) | `task backend:test`, or `cd backend && go test ./service -run TestName` |
| Frontend tests (focused) | `task frontend:test` |
| Run backend / full dev stack | `task backend:dev` / `task dev` (`DATABASE_URL` defaults to the Compose DSN; export to override) |
| Apply migrations | `task migrate` |
| Seed demo data (idempotent) | `task seed` |
| Install git hooks | `task hooks:install` |
| Regenerate frontend GraphQL types | `pnpm run codegen` (in `frontend/`) |

`Taskfile.yml` is canonical for every other dev, generation, migration, seed and build task. Read it before inventing a command.

## Layout

- `backend/` — Go API. `frontend/` — Angular app (Apollo Client + GraphQL Code Generator).
- `compose.yaml` — local services, including `seaweedfs` (`weed mini`, S3 API on `:8333`).
- `docs/` — requirements and plans (see [Documentation](#documentation)).
- `.githooks/` — tracked `pre-push` hook; runs `task verify` before every push. Skip with `--no-verify` when needed.

## Architecture

### Backend layering

Dependencies flow one way:

```
GraphQL resolvers → service/ → repository/ → generated db/ queries
```

- Services own business rules. `repository/` exposes generated query rows through narrow ports.
- Business types live beside their domain in `backend/service/` (per-domain files, no shared `types.go`). Request identity helpers live in `backend/utils/`.
- `backend/db/models.go` is sqlc output and the only persistence model source. Never hand-write types in `backend/db/`.

### Roles and access

- Exactly four roles: `admin`, `cashier`, `barista`, `customer` (BR-GEN-01). Permissions come from database role grants and are carried in the access-token principal.
- Terminology: use **Customer** for the fourth role and for anonymous menu browsing/ordering actors everywhere (docs, diagrams, UI copy, comments). Never use "Guest" or "Customer / Guest".
- Protected service operations read the principal from context and check permissions there. They fail closed without a valid token.
- `bearerMiddleware` (`backend/main.go`) populates the principal from the JWT.
- Anonymous access is limited to the public catalog: active categories, available products, prices, customizations (BR-ACC-04).

### Object storage

- Product images live in `my-bucket/products/`, uploaded by the Go seeder (`backend/cmd/seed`) as part of `task seed`.
- The backend streams them from the bucket. The Angular dev proxy forwards `/products/*` to the backend (generated from `BACKEND_URL` by `frontend/scripts/proxy-config.mjs`). Production hosts need the same route.
- `config/s3.json` carries anonymous Read plus dev-only admin credentials.

## Backend rules

**Schema and generated code**

- `backend/db/migrations/` is the schema source of truth. Change schema with Goose migrations.
- Edit sqlc queries in `backend/db/queries/`. `backend/db/*.sql.go` is generated output.
- `backend/graphql/schema/*.graphqls` (split by domain) is the GraphQL source of truth. `generated/generated.go` and `model/models_gen.go` are generated. Resolver behavior goes in the matching `backend/graphql/resolver/*.resolvers.go`.
- Generator config: `backend/sqlc.yaml`, `backend/gqlgen.yml`.

**Data representation**

- Money is integer cents via `service.Money`. The DB stores `NUMERIC`; generated rows expose a decimal string.
- Stock quantities are thousandths (`quantity3`).
- Never use floating point for money, quantities or tax.
- Reports use the shop timezone for period boundaries. Date-only tables (expenses) compare against shop-local calendar dates.

**Identity and security**

- Public GraphQL IDs are opaque, tamper-evident tokens: render with `graphID` (`utils.EncodeID`), parse with `parseGraphID` (`utils.DecodeID`). Never expose internal sequence numbers. Human-readable order numbers are the deliberate exception. Authorization never relies on an ID value.
- Passwords: Argon2id via `utils.HashPassword`, verified with `utils.VerifyPassword` (also accepts legacy bcrypt and rehashes on login). Never store, log or return plaintext.

**Business rules**

- Privileged mutations (users, roles, prices, promotions, settings, stock adjustments, refunds, forced completion) write their audit entry in the same transaction as the change, using the `*WithAudit` repository methods (BR-AUD-01).
- Payment methods are cash and QR. The payment service accepts only methods enabled in shop settings (BR-PAY-01).

## Frontend rules

- Follow the existing structure under `frontend/src/`; use the scripts in `frontend/package.json`.
- Keep UI behavior consistent with `backend/graphql/schema/*.graphqls`.
- GraphQL documents live in `frontend/src/graphql/operations/*.graphql`. `frontend/src/graphql/generated/` is committed output of `pnpm run codegen` (from the backend SDL). `pnpm test` fails when it is stale. Never hand-edit it.
- Staff screens hide actions the user cannot perform, based on decoded access-token claims: `report.sales.read`, `payment.accept`, `payment.refund`, `order.read.preparation_queue`, `order.update_status`. When a claim is absent, fall back to authentication-only. The backend service layer remains the real permission boundary.

## Workflow

### Viewing images

If an image cannot be viewed directly, render it as ASCII before guessing or asking the user to describe it:

```sh
ascii-image-converter <image-path> -d <width>,<height>
```

Prefer explicit dimensions (and a small crop when the target is a single element) so the shape or text is legible; cross-check the ASCII against the code before acting on it.

### Project-wide consistency

Any change — terminology, role names, behavior, schema, or configuration — must be reflected across the entire project: code, UI copy, GraphQL schema and generated files, docs (`README.md`, `AGENTS.md`, `PRODUCT.md`, `DESIGN.md`, `docs/*.md`), diagrams (`docs/diagram.md`), tests, and deploy/config files. Search for the old term or behavior with `git grep` and update every reference in the same change; do not stop at the single file that was named.

### Spec-driven development

Spec before code for multi-step or user-facing work. Write a short spec in `docs/superpowers/specs/` covering:

1. Problem
2. Desired behavior
3. Acceptance criteria
4. Edge cases
5. Explicitly out of scope

Implement to the spec; each acceptance criterion maps to a test. If implementation forces a design change, update the spec in the same change.

### Test-driven development

Red → Green → Refactor for every behavior change.

1. **Red:** write one failing test for the next requirement.
2. **Green:** simplest correct code to pass it.
3. **Refactor:** clean up with the suite green.

Every bug fix starts with a failing regression test. Keep tests behavioral (public surface, not internals).

### Commits

Format: `<type>(<scope>): <subject>`

- `feat(backend): add order cancellation`
- `fix(frontend): resolve prep queue race`
- `chore(deps): update go modules`

Commit after finishing each task: `git add <files> && git commit` once the task is done and verified (tests green). Don't leave finished work uncommitted.

Only stage files written or modified for that task:

```sh
git add backend/service/orders.go backend/service/orders_service_test.go
git commit -m "feat(backend): add order cancellation"
```

- Never `git add -A` blindly, and never commit files that are not part of the task (unrelated modifications, environment drift, other tools' output).
- If unsure what changed, run `git status` first and stage explicit paths.
- Build output is git-ignored: never force-add it.
- Never commit secrets (`.env`, keys, passwords, tokens). `.env` is git-ignored.

## Testing (mandatory)

Every implementation ships with tests in the same change: features, bug fixes, refactors, and config/build changes that alter behavior. A change without tests is not done.

- **Location:** backend tests are `*_test.go` beside the code; frontend tests are Vitest/Angular `*.spec.ts`. Test files mirror their source (`menu.go` → `menu_test.go`). No rule-bucket files like `rules_extra_test.go`.
- **Naming:** descriptive identifiers; the rule reference goes in a comment, not the name:
  ```go
  // Covers BR-ORD-04: completion requires a zero balance.
  func TestCompletionRequiresZeroBalance(t *testing.T) { ... }
  ```
- **Business-rule registry:** every `BR-*` rule in `docs/business-rules.md` must be registered in `businessRuleTests` in `backend/main_test.go`. `TestEveryBusinessRuleHasATest` fails on an unmapped rule or a mapping to a nonexistent test (BR-GEN-05). Add the test first, then register it.
- **Fixtures:** shared test fixtures live in `service/helpers_test.go`.
- **Integration tests** that need PostgreSQL use Testcontainers (`backend/testutil`): the helper starts a digest-pinned `postgres:17-alpine` container, applies every Goose migration and returns the connection; tests skip when Docker is unavailable. No local database or `task migrate` is required.

## Verification

- While iterating: run focused tests (see Quick reference).
- Run `task verify` when a change can affect shipped behavior, and before declaring a non-trivial change done or pushing it.
- The `pre-push` hook runs `task verify` regardless.

## Definition of done

- [ ] Tests written and committed, including a regression test for any bug fix.
- [ ] `task verify` green, for changes that affect shipped behavior. Docs-only changes need neither tests nor `task verify`, unless they describe behavior changed in the same work.
- [ ] All references across the project updated consistently (docs, diagrams, UI copy, code, tests, config) for any terminology or behavior change.
- [ ] No secrets in the diff. No build output committed.

## Safety

- Ask before deleting or rewriting anything you didn't create.
- Never commit secrets (`.env`, keys, passwords, tokens). `.env` is git-ignored.
- Don't commit build output; it is git-ignored — never force-add it.

## Documentation

Read before the relevant work:

| File | Use it for |
|---|---|
| `docs/architecture.md` | Runtime pieces, backend layering, request flow, data/configuration, codegen pipeline and design decisions. |
| `docs/business-rules.md` | `BR-*` rules. **Authoritative:** if a requirement and a rule disagree, the rule wins. |
| `docs/functional-requirements.md` | Product requirements. Read with the business rules before implementing or reviewing backend behavior. |
| `docs/diagram.md` | Mermaid diagrams: data flow (DFD), UML use cases for the four roles, and entity–relationship (ERD) schema. |
| `docs/development-workflow.md` | Setup, environment configuration, Task reference, testing/verification, SDD/TDD, generated files and commits. |
| `docs/web-ui.md` | Angular frontend stack, structure, routes/access, screens, auth/session model, styling conventions and testing expectations. |
| `README.md` | Runbook, shipped scope, roles and permission model. |
| `PRODUCT.md` | Durable product truth (users, positioning, constraints, principles). Read before changing scope, positioning, or lasting user-facing behavior. |
| `DESIGN.md` | Visual design system ("The Counter at Dawn"; Brewed Honey accent on Roast Stone neutrals). Read before UI work. Sidecar: `.impeccable/design.json`. |
| `docs/superpowers/` | Gitignored local agent workspace: design docs, specs and plans for past phases (e.g. `backend-completion.md`, `backend-review-fixes.md`, `backend-rule-completion.md`). |

Seed notes:

- `task seed` is idempotent (`notes='report-demo'` rows) and safe to repeat.
- Seed data is inserted by `backend/cmd/seed` (Go), not SQL files.
- Demo accounts use password `password123`.
- The seeder bootstraps `admin@coffee.local` as a real account so audit entries have a valid actor.
