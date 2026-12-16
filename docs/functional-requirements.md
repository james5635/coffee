# Functional Requirements

## 1. Menu Browsing (Public)

### 1.1 Categories
- FR-MENU-01: List all active categories with sort order
- FR-MENU-02: Categories display name and description
- FR-MENU-03: Inactive categories hidden from public menu

### 1.2 Products
- FR-MENU-04: List available products by category
- FR-MENU-05: Product displays name, description, base price, image
- FR-MENU-06: Products show modifier groups with min/max selections
- FR-MENU-07: Modifiers show name and price delta
- FR-MENU-08: Unavailable products hidden from public menu
- FR-MENU-09: Product images served from object storage (SeaweedFS)

## 2. Ordering

### 2.1 Guest Orders
- FR-ORD-01: Guest can place order without authentication
- FR-ORD-02: Order accepts line items with product, quantity, selected modifiers
- FR-ORD-03: Server calculates line totals, subtotal, tax, grand total
- FR-ORD-04: Order snapshot captures prices at time of placement
- FR-ORD-05: Order returns order number and computed totals immediately
- FR-ORD-06: Order status initialized to PENDING

### 2.2 Authenticated Orders
- FR-ORD-07: Authenticated users (customer, cashier, manager, owner) can place orders
- FR-ORD-08: Authenticated orders associate with user account
- FR-ORD-09: Same calculation and snapshot behavior as guest orders

### 2.3 Order Management
- FR-ORD-10: Staff (cashier/manager/owner) can look up order by ID
- FR-ORD-11: Staff permissions enforced on order read (preparation queue, all orders, own orders)
- FR-ORD-12: Order status transitions validated server-side

## 3. Preparation Queue

### 3.1 Queue Views
- FR-PREP-01: Barista sees ACCEPTED and PREPARING orders
- FR-PREP-02: Orders show line items with modifiers and special requests
- FR-PREP-03: Queue updates in real-time (polling or subscription)

### 3.2 Status Transitions
- FR-PREP-04: Barista can advance ACCEPTED → PREPARING
- FR-PREP-05: Barista can advance PREPARING → READY
- FR-PREP-06: Manager/owner can accept PENDING → ACCEPTED
- FR-PREP-07: Invalid transitions rejected (e.g., PENDING → READY)
- FR-PREP-08: READY → COMPLETED not yet implemented (Phase 2 limitation)

## 4. Payments & Refunds

### 4.1 Payment Recording
- FR-PAY-01: Cashier/manager/owner can record payment against order
- FR-PAY-02: Payment records amount, method (cash/card/other), reference
- FR-PAY-03: Multiple partial payments allowed per order
- FR-PAY-04: Payment cannot exceed order balance
- FR-PAY-05: Order balance updated after each payment

### 4.2 Refunds
- FR-REF-01: Manager/owner can issue refund on paid order
- FR-REF-02: Refund capped at net amount collected on that order
- FR-REF-03: Refund records amount, reason, reference
- FR-REF-04: Cashier cannot issue refunds (permission: payment.refund)
- FR-REF-05: No refund approval workflow or partial-refund history beyond payment events (Phase 2 limitation)

## 5. Sales Reports

### 5.1 Dashboard
- FR-RPT-01: Sales summary for today and yesterday
- FR-RPT-02: 45-day revenue trend
- FR-RPT-03: Top-selling items (by quantity and revenue)
- FR-RPT-04: Hourly order volume breakdown
- FR-RPT-05: Payment method split
- FR-RPT-06: Refund summary

### 5.2 Access Control
- FR-RPT-07: Requires report.sales.read permission
- FR-RPT-08: Protected operations fail closed without valid principal

## 6. Authentication

### 6.1 Login
- FR-AUTH-01: Email/password login returns access token + HttpOnly refresh cookie
- FR-AUTH-02: Access token is short-lived JWT (in-memory only)
- FR-AUTH-03: Refresh token is HttpOnly cookie (not accessible to JS)

### 6.2 Token Management
- FR-AUTH-04: Refresh token rotates on use
- FR-AUTH-05: Boot restore: app checks for valid session on load
- FR-AUTH-06: 401 on access token expiry triggers automatic refresh
- FR-AUTH-07: Logout invalidates refresh token server-side

### 6.3 Roles & Permissions
- FR-AUTH-08: Roles: owner_admin, manager, cashier, barista, customer
- FR-AUTH-09: Permissions encoded in access token claims
- FR-AUTH-10: Frontend hides actions user cannot perform; backend enforces

## 7. Object Storage (Product Images)

### 7.1 Image Serving
- FR-OBJ-01: Product images stored in SeaweedFS bucket my-bucket/products/
- FR-OBJ-02: Public read access for product images (unsigned URLs)
- FR-OBJ-03: Dev proxy rewrites /products/* to SeaweedFS
- FR-OBJ-04: Admin credentials for signed writes (task objects:seed)

## 8. Database & Migrations

### 8.1 Schema Management
- FR-DB-01: Goose migrations as schema source of truth
- FR-DB-02: sqlc generates type-safe queries from SQL
- FR-DB-03: Seeds are idempotent (notes='report-demo')

### 8.2 Money Handling
- FR-DB-04: Money stored as integer cents (repository.Money)
- FR-DB-05: Tax rates stored at 5-decimal precision
- FR-DB-06: All calculations decimal-safe, server-side

## 9. API Layer

### 9.1 GraphQL
- FR-API-01: Schema defined in backend/graphql/schema/*.graphqls (per-domain)
- FR-API-02: gqlgen generates resolvers and models
- FR-API-03: Resolvers delegate to service layer

### 9.2 Frontend Integration
- FR-API-04: GraphQL documents in frontend/src/graphql/operations/*.graphql
- FR-API-05: graphql-codegen generates TypeScript types from backend SDL
- FR-API-06: npm test fails if generated output is stale

## 10. Development & Operations

### 10.1 Local Development
- FR-DEV-01: Docker Compose for Postgres + SeaweedFS
- FR-DEV-02: task dev runs backend + frontend in parallel
- FR-DEV-03: task verify runs full test gate (backend + frontend)
- FR-DEV-04: Pre-push hook runs task verify

### 10.2 Code Generation
- FR-DEV-05: go generate for sqlc and gqlgen
- FR-DEV-06: npm run codegen for frontend types

---

**Note:** Items marked "Phase 2 limitation" are deliberate gaps in the current shipped scope. They are documented in AGENTS.md and should not be implemented without a spec.