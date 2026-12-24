# Web UI

The Angular frontend in `frontend/`. It talks to the Go GraphQL API and is the only user interface. Architecture context: [architecture.md](architecture.md); visual language: [`DESIGN.md`](../DESIGN.md).

## 1. Stack

- Angular 22, standalone components, signals, SSR enabled (`src/server.ts`)
- Optimus UI for components (`@openng/optimus-ui`, themed with the Aura preset) and icons (`@openng/icons`, `pi pi-*` classes)
- Apollo Client for GraphQL, typed operations from GraphQL Code Generator (`typed-document-node` + Apollo Angular services)
- Tailwind CSS v4 (`src/styles.css` imports `tailwindcss`) for layout utilities
- Vitest + Testing Library (`@testing-library/angular`, `@testing-library/dom`) for specs (`*.spec.ts`)

## 2. Structure

```text
frontend/src/app/
├── app.routes.ts        # routes and lazy loading
├── auth/                # authGuard
├── layout/              # WorkspaceLayoutComponent (sidebar + mobile drawer)
├── pages/
│   ├── login/          # sign-in screen (outside the layout)
│   ├── menu/           # public menu browsing
│   ├── order/          # cart, checkout, staff payment panel
│   ├── prep/           # preparation queue
│   ├── payments/       # payments & refunds
│   ├── reports/        # sales dashboard
│   └── shell/          # signed-in landing cards
├── services/            # Apollo GraphQL service, auth state, order, profile
└── utils/               # money, payments, jwt, product error helpers
```

GraphQL documents live in `frontend/src/graphql/operations/*.graphql`; the generated layer is the single committed file `frontend/src/graphql/generated/graphql.ts` (produced by `pnpm run codegen` from `backend/graphql/schema/*.graphqls`).

## 3. Routes and access

| Route | Screen | Access |
| --- | --- | --- |
| `/login` | Sign in | Public (outside the workspace layout) |
| `/menu` | Menu browsing | Public |
| `/order` | New order / checkout | Public (cart browsing); sign-in required to place an order; staff payment panel gated by `payment.accept` |
| `/prep` | Preparation queue | Signed in (`authGuard`) |
| `/payments` | Payments & refunds | Signed in (`authGuard`) |
| `/reports` | Sales reports | Signed in (`authGuard`) |
| `/` | Workspace cards | Signed in (`authGuard`) |
| `**` | Redirect to `/menu` | Public |

Lazy-loaded routes keep cart browsing and staff screens out of the initial bundle. The guard only checks for a session; **permissions** are enforced by hiding/limiting UI and by the backend, which returns `FORBIDDEN` when the action is not allowed.

## 4. Layout and navigation

`WorkspaceLayoutComponent` wraps every route except `/login`: a left sidebar on desktop and a top bar with a drawer on mobile. Navigation entries are gated from access-token claims:

| Nav entry | Gated by |
| --- | --- |
| Menu, New order | Always visible |
| Prep queue | `order.read.preparation_queue` |
| Payments | `payment.accept` |
| Reports | `report.sales.read` |

When a token carries no permission claim, gating falls back to "authenticated only" so a signed-in user is not locked out; the backend still decides.

## 5. Screens

- **Login** (`/login`): email/password sign-in; stores the access token in memory and relies on the HttpOnly refresh cookie.
- **Menu** (`/menu`): categories and available products with modifier choices.
- **Order** (`/order`): build a cart, choose modifiers, place an order (signed-in customers) or take one for a walk-in/customer (staff), see the confirmation. Staff see a payment panel (permission-gated) to look up an order, prefill its balance, record a payment, and see errors such as `INSUFFICIENT_BALANCE`.
- **Preparation queue** (`/prep`): incoming orders with items/customizations; staff advance status (`accepted → preparing → ready → completed`).
- **Payments** (`/payments`): look up an order, view its balance/history, record payments or refunds.
- **Reports** (`/reports`): sales summary sections (today/yesterday, trend, top items, hours, payment split, refunds).
- **Shell** (`/`): signed-in landing page with workspace cards.

### 5.1 Wireframe conventions

- `▸` current navigation entry, `[ Button ]` action, `(•)` radio, `[ ]` checkbox, `▾` dropdown, `⚠` error, `·` secondary text.
- Frames are 80 columns. Sidebar entries are drawn only when the permission gate in §4 allows them.
- "Accent" actions (Add, Place order, Record payment) are the primary button on each screen.

### 5.2 Workspace layout (desktop)

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│  koffchak                                             Ada Admin · admin  ▾   │
├────────────────┬─────────────────────────────────────────────────────────────┤
│  ▸ Menu        │                                                             │
│    New order   │                                                             │
│    Prep queue  │                       page content                          │
│    Payments    │                                                             │
│    Reports     │                                                             │
│                │                                                             │
│                │                                                             │
│  ────────────  │                                                             │
│  Sign out      │                                                             │
└────────────────┴─────────────────────────────────────────────────────────────┘
```

### 5.3 Workspace layout (mobile)

Top bar with a drawer; the same gated entries as the sidebar.

```text
┌────────────────────────────────────┐   ┌────────────────────────────────────┐
│  ☰   koffchak              Cart 2  │   │  ☰   koffchak                ✕     │
├────────────────────────────────────┤   ├────────────────────────────────────┤
│                                    │   │  Menu                              │
│                                    │   │  New order                         │
│            page content            │   │  Prep queue                        │
│                                    │   │  Payments                          │
│                                    │   │  Reports                           │
│                                    │   │  ────────────────────────────────  │
│                                    │   │  Sign out                          │
└────────────────────────────────────┘   └────────────────────────────────────┘
        closed drawer                              open drawer
```

### 5.4 Login (`/login`)

Outside the workspace layout. No navigation; only the form.

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│                                                                              │
│                                                                              │
│                                 koffchak                                     │
│                            The counter at dawn                               │
│                                                                              │
│                  ┌──────────────────────────────────────────┐                │
│                  │  Sign in                                 │                │
│                  │                                          │                │
│                  │  Email                                   │                │
│                  │  ┌────────────────────────────────────┐  │                │
│                  │  │ admin@coffee.local                 │  │                │
│                  │  └────────────────────────────────────┘  │                │
│                  │  Password                                │                │
│                  │  ┌────────────────────────────────────┐  │                │
│                  │  │ ••••••••••••                       │  │                │
│                  │  └────────────────────────────────────┘  │                │
│                  │  [ ] Show password                       │                │
│                  │                                          │                │
│                  │  ┌────────────────────────────────────┐  │                │
│                  │  │              Sign in               │  │                │
│                  │  └────────────────────────────────────┘  │                │
│                  │  ⚠ Invalid email or password             │                │
│                  └──────────────────────────────────────────┘                │
│                                                                              │
│                                                                              │
└──────────────────────────────────────────────────────────────────────────────┘
```

### 5.5 Menu (`/menu`)

Public. Category rail on the left, product cards on the right. Choosing modifiers opens the dialog in §5.6.

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│  koffchak                                 [ Search products… ]    Cart · 2   │
├─────────────────┬────────────────────────────────────────────────────────────┤
│  Categories     │  Coffee                                                    │
│  ▸ Coffee       │  ┌─────────────────┐ ┌─────────────────┐ ┌────────────────┐│
│    Tea          │  │    [image]      │ │    [image]      │ │    [image]     ││
│    Pastries     │  │  Espresso       │ │  Cappuccino     │ │  Black Tea     ││
│                 │  │  $2.50          │ │  $3.75          │ │  $2.75         ││
│                 │  │  [    Add    ]  │ │  [    Add    ]  │ │  [    Add    ] ││
│                 │  └─────────────────┘ └─────────────────┘ └────────────────┘│
│                 │                                                            │
│                 │  Pastries                                                  │
│                 │  ┌─────────────────┐                                       │
│                 │  │    [image]      │                                       │
│                 │  │  Croissant      │                                       │
│                 │  │  $3.25          │                                       │
│                 │  │  [    Add    ]  │                                       │
│                 │  └─────────────────┘                                       │
└─────────────────┴────────────────────────────────────────────────────────────┘
```

### 5.6 Product modifier dialog

Overlay on the Menu/Order screen. Groups enforce their minimum and maximum selections server-side.

```text
        ┌──────────────────────────────────────────────────┐
        │  Cappuccino                                   ✕  │
        │  $3.75                                           │
        │                                                  │
        │  Milk   required · choose 1                      │
        │  (•) Whole milk                          +$0.00  │
        │  ( ) Oat milk                            +$0.75  │
        │  ( ) Almond milk                         +$0.50  │
        │                                                  │
        │  Extras   optional · up to 2                     │
        │  [ ] Extra shot                          +$0.50  │
        │  [ ] Vanilla syrup                       +$0.25  │
        │                                                  │
        │  Special instructions                            │
        │  ┌────────────────────────────────────────────┐  │
        │  │                                            │  │
        │  └────────────────────────────────────────────┘  │
        │                                                  │
        │  ┌────────────────────────────────────────────┐  │
        │  │           Add to order · $3.75             │  │
        │  └────────────────────────────────────────────┘  │
        └──────────────────────────────────────────────────┘
```

### 5.7 Order / checkout (`/order`)

Cart on the left, server-computed summary on the right. Staff can attach a customer or keep the order walk-in; customers always order for themselves.

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│  koffchak                                             Ada Admin · admin  ▾   │
├─────────────────┬────────────────────────────────────────────────────────────┤
│  Menu           │  New order                                                 │
│  ▸ New order    │                                                            │
│  Prep queue     │  ┌─ Cart ───────────────────────────┐ ┌─ Summary ─────────┐│
│  Payments       │  │  Cappuccino                  1   │ │  Subtotal  $8.50  ││
│  Reports        │  │    · Oat milk             +$0.75 │ │  Discount  $0.00  ││
│                 │  │    · Extra shot           +$0.50 │ │  Tax       $0.85  ││
│                 │  │                           [−][+] │ │  ──────────────── ││
│                 │  ├──────────────────────────────────┤ │  Total     $9.35  ││
│                 │  │  Espresso                    2   │ │                   ││
│                 │  │                           [−][+] │ │  Promotion        ││
│                 │  └──────────────────────────────────┘ │  ┌─────────────┐  ││
│                 │                                       │  │ code…       │  ││
│                 │  [ + Add product ]                    │  └─────────────┘  ││
│                 │                                       │                   ││
│                 │  Type      (•) Takeaway  ( ) Dine-in   │  [ Place order ] ││
│                 │  Customer  ┌───────────────────────┐  │                   ││
│                 │            │ Walk-in             ▾ │  │                   ││
│                 │            └───────────────────────┘  │                   ││
│                 │  Notes     ┌───────────────────────┐  │                   ││
│                 │            │                       │  │                   ││
│                 │            └───────────────────────┘  │                   ││
└─────────────────┴────────────────────────────────────────────────────────────┘
```

Anonymous visitors can build a cart but must sign in before placing it (BR-ACC-04):

```text
        ┌──────────────────────────────────────────────┐
        │  Sign in to place your order                 │
        │  You can keep browsing the menu as a guest.  │
        │                                              │
        │  ┌──────────────┐   ┌────────────────────┐   │
        │  │   Sign in    │   │  Create account    │   │
        │  └──────────────┘   └────────────────────┘   │
        └──────────────────────────────────────────────┘
```

After placing an order:

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│                                                                              │
│                             ✓  Order placed                                  │
│                                                                              │
│                          Order #1042 · PENDING                               │
│                                                                              │
│                     We are preparing your order.                             │
│                                                                              │
│                     ┌──────────────────────────────┐                         │
│                     │      View order status       │                         │
│                     └──────────────────────────────┘                         │
│                                                                              │
└──────────────────────────────────────────────────────────────────────────────┘
```

### 5.8 Staff payment panel

Shown on the Order screen (or after placing one) when the caller holds `payment.accept`.

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│  Payment                                     Order #1042 · READY             │
├──────────────────────────────────────────────────────────────────────────────┤
│   Total   $9.35         Paid   $5.00         Balance   $4.35                 │
│                                                                              │
│   Method   (•) Cash    ( ) QR                                                │
│                                                                              │
│   Amount                          Reference (QR only)                        │
│   ┌────────────────────────┐      ┌──────────────────────────────────┐       │
│   │ 4.35                   │      │                                  │       │
│   └────────────────────────┘      └──────────────────────────────────┘       │
│                                                                              │
│   ┌──────────────────────────────┐   ┌──────────────────────────────┐        │
│   │        Record payment        │   │            Cancel            │        │
│   └──────────────────────────────┘   └──────────────────────────────┘        │
│   ⚠ INSUFFICIENT_BALANCE · amount exceeds the outstanding balance            │
│                                                                              │
│   History                                                                    │
│   12:05   Payment   Cash   $5.00   Cass Cashier                              │
└──────────────────────────────────────────────────────────────────────────────┘
```

### 5.9 Preparation queue (`/prep`)

Oldest accepted order first. Tickets show items, customizations and notes but no customer email or phone (BR-PREP-02).

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│  koffchak                                          Bree Barista · barista ▾  │
├─────────────────┬────────────────────────────────────────────────────────────┤
│  Menu           │  Preparation queue      [ Accepted ] [ Preparing ] [ All ] │
│  Prep queue     │                                                            │
│  Payments       │  ┌─ #1040 ────────────────────────────── ACCEPTED · 12:03 ┐│
│                 │  │  Cara Customer · Takeaway                              ││
│                 │  │  2× Cappuccino                                         ││
│                 │  │      · Oat milk                                        ││
│                 │  │      · Extra shot                                      ││
│                 │  │  1× Croissant                                          ││
│                 │  │  Notes: for table 3                                    ││
│                 │  │                                          [ Start ]     ││
│                 │  └────────────────────────────────────────────────────────┘│
│                 │  ┌─ #1041 ───────────────────────────── PREPARING · 11:58 ┐│
│                 │  │  Walk-in · Dine-in                                     ││
│                 │  │  1× Espresso                                           ││
│                 │  │      · Extra shot                                      ││
│                 │  │  Notes: no sugar                                       ││
│                 │  │                                          [ Ready ]     ││
│                 │  └────────────────────────────────────────────────────────┘│
└─────────────────┴────────────────────────────────────────────────────────────┘
```

### 5.10 Payments & refunds (`/payments`)

Look up an order, read its balance and history, then record a payment or issue a refund.

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│  koffchak                                          Cass Cashier · cashier ▾  │
├─────────────────┬────────────────────────────────────────────────────────────┤
│  Menu           │  Payments & refunds                                        │
│  New order      │                                                            │
│  Prep queue     │  Order number   ┌────────────────────┐   [ Look up ]       │
│  Payments       │                 │ 1042               │                     │
│                 │                 └────────────────────┘                     │
│                 │  ┌────────────────────────────────────────────────────────┐│
│                 │  │  Order #1042 · READY · Cara Customer                   ││
│                 │  │  Total $9.35      Paid $5.00      Balance $4.35        ││
│                 │  │                                                        ││
│                 │  │  History                                               ││
│                 │  │  12:05   Payment   Cash   $5.00   Cass Cashier         ││
│                 │  │  12:10   Refund    Cash   $1.00   Cass Cashier         ││
│                 │  │  ────────────────────────────────────────────────────  ││
│                 │  │  Refund amount  ┌──────────────┐   Method (•)Cash ( )QR││
│                 │  │                  │ 1.00        │                       ││
│                 │  │                  └──────────────┘                      ││
│                 │  │  ┌────────────────────┐                                ││
│                 │  │  │    Issue refund    │                                ││
│                 │  │  └────────────────────┘                                ││
│                 │  └────────────────────────────────────────────────────────┘│
└─────────────────┴────────────────────────────────────────────────────────────┘
```

### 5.11 Reports (`/reports`)

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│  koffchak                                             Ada Admin · admin  ▾   │
├─────────────────┬────────────────────────────────────────────────────────────┤
│  Menu           │  Reports             [ Today ] [ 7 days ] [ 30 days ]      │
│  New order      │                                                            │
│  Prep queue     │  ┌─ Net sales ┐ ┌─ Gross ────┐ ┌─ Orders ┐ ┌─ Avg ──────┐  │
│  Payments       │  │  $377.20   │ │  $381.75   │ │  51     │ │  $7.40     │  │
│  Reports        │  └────────────┘ └────────────┘ └─────────┘ └────────────┘  │
│                 │                                                            │
│                 │  ┌─ Sales trend · 7 days ─────────────┐ ┌─ Top items ────┐ │
│                 │  │            ▂▄▆█▆▄▂                 │ │ Espresso     38│ │
│                 │  │     ▂▄▆█▆▄▂                        │ │ Cappuccino   30│ │
│                 │  │  Mon Tue Wed Thu Fri Sat Sun       │ │ Croissant    32│ │
│                 │  └────────────────────────────────────┘ └────────────────┘ │
│                 │  ┌─ Payment split ────────────────────┐ ┌─ Refunds ──────┐ │
│                 │  │ Cash  $116.75  ██████              │ │ 3 · $4.55      │ │
│                 │  │ QR    $265.00  ██████████████      │ │ #1042  $1.00   │ │
│                 │  └────────────────────────────────────┘ └────────────────┘ │
└─────────────────┴────────────────────────────────────────────────────────────┘
```

### 5.12 Workspace home (`/`)

Signed-in landing page. Cards are role-aware: each card is rendered only when the matching permission is held.

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│  koffchak                                             Ada Admin · admin  ▾   │
├─────────────────┬────────────────────────────────────────────────────────────┤
│  Home           │  Good afternoon, Ada                                       │
│  Menu           │                                                            │
│  New order      │  ┌─────────────────────────┐ ┌─────────────────────────┐   │
│  Prep queue     │  │  New order              │ │  Preparation queue (4)  │   │
│  Payments       │  │  Take an order          │ │  Oldest waiting 12:03   │   │
│  Reports        │  └─────────────────────────┘ └─────────────────────────┘   │
│                 │  ┌─────────────────────────┐ ┌─────────────────────────┐   │
│                 │  │  Payments               │ │  Reports                │   │
│                 │  │  Refunds & cash         │ │  Today $377.20          │   │
│                 │  └─────────────────────────┘ └─────────────────────────┘   │
└─────────────────┴────────────────────────────────────────────────────────────┘
```

### 5.13 Shared states

Every list and form renders these explicitly (see §8):

```text
┌─ Loading ────────────────────────┐
│  · · ·  fetching orders          │
└──────────────────────────────────┘

┌─ Empty ──────────────────────────┐
│  No orders yet.                  │
└──────────────────────────────────┘

┌─ Error ──────────────────────────┐
│  ⚠ FORBIDDEN                     │
│  You are not allowed to do this. │
│  [ Retry ]                       │
└──────────────────────────────────┘

┌─ Success ────────────────────────┐
│  ✓ Payment recorded.             │
└──────────────────────────────────┘
```

## 6. Auth and session model

- Access token is held **in memory** (`AuthStateService`), never in localStorage.
- Refresh token is an **HttpOnly cookie** set by the backend; on boot the app restores the session by calling `refreshToken`.
- `authGuard` redirects unauthenticated users to `/login`.
- Claims (roles/permissions) are decoded from the access token for UI gating only (`utils/jwt.ts`); they are never a security boundary.
- Logout clears the backend cookie and local state.

## 7. Data layer

- `GraphQLService` wraps Apollo and executes the typed document nodes generated by codegen.
- `OrderService` groups order/payment/preparation operations, `CatalogService` the public menu, `ReportsService` the reporting reads, `CartService` the in-memory cart; `ProfileService` handles the current user.
- `AuthStateService` exposes signals for authentication state, roles and permissions.
- Error responses carry `extensions.code`; screens map them to human messages (`utils/product-errors.ts`, payment helpers).

## 8. Styling and UX conventions

- Tailwind utility classes; global styles and theme tokens in `src/styles.css`. Visual direction is defined in `DESIGN.md`.
- Components use semantic HTML, labeled inputs, and visible focus states.
- Lists and forms render explicit loading, empty, error, and success states.
- Actions a user cannot perform are hidden or disabled; they are never the only protection.
- Stable `data-*` attributes (e.g. `data-payment-form`, `data-add-product`) are the contract used by the specs.

## 9. Development

```sh
task frontend:dev      # pnpm start: proxy config is generated from BACKEND_URL
pnpm run codegen        # regenerate GraphQL types after a schema change
pnpm run typecheck      # tsc --noEmit (task frontend:check)
task frontend:test     # codegen check + Vitest
pnpm run build          # production build (SSR)
```

The dev server proxies `/query` and `/products` to `BACKEND_URL` (default `http://127.0.0.1:8030`). Product images are served by the backend from SeaweedFS.

## 10. Testing expectations

- Every screen/service behavior has a spec (`*.spec.ts`) covering the happy path and at least one failure path.
- Component specs render through Testing Library (`render`, `screen`, `fireEvent`, `waitFor`) and query by role, label or text; service doubles are provided through the render providers. No implementation-detail selectors.
- `pnpm test` fails when generated GraphQL output is stale (`pretest` runs `codegen:check`).
- `task verify` must pass before pushing.
