# Functional Requirements

## 0. Document control

- **Status:** Draft redesign (replaces all previous versions)
- **Date:** 2026-12-16
- **Roles:** `admin`, `cashier`, `barista`, `customer` (exactly four)
- **Companion document:** [business rules](business-rules.md) (`BR-*`). When a requirement and a rule disagree, the business rule wins.
- **Scope of this document:** what the system must do. It does not prescribe implementation, storage, or UI framework.

## 1. Actors and access model

### 1.1 Role responsibilities

**Admin** — full system access

- Manage users and roles.
- Manage products, categories, and prices.
- Manage ingredients, recipes, and inventory.
- Manage suppliers and purchases.
- Manage employees.
- Manage expenses.
- View sales and financial reports.
- Configure system settings.
- Manage promotions and discounts.

**Cashier** — sales operations

- Create customer orders.
- Add products and customizations.
- Process customer payments.
- Support cash and QR payments.
- Generate receipts.
- View order history.
- Cancel orders with appropriate permission.
- Apply authorized discounts.
- Handle customer orders.

**Barista** — order preparation

- View incoming customer orders.
- View product details and customizations.
- View drink recipes and preparation instructions.
- Update order preparation status.
- Mark orders as ready.
- View preparation queue.

**Customer** — customer access

- Register and manage their account.
- Browse products and categories.
- View product details and prices.
- Customize drinks.
- Place orders.
- Make payments.
- Track order status.
- View order history.
- Manage their profile.

### 1.2 Permission matrix

| Module             | Admin | Cashier | Barista       | Customer  |
| ------------------ | ----- | ------- | ------------- | --------- |
| Dashboard          | Full  | Limited | Limited       | —         |
| User management    | Full  | —       | —             | Own       |
| Product management | Full  | View    | View          | View      |
| Categories         | Full  | View    | View          | View      |
| POS                | Full  | Full    | —             | —         |
| Orders             | Full  | Manage  | Update status | Own       |
| Payments           | Full  | Manage  | —             | Own       |
| Order preparation  | Full  | View    | Manage        | Track own |
| Recipes            | Full  | View    | View          | —         |
| Inventory          | Full  | —       | —             | —         |
| Suppliers          | Full  | —       | —             | —         |
| Purchasing         | Full  | —       | —             | —         |
| Expenses           | Full  | —       | —             | —         |
| Employees          | Full  | —       | —             | —         |
| Reports            | Full  | Limited | —             | —         |
| Promotions         | Full  | Apply   | —             | View      |

### 1.3 Access levels

| Level          | Meaning                                                                 |
| -------------- | ----------------------------------------------------------------------- |
| `Full`         | Create, read, update, delete, and configure.                             |
| `Manage`       | Create and update operational records; no system configuration.         |
| `Limited`      | Read a restricted subset (for example today's figures only).            |
| `View`         | Read only.                                                              |
| `Update status`| Change the preparation state of orders; nothing else.                   |
| `Apply`        | Attach an existing promotion to an order; cannot create promotions.     |
| `Track own`    | Read the status of one's own orders only.                                |
| `Own`          | Access limited to the authenticated customer's own data.                |
| `—`            | No access; the API must reject the operation.                           |

`Own` means access only to the customer's own data. Every customer-scoped read and write must be filtered by the authenticated customer's identity, never by a client-supplied customer ID.

## 2. Module map

Navigation is organized into these groups:

```text
Dashboard

Sales
├── POS
├── Orders
└── Payments

Catalog
├── Products
├── Categories
└── Customizations

Inventory
├── Ingredients
├── Recipes
├── Stock
├── Suppliers
└── Purchase Orders

Business
├── Employees
├── Expenses
└── Customers

Marketing
└── Promotions

Reports
├── Sales Reports
├── Inventory Reports
└── Financial Reports

System
├── Users
├── Roles & Permissions
├── Audit Logs
└── Settings
```

## 3. Functional requirements by module

### 3.1 Authentication and accounts (`FR-AUTH`)

- **FR-AUTH-01:** A person can register a customer account with email, password, and display name.
- **FR-AUTH-02:** A registered user can log in with email and password and receives an access token and a refresh token.
- **FR-AUTH-03:** Access tokens expire; a valid refresh token issues a new token pair and rotates the old refresh token.
- **FR-AUTH-04:** A user can log out, which revokes the presented refresh token.
- **FR-AUTH-05:** A user can view and update their own profile (display name, phone, password).
- **FR-AUTH-06:** Inactive or deleted users cannot authenticate, and existing sessions stop working.
- **FR-AUTH-07:** Every request is authorized against the caller's role and permissions (`admin`, `cashier`, `barista`, `customer`) as defined in §1.2.
- **FR-AUTH-08:** Staff accounts (`admin`, `cashier`, `barista`) are created by an admin; only customers self-register.
- **FR-AUTH-09:** Anonymous visitors can read the public catalog (products, categories, prices, customizations) without an account.

### 3.2 Dashboard (`FR-DASH`)

- **FR-DASH-01:** Admin sees a full dashboard: today's sales, order counts by status, low-stock items, refunds, expenses, and recent activity.
- **FR-DASH-02:** Cashier sees a limited dashboard: today's sales, open orders, and payment totals.
- **FR-DASH-03:** Barista sees a limited dashboard: preparation queue size, orders by status, and oldest waiting order.
- **FR-DASH-04:** Customers have no dashboard; their landing area is the catalog and their own order history.

### 3.3 Products (`FR-PRD`)

- **FR-PRD-01:** Admin can create, update, archive, and restore products with name, description, price, category, SKU, availability, and image.
- **FR-PRD-02:** Admin can set a product's modifiers/customizations and their price deltas.
- **FR-PRD-03:** Cashier, barista, and customer can view available products; staff can view unavailable ones.
- **FR-PRD-04:** Product images are stored in object storage; the API returns the URL path used to serve them.
- **FR-PRD-05:** Archived products are not sellable and are hidden from the customer catalog, but remain visible in historical orders.

### 3.4 Categories (`FR-CAT`)

- **FR-CAT-01:** Admin can create, update, reorder, activate, deactivate, and archive categories.
- **FR-CAT-02:** Cashier, barista, and customer can view active categories.
- **FR-CAT-03:** Products can be filtered by category.

### 3.5 Customizations (`FR-CSTM`)

- **FR-CSTM-01:** Admin can define modifier groups (name, minimum, maximum, required, sort order) and modifiers (name, price delta, availability, sort order).
- **FR-CSTM-02:** Admin can attach modifier groups to products and order them.
- **FR-CSTM-03:** Customers and cashiers can select modifiers while ordering, within the group's constraints.

### 3.6 POS (`FR-POS`)

- **FR-POS-01:** Cashier and admin can open the POS, search/browse products, build a cart, and attach a customer (or keep it a walk-in).
- **FR-POS-02:** The POS shows line totals, subtotal, discounts, tax, and total, all computed by the server.
- **FR-POS-03:** Cashier can attach an active promotion to the order if authorized.
- **FR-POS-04:** Cashier takes full payment (cash or QR) to settle a pending order before accepting/finalizing it (BR-PAY-11).
- **FR-POS-05:** Cashier can print/show a receipt after payment.
- **FR-POS-06:** Cashier can cancel an unsettled order; cancelling a paid order follows payment rules (§3.7).
- **FR-POS-07:** Baristas and customers have no POS access.

### 3.7 Orders and payments (`FR-ORD`, `FR-PAY`)

- **FR-ORD-01:** An order has a unique human-readable number, a status, an order type (walk-in, takeaway, dine-in), line items with price snapshots, totals, and timestamps.
- **FR-ORD-02:** Customers can place orders for themselves; cashiers and admins can place orders for any customer or a walk-in.
- **FR-ORD-03:** Order status follows the lifecycle in §3.8/BR-ORD; transitions are validated server-side.
- **FR-ORD-04:** Customers can read only their own orders; staff can read orders according to §1.2.
- **FR-ORD-05:** Customers can cancel their own order only while it is pending; staff cancellation follows §1.2.
- **FR-ORD-06:** Every status change is recorded with actor and timestamp.
- **FR-PAY-01:** Payment methods are cash and QR (the set may be extended by configuration).
- **FR-PAY-02:** A payment is recorded against an order and reduces its outstanding balance; partial payments are supported.
- **FR-PAY-03:** A refund can be issued against a paid order by a permitted actor.
- **FR-PAY-04:** Customers can pay for their own orders only; cashiers can take payments for any order.
- **FR-PAY-05:** A payment or refund returns a receipt-ready record (order number, amount, method, reference, timestamp, cashier).
- **FR-PAY-06:** Orders and payments appear in the customer's history.

### 3.8 Order preparation (`FR-PREP`)

- **FR-PREP-01:** Barista sees the preparation queue of fully paid `ACCEPTED` and `PREPARING` orders ordered oldest first (BR-PAY-11).
- **FR-PREP-02:** A queue entry shows items, quantities, selected customizations, and special instructions, without unnecessary customer personal data.
- **FR-PREP-03:** Barista can move an order from accepted to preparing, and preparing to ready.
- **FR-PREP-04:** Barista can mark an order ready; only a cashier/admin can complete it.
- **FR-PREP-05:** Cashier and admin can view the queue; customer can track the status of their own order.
- **FR-PREP-06:** Barista can view a drink's recipe and preparation instructions while preparing it.

### 3.9 Recipes (`FR-RCP`)

- **FR-RCP-01:** Admin can create recipes for products: ingredient, quantity, unit, and optional preparation instructions.
- **FR-RCP-02:** A recipe may define a yield (for example, a batch producing several cups).
- **FR-RCP-03:** Cashier and barista can view recipes; customers cannot.

### 3.10 Inventory (`FR-INV`)

- **FR-INV-01:** Admin can manage ingredients (name, unit, stock quantity, low-stock threshold, supplier).
- **FR-INV-02:** Admin can see current stock and the stock movement history.
- **FR-INV-03:** Admin can adjust stock manually, with a reason.
- **FR-INV-04:** The system records stock consumption when an order is completed, based on recipes.
- **FR-INV-05:** Low-stock ingredients are flagged on the dashboard and in inventory reports.
- **FR-INV-06:** Stock is tracked in a base unit per ingredient and never goes negative (BR-INV).

### 3.11 Suppliers and purchasing (`FR-SUP`, `FR-PUR`)

- **FR-SUP-01:** Admin can create, update, deactivate, and list suppliers with contact details.
- **FR-PUR-01:** Admin can create purchase orders against a supplier with line items, quantities, and unit costs.
- **FR-PUR-02:** Admin can move a purchase order through draft → ordered → received → cancelled.
- **FR-PUR-03:** Receiving a purchase order increases ingredient stock and records the cost.
- **FR-PUR-04:** Cashier, barista, and customer have no access.

### 3.12 Expenses (`FR-EXP`)

- **FR-EXP-01:** Admin can record expenses (date, category, amount, note, optional receipt).
- **FR-EXP-02:** Admin can list, filter, update, and delete expenses; every change is audited.
- **FR-EXP-03:** Expenses appear in financial reports.

### 3.13 Employees (`FR-EMP`)

- **FR-EMP-01:** Admin can create, update, deactivate, and list employee records (name, email, phone, position, hire date, role).
- **FR-EMP-02:** Creating an employee creates or links a staff user account with a role (`admin`, `cashier`, `barista`).
- **FR-EMP-03:** Deactivated employees cannot log in.
- **FR-EMP-04:** Admin cannot remove or demote the last active admin.

### 3.14 Customers (`FR-CUST`)

- **FR-CUST-01:** Admin and cashier can search customers and view their order history (cashier: for handling orders).
- **FR-CUST-02:** A customer can view and edit their own profile.
- **FR-CUST-03:** Customer records are retained for order history; deletion anonymizes personal data rather than orphaning financial records.

### 3.15 Promotions (`FR-PROMO`)

- **FR-PROMO-01:** Admin can create, update, deactivate, and list promotions (code, type, value, validity window, usage limits).
- **FR-PROMO-02:** Cashier can apply an active promotion to an order.
- **FR-PROMO-03:** Customers can see active public promotions.
- **FR-PROMO-04:** Promotions are managed only by admin.

### 3.16 Reports (`FR-RPT`)

- **FR-RPT-01:** Sales reports: orders, gross sales, discounts, refunds, net sales, top products, payment-method split, per-period trend. Admin full; cashier limited (today only).
- **FR-RPT-02:** Inventory reports: stock on hand, stock movements, low-stock list, consumption per product. Admin only.
- **FR-RPT-03:** Financial reports: revenue, refunds, expenses, purchasing costs, and profit for a period. Admin only.
- **FR-RPT-04:** Reports use the shop timezone and exclude cancelled orders from sales.
- **FR-RPT-05:** Reports can be filtered by date range and exported.

### 3.17 System administration (`FR-USR`, `FR-ROLE`, `FR-AUD`, `FR-SET`)

- **FR-USR-01:** Admin can list, create, update, deactivate, and reassign roles for users.
- **FR-USR-02:** Customers can read and update their own account only.
- **FR-ROLE-01:** The system defines exactly four roles: `admin`, `cashier`, `barista`, `customer`.
- **FR-ROLE-02:** Admin can view the permission matrix and change a user's role; permission definitions themselves are fixed by the product.
- **FR-AUD-01:** The system records an audit entry for privileged changes (who, when, action, entity, before/after summary).
- **FR-AUD-02:** Admin can search and read audit logs; other roles cannot.
- **FR-SET-01:** Admin can configure shop name, currency, timezone, tax rate, receipt footer, and payment methods enabled.
- **FR-SET-02:** Settings are readable by staff where operationally needed; only admin can change them.

### 3.18 Media storage (`FR-MEDIA`)

- **FR-MEDIA-01:** Product images and other files are stored in SeaweedFS through the backend.
- **FR-MEDIA-02:** Media is served by the backend under a stable path; clients never receive storage credentials.
- **FR-MEDIA-03:** Only permitted staff can upload or replace media; public reads are limited to product media.

### 3.19 API and cross-cutting (`FR-API`)

- **FR-API-01:** The API is GraphQL and its schema is the source of truth for client codegen.
- **FR-API-02:** Every protected operation fails closed without a valid principal and permission.
- **FR-API-03:** Errors return a stable machine-readable code (for example `BAD_USER_INPUT`, `FORBIDDEN`, `NOT_FOUND`, `INSUFFICIENT_BALANCE`, `INVALID_STATE`) plus a human-readable message.
- **FR-API-04:** Money is transmitted as decimal strings and calculated on the server; clients never compute authoritative totals.
- **FR-API-05:** List operations support pagination and relevant filters.
- **FR-API-06:** The frontend hides actions the current user cannot perform, but the backend remains the permission boundary.

## 4. Non-functional requirements (`NFR`)

- **NFR-01 (Accessibility):** Customer and staff screens meet WCAG 2.1 AA for keyboard use, contrast, and labels.
- **NFR-02 (Security):** Passwords are hashed with a memory-hard algorithm; tokens are short-lived; all authorization is enforced server-side.
- **NFR-03 (Auditability):** Financial and privileged mutations are attributable to a user and timestamp.
- **NFR-04 (Responsiveness):** The POS and preparation queue remain usable on a tablet-sized screen.
- **NFR-05 (Data safety):** Financial records are append-only in practice; corrections are made by refunds or recorded adjustments.

## 5. Out of scope (this design)

- Payroll, scheduling, and time clocks.
- Multi-tenant or multi-shop deployments.
- Delivery logistics and third-party delivery integrations.
- Hardware integrations (scales, printers beyond a browser receipt view).
- Loyalty points and gift cards.
- Online card acquiring (QR and cash are the in-scope payments; card/online may be enabled later by configuration).

## 6. Traceability

Each functional requirement maps to one or more business rules in [business-rules.md](business-rules.md). Every `BR-*` rule is expected to become at least one automated test when implemented (see BR-GEN-05).
