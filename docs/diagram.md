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
usecase
  direction LR
  actor Admin
  actor Cashier
  actor Barista
  actor Customer("Customer / Guest")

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
