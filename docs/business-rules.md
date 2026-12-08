# Business Rules

## 1. Money & Pricing

### 1.1 Representation
- BR-MNY-01: All monetary values stored and calculated as integer cents (repository.Money = int64)
- BR-MNY-02: No floating-point arithmetic anywhere in the domain layer
- BR-MNY-03: Prices sourced exclusively from server-side product data at order time
- BR-MNY-04: Tax rates stored at 5-decimal precision (TaxRate = basis points × 1000)

### 1.2 Calculations
- BR-MNY-05: Line total = (base price + sum of modifier deltas) × quantity
- BR-MNY-06: Subtotal = sum of line totals
- BR-MNY-07: Tax = round(subtotal × tax rate) — rounding half-up to nearest cent
- BR-MNY-08: Grand total = subtotal + tax
- BR-MNY-09: Order snapshot captures all prices, totals, tax rate at placement time

### 1.3 Payments
- BR-MNY-10: Payment amount cannot exceed outstanding balance on order
- BR-MNY-11: Multiple partial payments allowed; balance recalculated after each
- BR-MNY-12: Refund amount cannot exceed net collected on that order
- BR-MNY-13: No card charging, no payment provider integration — payments are record-only

## 2. Order Lifecycle

### 2.1 Status States
- BR-ORD-01: Valid states: PENDING, ACCEPTED, PREPARING, READY, COMPLETED, CANCELLED
- BR-ORD-02: Initial state for all orders: PENDING
- BR-ORD-03: Guest orders start at PENDING; no auto-accept

### 2.2 Transitions
- BR-ORD-04: PENDING → ACCEPTED: manager/owner only (permission: order.update_status)
- BR-ORD-05: ACCEPTED → PREPARING: barista/manager/owner (permission: order.update_status)
- BR-ORD-06: PREPARING → READY: barista/manager/owner (permission: order.update_status)
- BR-ORD-07: READY → COMPLETED: not implemented (future work)
- BR-ORD-08: Any state → CANCELLED: allowed only before ACCEPTED (customer owns order, or staff)
- BR-ORD-09: No backward transitions (e.g., PREPARING → ACCEPTED forbidden)

### 2.3 Ownership & Access
- BR-ORD-10: Guest orders: no persistent tracking after confirmation (Phase 2 limitation)
- BR-ORD-11: Authenticated customer: sees own orders only (permission: order.read.own)
- BR-ORD-12: Cashier: sees assigned/permitted orders (permission: order.read.assigned)
- BR-ORD-13: Barista: sees preparation queue only (permission: order.read.preparation_queue)
- BR-ORD-14: Manager/owner: sees all orders (permission: order.read.all)

## 3. Permissions & Roles

### 3.1 Role Hierarchy
- BR-PERM-01: owner_admin — all permissions
- BR-PERM-02: manager — product.*, order.*, inventory.*, report.sales.read, payment.refund (limited), selected user-management
- BR-PERM-03: cashier — product.read, order.create, order.read.assigned, order.update_unpaid, payment.accept, discount.apply
- BR-PERM-04: barista — order.read.preparation_queue, order.update_status
- BR-PERM-05: customer — product.read, order.create, order.read.own, order.cancel.own, profile.manage.own

### 3.2 Enforcement
- BR-PERM-06: Backend service layer is the permission boundary
- BR-PERM-07: Frontend hides actions as courtesy; backend validates every protected operation
- BR-PERM-08: Protected operations require valid principal in context
- BR-PERM-09: Anonymous context: public menu reads + guest order creation only
- BR-PERM-10: Invalid/expired access token → 401 (unless refresh cookie present for recovery)
- BR-PERM-11: Missing principal on protected operation → fail closed

### 3.3 Permission Claims
- BR-PERM-12: Access token carries permissions as claims (report.sales.read, payment.accept, payment.refund, order.read.preparation_queue, order.update_status)
- BR-PERM-13: Authentication-only fallback when claim absent (legacy compatibility)

## 4. Inventory (Not Yet Implemented)

### 4.1 Design Principles
- BR-INV-01: Inventory tracked at product/modifier level (future)
- BR-INV-02: Stock decrement on order acceptance (not placement) — future
- BR-INV-03: Low-stock alerts for manager/owner — future
- BR-INV-04: Supplier management separate from inventory — future

## 5. Reporting

### 5.1 Sales Reports
- BR-RPT-01: Revenue = sum of completed payments on orders (not order totals)
- BR-RPT-02: Refunds subtracted from revenue in period they occur
- BR-RPT-03: Top items ranked by quantity sold, then by revenue
- BR-RPT-04: Hourly buckets based on order creation time (local shop timezone)
- BR-RPT-05: Payment method split by recorded payment method
- BR-RPT-06: 45-day trend uses calendar days, not business days

### 5.2 Scope
- BR-RPT-07: Single shop only — no multi-location aggregation
- BR-RPT-08: No profit/margin reporting (cost prices not tracked)
- BR-RPT-09: Report data is read-only over existing orders/payments

## 6. Authentication & Sessions

### 6.1 Tokens
- BR-AUTH-01: Access token TTL: short (minutes), in-memory only
- BR-AUTH-02: Refresh token TTL: longer (days), HttpOnly cookie
- BR-AUTH-03: Refresh token rotated on every use (old invalidated)
- BR-AUTH-04: Logout revokes refresh token server-side
- BR-AUTH-05: Token issuer: "koffchak" (configured in main.go)
- BR-AUTH-06: Token audience: "koffchak-api"

### 6.2 Session Recovery
- BR-AUTH-07: On 401 with refresh cookie: client calls refreshToken mutation
- BR-AUTH-08: On logout with expired access: refresh cookie still valid for logout mutation
- BR-AUTH-09: No refresh cookie + expired access → anonymous context

## 7. Product & Menu

### 7.1 Availability
- BR-MNU-01: Category must be active to appear in public menu
- BR-MNU-02: Product must be available to appear in public menu
- BR-MNU-03: Modifier group min/max selections enforced at order placement
- BR-MNU-04: Modifier price deltas can be negative (discounts) or positive

### 7.2 Images
- BR-MNU-05: Product images optional; placeholder used when missing
- BR-MNU-06: Images stored in SeaweedFS, served via path-style S3 URLs
- BR-MNU-07: Anonymous read for product images; signed writes for uploads

## 8. Data Integrity

### 8.1 Idempotency
- BR-DATA-01: Seed data idempotent (notes='report-demo' identifies seed rows)
- BR-DATA-02: task seed safe to run repeatedly
- BR-DATA-03: task unseed removes all seed data (DB + SeaweedFS bucket)

### 8.2 Migrations
- BR-DATA-04: Goose migrations are the schema source of truth
- BR-DATA-05: sqlc queries generated from backend/db/queries/*.sql
- BR-DATA-06: Generated *.sql.go files are outputs, not edited by hand

## 9. Operational Constraints

### 9.1 Single Shop
- BR-OPS-01: No multi-tenancy, no branches, no franchises
- BR-OPS-02: One database, one SeaweedFS bucket per deployment

### 9.2 Offline-First
- BR-OPS-03: No external payment provider calls
- BR-OPS-04: No required internet connectivity for core operations
- BR-OPS-05: All totals, tax, prices computed server-side

### 9.3 Self-Hosted
- BR-OPS-06: Docker Compose for local; production uses same images
- BR-OPS-07: No SaaS dependencies, no vendor lock-in
- BR-OPS-08: Demo credentials (password123) for local dev only

## 10. Frontend Behavior

### 10.1 Staff Screens
- BR-FE-01: Actions hidden if user lacks permission (decoded from JWT)
- BR-FE-02: FORBIDDEN responses from backend handled gracefully
- BR-FE-03: Auth-only fallback when permission claim absent

### 10.2 Public Screens
- BR-FE-04: Menu browsable without authentication
- BR-FE-05: Guest checkout flow complete without login
- BR-FE-06: Order confirmation shows server-computed totals + order number

### 10.3 Phase 2 Limitations (Deliberate Gaps)
- BR-FE-07: No persistent order tracking for guests
- BR-FE-08: Staff order discovery by ID lookup only
- BR-FE-09: No refund approval workflow or history
- BR-FE-10: READY → COMPLETED transition not implemented
- BR-FE-11: No inventory UI, no staff admin UI, no menu CRUD UI