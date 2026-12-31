# Business Rules

## 0. Document control

- **Status:** Draft redesign (replaces all previous versions)
- **Date:** 2026-12-16
- **Roles:** `admin`, `cashier`, `barista`, `customer`
- **Companion document:** [functional requirements](functional-requirements.md) (`FR-*`)
- **Precedence:** business rules are authoritative. If a functional requirement conflicts with a rule, the rule wins and the requirement is corrected.
- **Format:** each rule is a single, testable statement with an ID. Rules marked **(MUST)** are non-negotiable invariants.

## 1. General and data integrity (`BR-GEN`)

- **BR-GEN-01:** The system has exactly four roles: `admin`, `cashier`, `barista`, `customer`. There are no other roles. **(MUST)**
- **BR-GEN-02:** Each user account has exactly one role. Changing a role replaces the previous one.
- **BR-GEN-03:** Money is stored and calculated in integer minor units (cents) of a single shop currency, using decimal-safe arithmetic. Floating point must never determine a monetary value. **(MUST)**
- **BR-GEN-04:** The shop currency is defined once in settings; an order snapshots the currency used at creation.
- **BR-GEN-05:** Every rule in this document must be covered by at least one automated test when implemented. A change without tests is incomplete. **(MUST)**
- **BR-GEN-06:** A rejected operation returns a stable error code and writes nothing. Multi-step operations are atomic: either all effects (including audit) are committed or none are. **(MUST)**
- **BR-GEN-07:** Timestamps are stored in UTC and displayed in the shop timezone.
- **BR-GEN-08:** Clients may never determine prices, totals, taxes, discounts, stock levels, permissions, or order status directly; the server validates or computes them. **(MUST)**
- **BR-GEN-09:** Financial records (orders, payments, refunds, stock movements, audit entries) are never hard-deleted. Corrections use refunds, adjustments, or new records. **(MUST)**
- **BR-GEN-10:** Public identifiers are opaque strings; internal sequence numbers are not authorization.

## 2. Identity, roles and access (`BR-ACC`)

- **BR-ACC-01:** Authorization is enforced server-side on every operation. Hiding a UI action is not a control. **(MUST)**
- **BR-ACC-02:** The permission matrix in FR §1.2 is the complete access model. An operation not granted to a role is rejected with `FORBIDDEN`.
- **BR-ACC-03:** Customer-scoped data (`Own`) is filtered by the authenticated user's identity from the session. A client-supplied customer ID is never trusted for authorization. **(MUST)**
- **BR-ACC-04:** Anonymous visitors may read the public catalog only (active categories, available products, prices, customizations). Any other operation requires authentication.
- **BR-ACC-05:** Passwords are stored only as a memory-hard hash; plaintext is never logged or returned.
- **BR-ACC-06:** Access tokens are short-lived. Refresh tokens are opaque, stored hashed, single-use (rotated on refresh), and revoked on logout or account deactivation.
- **BR-ACC-07:** An inactive user cannot log in, and existing refresh tokens are revoked when the user is deactivated.
- **BR-ACC-08:** Only an admin can create or change staff accounts. Self-registration always creates a `customer`. **(MUST)**
- **BR-ACC-09:** The last active `admin` cannot be deactivated, demoted, or deleted. **(MUST)**
- **BR-ACC-10:** A user can read and modify only their own profile unless they are an admin.

## 3. Catalog (`BR-CAT`)

- **BR-CAT-01:** Product prices and modifier deltas are non-negative decimals with at most two decimal places.
- **BR-CAT-02:** A product is sellable only when it is active, available, not archived, and belongs to an active category (or no category). Otherwise ordering it is rejected.
- **BR-CAT-03:** A product with historical order items is archived, never deleted.
- **BR-CAT-04:** A category with products cannot be hard-deleted; it is deactivated. Deactivated categories hide their products from the customer catalog.
- **BR-CAT-05:** Modifier groups satisfy `0 <= minSelections <= maxSelections`, and a required group has `minSelections >= 1`. **(MUST)**
- **BR-CAT-06:** A modifier selection is valid only if every selected modifier belongs to one of the product's attached groups and each group's min/max/required constraints are satisfied. Invalid selections are rejected with `BAD_USER_INPUT`.
- **BR-CAT-07:** A product image must be an allowed image content type and is stored in object storage; the database stores only the media key/path.
- **BR-CAT-08:** Price changes affect only new orders. Existing orders keep their snapshotted line prices. **(MUST)**

## 4. Pricing, tax and promotions (`BR-PRICE`)

- **BR-PRICE-01:** Line total = (product unit price + selected modifier deltas) × quantity, rounded to the minor unit.
- **BR-PRICE-02:** Order subtotal = sum of line totals. Tax = round-half-up(discounted subtotal × tax rate). Total = discounted subtotal + tax. **(MUST)**
- **BR-PRICE-03:** A discount is applied to the subtotal and can never make the discounted subtotal negative. **(MUST)**
- **BR-PRICE-04:** A manual discount is an admin operation. A cashier may only attach an existing active promotion (matrix `Apply`).
- **BR-PRICE-05:** Tax rate comes from shop settings at order creation and is snapshotted on the order.

## 5. Promotions (`BR-PROMO`)

- **BR-PROMO-01:** A promotion is usable only while active and inside its validity window.
- **BR-PROMO-02:** A promotion has a type (percentage or fixed amount), a value, and optional limits (minimum order subtotal, maximum discount, total uses, uses per customer).
- **BR-PROMO-03:** At most one promotion applies to an order unless the promotion explicitly allows stacking.
- **BR-PROMO-04:** A percentage discount is `0 < value <= 100`; a fixed discount is `0 < value` and is capped at the subtotal.
- **BR-PROMO-05:** Applying an ineligible or exhausted promotion is rejected with `BAD_USER_INPUT`; the order is unchanged.
- **BR-PROMO-06:** Only an admin creates, edits, or deactivates promotions. A cashier can only apply one.

## 6. Order lifecycle (`BR-ORD`)

- **BR-ORD-01:** Order states are `PENDING`, `ACCEPTED`, `PREPARING`, `READY`, `COMPLETED`, `CANCELLED`. `COMPLETED` and `CANCELLED` are terminal. **(MUST)**
- **BR-ORD-02:** Only these transitions are allowed:

  | From | To | Actor |
  | --- | --- | --- |
  | `PENDING` | `ACCEPTED` | cashier, admin |
  | `PENDING` | `CANCELLED` | customer (own order only), cashier, admin |
  | `ACCEPTED` | `PREPARING` | barista, admin |
  | `ACCEPTED` | `CANCELLED` | cashier, admin |
  | `PREPARING` | `READY` | barista, admin |
  | `PREPARING` | `CANCELLED` | admin only |
  | `READY` | `COMPLETED` | cashier, admin |
  | `READY` | `CANCELLED` | admin only |

  Any other transition is rejected with `INVALID_STATE`.
- **BR-ORD-03:** A customer can cancel only their own order and only while it is `PENDING`.
- **BR-ORD-04:** An order can be `COMPLETED` only when its outstanding balance is zero. An admin may force completion with a recorded reason, which is audited. **(MUST)**
- **BR-ORD-05:** An order that has received any payment cannot be `CANCELLED` unless its net paid amount is zero after refunds. **(MUST)**
- **BR-ORD-06:** Order numbers are unique and assigned by the server at creation.
- **BR-ORD-07:** Order line items snapshot product name, unit price, modifier names/deltas, and line total at creation. Later catalog changes never rewrite history.
- **BR-ORD-08:** An order with zero items cannot be created. Quantity is an integer `>= 1`.
- **BR-ORD-09:** Status changes are recorded with actor, timestamp, from-state, and to-state.
- **BR-ORD-10:** Concurrent status updates use optimistic concurrency: an update based on a stale state is rejected with `INVALID_STATE`.

## 7. Payments and refunds (`BR-PAY`)

- **BR-PAY-01:** Payment methods are `CASH` and `QR` (additional methods only if enabled in settings).
- **BR-PAY-02:** A payment amount is `> 0` and may not exceed the order's outstanding balance. Overpayment is rejected with `INSUFFICIENT_BALANCE`. **(MUST)**
- **BR-PAY-03:** Outstanding balance = order total − (successful payments − successful refunds).
- **BR-PAY-04:** A `QR` payment records an external reference; it must be unique per payment to make retries idempotent.
- **BR-PAY-05:** A refund amount is `> 0` and may not exceed the net paid amount. **(MUST)**
- **BR-PAY-06:** Refunds are issued only by admin or cashier (matrix `Payments: Manage`); a customer can pay but never refund.
- **BR-PAY-07:** A customer can pay only for their own order.
- **BR-PAY-08:** Payments and refunds are immutable records. Corrections are new refund/adjustment records.
- **BR-PAY-09:** No payment or refund can be recorded against a `CANCELLED` order.
- **BR-PAY-10:** A receipt contains order number, shop identity, timestamp, line items, discounts, tax, total, payments, method, and cashier when applicable.
- **BR-PAY-11:** Pay up front — an order must have an outstanding balance of zero before it can transition from `PENDING` to `ACCEPTED`; unpaid or partially paid orders stay `PENDING` and never enter preparation. **(MUST)**

## 8. Order preparation (`BR-PREP`)

- **BR-PREP-01:** The preparation queue view contains paid `ACCEPTED` and `PREPARING` orders, oldest accepted first (FIFO); an optional "all" view for preparation-permitted staff also includes `READY` orders; see BR-PAY-11.
- **BR-PREP-02:** The queue exposes items, quantities, customizations, and notes; it hides customer email/phone except for the name on the ticket.
- **BR-PREP-03:** A barista can only move `ACCEPTED → PREPARING` and `PREPARING → READY`; other transitions are rejected.
- **BR-PREP-04:** Marking ready does not complete the order; completion is a cashier/admin action.
- **BR-PREP-05:** A customer can track only their own order status and receives no other customers' queue data.
- **BR-PREP-06:** Recipes and preparation instructions are visible to `barista`, `cashier`, and `admin`, never to `customer`.

## 9. Recipes and inventory (`BR-RCP`, `BR-INV`)

- **BR-RCP-01:** A recipe line references an existing ingredient, has `quantity > 0`, and uses the ingredient's unit or a convertible unit.
- **BR-RCP-02:** Recipe yield is `>= 1`; consumption per item = line quantity ÷ yield.
- **BR-RCP-03:** A product may have no recipe; it then consumes no stock.
- **BR-INV-01:** Stock quantities are decimal values with at most three decimal places and can never be negative. **(MUST)**
- **BR-INV-02:** Every stock change is a movement with type (`sale`, `purchase`, `adjustment`, `waste`, `return`), quantity delta, reason, actor, and timestamp.
- **BR-INV-03:** Completing an order consumes recipe quantities for its items in the same transaction as the completion. If stock is insufficient, completion is rejected and an admin must adjust stock first.
- **BR-INV-04:** Manual adjustments require a reason and an admin role.
- **BR-INV-05:** A purchase receipt increases stock exactly once; duplicate receipt of the same purchase order is rejected.
- **BR-INV-06:** Low-stock is reported when quantity is at or below the configured threshold.
- **BR-INV-07:** Ingredient units are fixed at creation; quantities are stored in the ingredient's base unit.

## 10. Suppliers and purchasing (`BR-PUR`)

- **BR-PUR-01:** A purchase order references one active supplier and at least one line with `quantity > 0` and `unitCost >= 0`.
- **BR-PUR-02:** Purchase order states are `DRAFT → ORDERED → RECEIVED`, with `DRAFT`/`ORDERED → CANCELLED`. `RECEIVED` and `CANCELLED` are terminal.
- **BR-PUR-03:** A `DRAFT` can be edited; an `ORDERED` purchase order is immutable except for cancellation.
- **BR-PUR-04:** Receiving records the actual received quantities (partial receipts allowed), adds stock movements, and updates the supplier cost. A line cannot be over-received.
- **BR-PUR-05:** Only an admin can manage suppliers and purchase orders.

## 11. Expenses (`BR-EXP`)

- **BR-EXP-01:** An expense has a date, category, amount `> 0`, and a description.
- **BR-EXP-02:** Only an admin can create, edit, or delete expenses; every change is audited.
- **BR-EXP-03:** Expenses are included in financial reports by their expense date in the shop timezone.

## 12. Employees and users (`BR-EMP`)

- **BR-EMP-01:** An employee is a staff user with role `admin`, `cashier`, or `barista`; customers are never employees.
- **BR-EMP-02:** Email addresses are unique across user accounts (case-insensitive).
- **BR-EMP-03:** Deactivating an employee revokes their sessions and refresh tokens immediately.
- **BR-EMP-04:** An employee with financial history is deactivated, never deleted.
- **BR-EMP-05:** Role changes take effect at the next token issuance; existing tokens expire within their short lifetime.
- **BR-EMP-06:** Admin cannot deactivate, demote, or delete the last active admin (see BR-ACC-09).

## 13. Customers and privacy (`BR-CUST`)

- **BR-CUST-01:** Self-registration creates only `customer` accounts.
- **BR-CUST-02:** A customer can read and update only their own profile and orders.
- **BR-CUST-03:** Account deletion anonymizes personal fields but keeps orders and payments for financial history.
- **BR-CUST-04:** Staff see customer contact data only where operationally needed (POS, order handling); the preparation queue hides it.

## 14. Reports (`BR-RPT`)

- **BR-RPT-01:** Periods use the shop timezone with inclusive start and exclusive end.
- **BR-RPT-02:** Cancelled orders are excluded from sales figures. **(MUST)**
- **BR-RPT-03:** Definitions, used consistently by every report:
  - **Gross sales:** sum of successful payments received in the period.
  - **Refunds:** sum of successful refunds issued in the period.
  - **Net sales:** gross sales − refunds.
  - **Discounts:** sum of discounts on non-cancelled orders created in the period (informational).
  - **Profit:** net sales − expenses in the period − received purchase costs in the period.
- **BR-RPT-04:** Top products and category breakdowns come from non-cancelled order items in the period.
- **BR-RPT-05:** Payment-method split sums to gross sales for the period.
- **BR-RPT-06:** Report access follows the matrix: admin full, cashier limited to today's sales, barista and customer none.
- **BR-RPT-07:** Inventory reports read stock movements; they never recompute stock from sales alone.

## 15. Audit and settings (`BR-AUD`, `BR-SET`)

- **BR-AUD-01:** Privileged mutations (users, roles, prices, promotions, settings, stock adjustments, refunds, forced completion) write an audit entry with actor, action, entity, and before/after summary, in the same transaction. **(MUST)**
- **BR-AUD-02:** Audit entries are append-only and readable by admin only.
- **BR-SET-01:** Tax rate is within `[0, 1]` with five decimal places; currency is an ISO 4217 code; timezone is a valid IANA name.
- **BR-SET-02:** Setting changes are audited and affect only orders created afterwards.
- **BR-SET-03:** Disabling a payment method does not alter recorded payments.

## 16. Media (`BR-MEDIA`)

- **BR-MEDIA-01:** Only `admin` (or permitted staff for product management) can upload or replace media; public reads are limited to product media.
- **BR-MEDIA-02:** Uploads are limited to an allowlist of image content types and a maximum size; the stored content type is derived from validated content, not the filename.
- **BR-MEDIA-03:** Object keys are server-generated, sanitized paths; clients never choose arbitrary keys and never receive storage credentials. **(MUST)**
- **BR-MEDIA-04:** Replacing a product image keeps the old object until the product update commits, then deletes it.
- **BR-MEDIA-05:** Login-screen images use the same upload validation and server-generated `login-screen/` keys as product media. The single active image is publicly readable (anonymous); upload, set-active, and delete require the `login_screen.manage` permission (admin only) and are audited in the same transaction. Deleting the active image leaves no active image.

## 17. Chat storage (`BR-CHAT`)

- **BR-CHAT-01:** Chat queries and mutations require an authenticated principal; anonymous requests fail closed. **(MUST)**
- **BR-CHAT-02:** Chats are private to their owner; no user (including another admin) can read, append to, rename, or delete another user's chat. **(MUST)**
- **BR-CHAT-03:** Chat titles are trimmed and limited to 1–120 characters; an omitted title defaults to `New chat`.
- **BR-CHAT-04:** Appended messages require a valid role (`user`, `assistant`, `system`, `tool`) and a non-empty JSON array of object parts, at most 50 messages per append, at most 50 messages per chat, and at most 100,000 characters of total text per append. **(MUST)**
- **BR-CHAT-05:** Appending messages inserts them in order and updates the chat's `updated_at` in the same transaction; chats are listed newest first.
- **BR-CHAT-06:** Deleting a chat is owner-only and removes its messages with it.

## 18. Testability

- Every `BR-*` rule becomes at least one automated test (unit, integration, or end-to-end) when the corresponding feature is implemented.
- Tests assert observable behavior (API response, persisted state, emitted error code), not internal implementation details.
- A bug fix includes a regression test that fails before the fix and passes after.
