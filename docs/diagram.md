# System Diagrams

## 1. Data Flow Diagram

```mermaid
flowchart LR
  subgraph Roles["External entities — four roles"]
    ADMIN["Admin"]
    CASHIER["Cashier"]
    BARISTA["Barista"]
    CUSTOMER["Customer / Guest"]
  end

  LLM["Model endpoint<br/>(external system)"]

  P1("1. Authenticate users")
  P2("2. Serve & maintain catalog")
  P3("3. Place & price orders")
  P4("4. Record payments & refunds")
  P5("5. Accept, prepare & complete orders")
  P6("6. Produce reports")
  P7("7. Answer admin chat")
  P8("8. Review audit logs")

  S1[("D1 Users, roles & tokens")]
  S2[("D2 Catalog")]
  S3[("D3 Product images")]
  S4[("D4 Orders")]
  S5[("D5 Payments & refunds")]
  S6[("D6 Inventory & recipes")]
  S7[("D7 Chats & messages")]
  S8[("D8 Audit logs")]

  %% Authentication
  Roles -->|"credentials"| P1
  P1 -->|"access token + refresh cookie"| Roles
  P1 <-->|"credentials, role grants, token hashes"| S1

  %% Catalog and media
  Roles -->|"catalog queries"| P2
  ADMIN -->|"catalog edits & uploads"| P2
  CASHIER -->|"stock availability edits"| P2
  P2 -->|"menu & image bytes"| Roles
  P2 <-->|"categories, products, modifiers"| S2
  P2 <-->|"image bytes"| S3
  P2 -->|"catalog audit entries"| S8

  %% Orders
  CUSTOMER -->|"cart & order request"| P3
  CASHIER -->|"cart & order request"| P3
  ADMIN -->|"cart & order request"| P3
  P3 -->|"priced order"| Roles
  P3 -->|"orders & price snapshots"| S4

  %% Payments and refunds
  CUSTOMER -->|"cash / QR payment"| P4
  CASHIER -->|"payment / refund request"| P4
  ADMIN -->|"payment / refund request"| P4
  P4 -->|"receipt"| Roles
  P4 -->|"payment & refund events"| S5
  P4 -->|"refund audit entries"| S8

  %% Preparation and completion
  CASHIER -->|"accept / complete"| P5
  BARISTA -->|"prepare / mark ready"| P5
  ADMIN -->|"status change / force complete"| P5
  P5 -->|"order status & prep queue"| Roles
  P5 <-->|"orders & status history"| S4
  P5 <-->|"recipes & stock levels"| S6
  P5 -->|"completion audit entries"| S8

  %% Reports
  ADMIN -->|"report period"| P6
  CASHIER -->|"today's sales period"| P6
  P6 -->|"sales report"| Roles
  S4 -->|"order lines"| P6
  S5 -->|"payments & refunds"| P6
  S6 -->|"received purchase costs"| P6

  %% Admin chat
  ADMIN -->|"question + bearer token"| P7
  P7 -->|"prompt & menu tool query"| LLM
  LLM -->|"streamed answer"| P7
  P7 -->|"menu tool query"| P2
  P2 -->|"menu data"| P7
  P7 -->|"streamed answer"| ADMIN
  P7 <-->|"chats & messages"| S7

  %% Audit review
  ADMIN -->|"audit query"| P8
  S8 -->|"audit entries"| P8
  P8 -->|"audit log"| ADMIN
```

## 2. Use Case Diagram

```mermaid
usecase-beta
  direction LR
  actor Admin
  actor Cashier
  actor Barista
  actor Customer

  systemBoundary App["koffchak"]
    SignIn("Sign in / refresh session")
    BrowseMenu("Browse menu")
    PlaceOrder("Place order")
    CalculateTotals("Calculate totals & tax")
    PayOrder("Pay for order")
    VerifyPayment("Verify full payment")
    AcceptOrder("Accept paid order")
    PrepareOrder("Prepare & mark ready")
    CompleteOrder("Complete order")
    CancelOrder("Cancel order")
    IssueRefund("Issue refund")
    ViewReports("View sales reports")
    ManageCatalog("Manage catalog & media")
    ManageUsers("Manage users, roles & settings")
    ManageInventory("Manage inventory & purchasing")
    ViewAudit("View audit logs")
    UseChat("Chat with assistant & history")
  end

  Admin --> SignIn
  Cashier --> SignIn
  Barista --> SignIn
  Customer --> SignIn

  Admin --> BrowseMenu
  Cashier --> BrowseMenu
  Barista --> BrowseMenu
  Customer --> BrowseMenu

  Admin --> PlaceOrder
  Cashier --> PlaceOrder
  Customer --> PlaceOrder
  PlaceOrder ..> : include CalculateTotals

  Admin --> PayOrder
  Cashier --> PayOrder
  Customer --> PayOrder

  Cashier --> AcceptOrder
  Admin --> AcceptOrder
  AcceptOrder ..> : include VerifyPayment

  Barista --> PrepareOrder
  Admin --> PrepareOrder

  Cashier --> CompleteOrder
  Admin --> CompleteOrder
  CompleteOrder ..> : include VerifyPayment

  Customer --> CancelOrder
  Cashier --> CancelOrder
  Admin --> CancelOrder
  CancelOrder ..> : extend IssueRefund

  Cashier --> IssueRefund
  Admin --> IssueRefund

  Admin --> ViewReports
  Cashier --> ViewReports

  Admin --> ManageCatalog
  Admin --> ManageUsers
  Admin --> ManageInventory
  Admin --> ViewAudit
  Admin --> UseChat
```

## 3. Entity–Relationship Diagram

```mermaid
erDiagram
  %% Identity and access
  USERS ||--o{ USER_ROLES : "has"
  ROLES ||--o{ USER_ROLES : "assigned to"
  ROLES ||--o{ ROLE_PERMISSIONS : "grants"
  PERMISSIONS ||--o{ ROLE_PERMISSIONS : "included in"
  USERS ||--o{ REFRESH_TOKENS : "rotates"
  USERS |o--o| CUSTOMERS : "profile for"
  USERS |o--|o SHOP_SETTINGS : "updates"

  %% Catalog
  CATEGORIES |o--o{ PRODUCTS : "contains"
  MODIFIER_GROUPS ||--o{ MODIFIERS : "defines"
  PRODUCTS ||--o{ PRODUCT_MODIFIER_GROUPS : "offers"
  MODIFIER_GROUPS ||--o{ PRODUCT_MODIFIER_GROUPS : "attached to"

  %% Orders and promotions
  CUSTOMERS |o--o{ ORDERS : "places"
  USERS |o--o{ ORDERS : "creates"
  ORDERS ||--o{ ORDER_ITEMS : "has"
  PRODUCTS |o--o{ ORDER_ITEMS : "priced from"
  ORDER_ITEMS ||--o{ ORDER_ITEM_MODIFIERS : "selects"
  MODIFIERS |o--o{ ORDER_ITEM_MODIFIERS : "snapshotted as"
  ORDERS ||--o{ ORDER_STATUS_HISTORY : "records"
  USERS |o--o{ ORDER_STATUS_HISTORY : "acted by"
  PROMOTIONS ||--o{ PROMOTION_USES : "redeemed in"
  ORDERS ||--o| PROMOTION_USES : "applies"
  CUSTOMERS |o--o{ PROMOTION_USES : "redeemed by"

  %% Payments, expenses and audit
  ORDERS ||--o{ PAYMENTS : "settled by"
  USERS |o--o{ PAYMENTS : "recorded by"
  USERS |o--o{ EXPENSES : "created by"
  USERS |o--o{ AUDIT_LOGS : "acted in"

  %% Inventory, recipes and purchasing
  SUPPLIERS |o--o{ INVENTORY_ITEMS : "supplies"
  PRODUCTS ||--o{ PRODUCT_RECIPES : "uses"
  INVENTORY_ITEMS ||--o{ PRODUCT_RECIPES : "ingredient in"
  INVENTORY_ITEMS ||--o{ STOCK_MOVEMENTS : "moves"
  USERS |o--o{ STOCK_MOVEMENTS : "recorded by"
  SUPPLIERS ||--o{ PURCHASE_ORDERS : "fulfills"
  USERS |o--o{ PURCHASE_ORDERS : "created by"
  PURCHASE_ORDERS ||--o{ PURCHASE_ORDER_LINES : "contains"
  INVENTORY_ITEMS ||--o{ PURCHASE_ORDER_LINES : "ordered as"

  %% Private chat history
  USERS ||--o{ CHATS : "owns"
  CHATS ||--o{ CHAT_MESSAGES : "contains"

  USERS {
    bigint id PK
    text email UK
    text password_hash
    text display_name
    boolean is_active
  }
  ROLES {
    bigint id PK
    text name UK
    boolean is_system
  }
  PERMISSIONS {
    bigint id PK
    text code UK
  }
  USER_ROLES {
    bigint user_id PK,FK
    bigint role_id PK,FK
  }
  ROLE_PERMISSIONS {
    bigint role_id PK,FK
    bigint permission_id PK,FK
  }
  REFRESH_TOKENS {
    bigint id PK
    bigint user_id FK
    text token_hash UK
    timestamp expires_at
    timestamp revoked_at
  }
  CUSTOMERS {
    bigint id PK
    bigint user_id UK,FK
    text display_name
    text email
  }
  SHOP_SETTINGS {
    smallint id PK
    text name
    char currency
    text timezone
    numeric tax_rate
    bigint updated_by FK
  }
  CATEGORIES {
    bigint id PK
    text name UK
    boolean is_active
    boolean is_archived
  }
  PRODUCTS {
    bigint id PK
    bigint category_id FK
    text name
    numeric price
    text sku UK
    boolean is_available
    boolean is_archived
    text image_url
  }
  MODIFIER_GROUPS {
    bigint id PK
    text name UK
    int min_selections
    int max_selections
    boolean is_required
  }
  MODIFIERS {
    bigint id PK
    bigint group_id FK
    text name
    numeric price_delta
  }
  PRODUCT_MODIFIER_GROUPS {
    bigint product_id PK,FK
    bigint group_id PK,FK
  }
  ORDERS {
    bigint id PK
    bigint order_number UK
    bigint customer_id FK
    bigint created_by FK
    text status
    text order_type
    numeric subtotal
    numeric discount_amount
    numeric tax_amount
    numeric total
    char currency
  }
  ORDER_ITEMS {
    bigint id PK
    bigint order_id FK
    bigint product_id FK
    text product_name
    int quantity
    numeric unit_price
    numeric line_total
  }
  ORDER_ITEM_MODIFIERS {
    bigint id PK
    bigint order_item_id FK
    bigint modifier_id FK
    text modifier_name
    numeric price_delta
  }
  ORDER_STATUS_HISTORY {
    bigint id PK
    bigint order_id FK
    bigint actor_id FK
    text from_status
    text to_status
  }
  PROMOTIONS {
    bigint id PK
    text code UK
    text type
    numeric value
    int total_uses
    boolean is_active
  }
  PROMOTION_USES {
    bigint id PK
    bigint promotion_id FK
    bigint order_id UK,FK
    bigint customer_id FK
  }
  PAYMENTS {
    bigint id PK
    bigint order_id FK
    bigint recorded_by FK
    text kind
    text status
    text method
    numeric amount
    text external_reference
  }
  EXPENSES {
    bigint id PK
    date date
    text category
    numeric amount
    bigint created_by FK
  }
  AUDIT_LOGS {
    bigint id PK
    bigint actor_id FK
    text action
    text entity
    bigint entity_id
    text before_summary
    text after_summary
  }
  SUPPLIERS {
    bigint id PK
    text name UK
    boolean is_active
  }
  INVENTORY_ITEMS {
    bigint id PK
    text name UK
    text unit
    numeric quantity
    bigint supplier_id FK
    numeric unit_cost
  }
  PRODUCT_RECIPES {
    bigint product_id PK,FK
    bigint inventory_item_id PK,FK
    numeric quantity
  }
  STOCK_MOVEMENTS {
    bigint id PK
    bigint inventory_item_id FK
    numeric quantity_delta
    text reason
    bigint recorded_by FK
  }
  PURCHASE_ORDERS {
    bigint id PK
    bigint supplier_id FK
    text status
    bigint created_by FK
  }
  PURCHASE_ORDER_LINES {
    bigint id PK
    bigint purchase_order_id FK
    bigint inventory_item_id FK
    numeric quantity
    numeric received_quantity
    numeric unit_cost
  }
  CHATS {
    bigint id PK
    bigint user_id FK
    text title
    timestamp created_at
    timestamp updated_at
  }
  CHAT_MESSAGES {
    bigint id PK
    bigint chat_id FK
    text role
    jsonb parts
    timestamp created_at
  }
```

