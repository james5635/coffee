# Data Flow Diagrams

Diagrams of how data moves through koffchak, including the four roles (`admin`, `cashier`, `barista`, `customer`). Companion documents: [architecture.md](architecture.md), [functional-requirements.md](functional-requirements.md) (`FR-*`), [business-rules.md](business-rules.md) (`BR-*`).

## 1. Runtime data flow

```mermaid
flowchart LR
  Browser[Browser / Admin]

  subgraph Frontend["Angular 22 (SSR, :4200 dev / :4000 deploy)"]
    UI["Pages + Apollo Client<br/>(access token in memory)"]
    SSR["Express SSR server<br/>(src/server.ts)"]
    CHAT["POST /api/chat<br/>(AI SDK Chat)"]
  end

  subgraph Backend["Go GraphQL API (:8030)"]
    MW["sourceIPMiddleware +<br/>bearerMiddleware"]
    GQL["gqlgen /query"]
    RES["resolvers"]
    SVC["services<br/>(rules + permissions)"]
    REPO["repository ports<br/>+ sqlc queries"]
    MEDIA["GET /products/*"]
  end

  PG[(PostgreSQL)]
  S3[(SeaweedFS<br/>my-bucket/products)]
  LLM["OpenAI-compatible<br/>model endpoint<br/>(PROVIDER_URL / MODEL_NAME)"]

  Browser -->|"HTTP / SSR"| Frontend
  UI -->|"/query (bearer + cookie)"| MW
  UI -->|"/products/*"| MEDIA
  Browser -->|"streaming chat"| CHAT
  CHAT -->|"streamText + tools"| LLM
  CHAT -->|"Apollo Client core<br/>listMenuCoffee tool"| MW

  MW --> GQL --> RES --> SVC --> REPO --> PG
  MEDIA --> S3
  SVC -.->|"media uploads (seeder)"| S3
  CHAT -.->|"Chat history GraphQL<br/>createChat / appendChatMessages"| MW
```

- Dev proxy: `/query` and `/products/*` on `:4200` forward to `BACKEND_URL` (default `http://127.0.0.1:8030`); in deployment Caddy forwards to the Angular SSR container on `:4000`.
- Backend layering: `resolver → service → repository → db (sqlc) → PostgreSQL`; the service layer is the permission boundary.
- `POST /api/chat` runs on the Angular SSR Express server, verifies the HS256 access JWT, requires `admin`, calls the OpenAI-compatible model with a `listMenuCoffee` tool, and saves completed responses through chat-history mutations.
- Product images are uploaded to SeaweedFS by `backend/cmd/seed` and streamed back by `GET /products/*`.

## 2. Authentication and principal flow

```mermaid
sequenceDiagram
  participant U as User
  participant F as Angular (AuthStateService)
  participant B as Go API (/query)
  participant DB as PostgreSQL

  U->>F: login(email, password)
  F->>B: mutation login
  B->>DB: verify Argon2id hash, load roles/permissions
  DB-->>B: user + role grants
  B-->>F: accessToken (JWT) + refreshToken
  F->>F: store access token in memory
  Note over F,U: refreshToken stored in HttpOnly cookie
  F->>B: /query + Authorization: Bearer <accessToken> + cookie
  B->>B: bearerMiddleware verifies HS256, iss, aud, exp
  B->>B: utils.WithPrincipal(ctx, Principal{UserID, Roles, Permissions})
  B->>B: service checks requirement (fail closed)
  B-->>F: data or extensions.code (FORBIDDEN / UNAUTHENTICATED)
  alt token expired
    F->>B: mutation refreshToken (cookie, single-flight)
    B->>DB: rotate hashed refresh token
    B-->>F: new accessToken + refreshToken cookie
    F->>B: retry original operation once
  end
```

- Exactly four roles: **`admin`, `cashier`, `barista`, `customer`** (BR-GEN-01); one role per account (BR-GEN-02), carried in the access-token principal with its database role-granted permissions.
- Anonymous requests have no principal: protected operations fail closed with `UNAUTHENTICATED`; public catalog reads and guest order placement are the exceptions (BR-ACC-04).
- GraphQL IDs are opaque HMAC tokens (`graphID`/`utils.EncodeID`); internal sequence numbers never leave the API (BR-GEN-10).

## 3. Four roles and their data paths

```mermaid
flowchart TD
  subgraph Roles["Four roles (BR-GEN-01)"]
    A["admin"]
    C["cashier"]
    B["barista"]
    U["customer / guest"]
  end

  A -->|"full access"| ALL["Users & roles, catalog & prices,<br/>inventory & purchasing, expenses,<br/>promotions, settings, audit logs,<br/>POS, payments/refunds, reports,<br/>prep queue, chat & chat history"]
  C -->|"POS + payments"| POS["POS: place & accept orders,<br/>take payments, issue refunds,<br/>complete/settle, today's sales"]
  C -->|"view"| QUEUEVIEW["Preparation queue (view)"]
  B -->|"kitchen"| PREP["Queue: ACCEPTED → PREPARING → READY,<br/>recipes & prep instructions"]
  U -->|"public"| PUBLIC["Menu catalog, place own order,<br/>pay own order, track own status,<br/>own profile & order history"]
```

| Data path | Admin | Cashier | Barista | Customer / guest |
| --- | --- | --- | --- | --- |
| Catalog (`categories`, `products`) | Full (inactive/unavailable too) | View | View | Public active/available only |
| Orders | Full | POS + manage | Update status (prep) | Place & read/cancel own (`PENDING` only) |
| Payments | Full | Accept + refund | — | Pay own order only (no refunds) |
| Preparation queue | Full | View | Manage (FIFO) | Track own order only |
| Recipes & inventory | Full | View recipes | View recipes & instructions | — |
| Reports | Full | Today's sales only | — | — |
| Settings, audit, users, suppliers | Admin only | — | — | Own profile only |
| Chat & chat history | Admin only (`/api/chat` + private chats) | — | — | — |

UI gating hides unavailable actions; the backend service layer enforces every permission and business rule.

## 4. Order-to-payment-to-preparation flow

```mermaid
flowchart TD
  MENU["Menu: categories / products<br/>+ modifier groups"] --> CART["Cart (frontend)<br/>selection + quantities"]
  CART -->|"placeOrder"| PENDING["Order: PENDING<br/>server computes subtotal, discount, tax,<br/>snapshots prices & tax rate"]
  PENDING -->|"recordPayment (cash / QR)<br/>0 < amount ≤ outstanding<br/>pay up front (BR-PAY-11)"| PAID["Balance = 0<br/>payment events persisted<br/>receipt ready (FR-PAY-05)"]
  PENDING -->|"cancel (unpaid)"| CANCELLED["CANCELLED (terminal)"]
  PAID -->|"advanceOrderStatus<br/>requires balance = 0"| ACCEPTED["ACCEPTED<br/>enters FIFO prep queue"]
  ACCEPTED -->|"barista"| PREPARING["PREPARING<br/>recipes visible"]
  PREPARING -->|"barista"| READY["READY"]
  READY -->|"cashier/admin; balance = 0<br/>(admin force with reason)"| COMPLETED["COMPLETED (terminal)<br/>recipe stock consumed in same tx"]
  PAID -->|"issueRefund (admin/cashier)"| REFUND["Immutable refund event<br/>reduces net paid"]
  ACCEPTED -->|"refund to net zero, then cancel"| CANCELLED
```

- **Pay up front (BR-PAY-11):** `PENDING → ACCEPTED` requires zero outstanding balance; unpaid/partially paid orders stay `PENDING` and never enter preparation.
- **Payments (BR-PAY-01, BR-PAY-03, BR-PAY-04, BR-PAY-08):** cash and QR (if enabled), QR requires unique reference, immutable events, balance = total − (payments − refunds).
- **Cancellation (BR-ORD-05, BR-PAY-09):** no payment/refund on `CANCELLED`; paid orders require refunds back to net zero first.
- **Completion (BR-ORD-04, BR-INV-03):** zero balance (admin force with audited reason) and recipe stock consumed in the same transaction.

## 5. Chat and audit data flows

```mermaid
flowchart LR
  subgraph Chat["Admin chat"]
    UI["ChatComponent (AI SDK Chat)"] -->|"Bearer JWT"| SSR["POST /api/chat"]
    SSR -->|"streamText + listMenuCoffee"| LLM["Model endpoint"]
    SSR -->|"GraphQL tool query (bearer)"| GQL["Go /query"]
    SSR -->|"onFinish: createChat / appendChatMessages"| GQL
    GQL --> DBCHAT[("chats + chat_messages<br/>(private per user)")]
    UI -->|"chats / chat(id)"| GQL
  end

  subgraph Audit["Privileged mutations"]
    MUT["users, roles, prices,<br/>promotions, settings,<br/>stock, refunds, force-complete"] -->|"same transaction"| AUDIT[("audit_logs<br/>append-only, admin read")]
  end
```

- **Chat history (BR-CHAT-01, BR-CHAT-02):** private per-user chats with JSONB message parts; responses are auto-saved incrementally after streaming finishes.
- **Audit (BR-AUD-01, BR-AUD-02):** privileged mutations write an append-only audit entry in the same transaction; readable by admin only.
- **Reports (BR-RPT-01, BR-RPT-02):** shop-timezone periods; cancelled orders excluded from sales figures.
