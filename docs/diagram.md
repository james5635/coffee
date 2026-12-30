# Data Flow Diagram

```mermaid
flowchart LR
  subgraph Roles["Four roles"]
    ADMIN["admin"]
    CASHIER["cashier"]
    BARISTA["barista"]
    CUSTOMER["customer / guest"]
  end

  Browser["Browser"]

  subgraph Frontend["Angular 22 (SSR)"]
    UI["Pages + Apollo Client<br/>(access token in memory,<br/>refresh token in HttpOnly cookie)"]
    SSR["Express SSR server"]
    CHAT["POST /api/chat<br/>(AI SDK Chat, admin only)"]
  end

  subgraph Backend["Go GraphQL API (:8030)"]
    MW["sourceIPMiddleware +<br/>bearerMiddleware → Principal"]
    GQL["gqlgen /query"]
    RES["resolvers"]
    SVC["services<br/>(business rules + permissions)"]
    REPO["repository ports + sqlc queries"]
    MEDIA["GET /products/*"]
  end

  PG[("PostgreSQL<br/>users, roles, catalog, orders,<br/>payments, inventory, chats, audit_logs")]
  S3[("SeaweedFS<br/>my-bucket/products")]
  LLM["OpenAI-compatible model<br/>(PROVIDER_URL / MODEL_NAME)"]

  ADMIN --> Browser
  CASHIER --> Browser
  BARISTA --> Browser
  CUSTOMER --> Browser
  Browser --> UI
  Browser -->|"streaming chat"| CHAT

  UI -->|"/query (bearer + cookie)"| MW
  UI -->|"/products/*"| MEDIA
  CHAT -->|"streamText + listMenuCoffee"| LLM
  CHAT -->|"Apollo Client core<br/>(caller bearer)"| MW
  CHAT -->|"onFinish: createChat /<br/>appendChatMessages"| MW
  UI -->|"chats / chat(id)"| MW

  MW --> GQL --> RES --> SVC --> REPO --> PG
  MEDIA --> S3
  SVC -.->|"media uploads (seeder)"| S3
```
