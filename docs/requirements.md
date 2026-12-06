 
# Restaurant SaaS — Technical Architecture Blueprint

**Target market:** India  
**Backend:** Go (Golang)  
**Database:** PostgreSQL  
**Web frontend:** React + TypeScript  
**Native POS:** React Native + Expo  
**Architecture:** Modular monolith  
**Deployment:** Cloud-hosted, multi-tenant SaaS

---

## 1. Architecture decisions

| Area | Decision |
|---|---|
| Backend | Go |
| Web frontend | React + TypeScript |
| Native POS | React Native + Expo |
| Database | PostgreSQL |
| Cache and temporary data | Redis |
| API | REST + OpenAPI |
| Real-time communication | WebSockets |
| Background processing | Go workers |
| File storage | S3-compatible object storage |
| Deployment | Docker, initially a modular monolith |
| Market | India first |
| Accounting | Flexible accounting books based on legal entities |
| Global warehouse | Optional business-level feature |
| POS | Native application with offline-first functionality |

### Main architectural principle

Use one backend application with clearly separated business modules.

Do not start with microservices. A modular monolith is easier to develop, deploy, debug and maintain when the development team is small. Modules can be separated into services later if there is a genuine scaling or organizational need.

---

## 2. Overall system architecture

```text
                    CLIENT APPLICATIONS
        ┌──────────────────┬────────────────────┐
        │                  │                    │
   React Web App      Native POS App       Future Mobile App
   Owner / Admin      React Native          Owner / Manager
   Accounts           Offline-first         Notifications
   Procurement        Orders / Payments     Approvals
   Warehouse          Tables / KDS          Reports
        │                  │                    │
        └──────────────────┴────────────────────┘
                           │
                      HTTPS / REST
                       WebSockets
                           │
                  ┌───────────────────┐
                  │    Go Backend     │
                  │                   │
                  │ Authentication    │
                  │ Authorization     │
                  │ Business          │
                  │ Outlets           │
                  │ POS / Sales       │
                  │ Inventory         │
                  │ Accounts          │
                  │ Procurement       │
                  │ Warehouse         │
                  │ Reporting         │
                  │ Audit             │
                  └───────────────────┘
                           │
             ┌─────────────┼──────────────┐
             │             │              │
        PostgreSQL       Redis        Background
                                      Workers
             │                            │
             └─────────────┬──────────────┘
                           │
                    External Services
                 Payment / GST / SMS / Email
```

### Application responsibilities

**React web application**
- Business-wide dashboard
- Outlet management
- User and role management
- Accounts and financial reports
- Procurement and vendor management
- Global warehouse management
- Inventory reports
- Business settings

**Native POS application**
- Order creation and billing
- Dine-in, takeaway and delivery
- Table management
- Payment collection
- Discounts and refunds
- Kitchen order communication
- Receipt printing
- Offline order creation and synchronization

**Future mobile application**
- Owner notifications
- Sales monitoring
- Purchase approvals
- Stock counting
- Transfer approvals
- Manager operations

The native POS should not depend on a continuous internet connection for basic order-taking and billing. Some operations, such as payment gateway confirmation, cloud reporting and cross-outlet stock transfers, will naturally require connectivity.

---

## 3. Go backend project structure

Use a feature-oriented structure. Each module owns its business logic, application services and database access.

Suggested structure:

```text
restaurant-saas/
│
├── cmd/
│   ├── api/
│   │   └── main.go
│   ├── worker/
│   │   └── main.go
│   └── migrate/
│       └── main.go
│
├── internal/
│   │
│   ├── platform/
│   │   ├── config/
│   │   ├── database/
│   │   ├── redis/
│   │   ├── logger/
│   │   ├── middleware/
│   │   ├── httpserver/
│   │   ├── eventbus/
│   │   ├── storage/
│   │   └── telemetry/
│   │
│   ├── auth/
│   │   ├── domain/
│   │   ├── service/
│   │   ├── repository/
│   │   └── handler/
│   │
│   ├── business/
│   ├── membership/
│   ├── authorization/
│   ├── outlet/
│   ├── employee/
│   ├── subscription/
│   │
│   ├── menu/
│   ├── table/
│   ├── pos/
│   ├── orders/
│   ├── kitchen/
│   ├── payments/
│   │
│   ├── inventory/
│   ├── recipes/
│   ├── vendors/
│   ├── procurement/
│   ├── warehouse/
│   │
│   ├── accounting/
│   ├── expenses/
│   ├── assets/
│   ├── tax/
│   ├── reporting/
│   │
│   ├── notifications/
│   ├── audit/
│   └── support/
│
├── migrations/
│   ├── 000001_initial_schema.up.sql
│   ├── 000001_initial_schema.down.sql
│   └── ...
│
├── api/
│   ├── openapi.yaml
│   └── schemas/
│
├── pkg/
│   ├── money/
│   ├── pagination/
│   └── validation/
│
├── configs/
├── deployments/
│   ├── docker/
│   └── compose/
│
├── scripts/
├── tests/
│   ├── integration/
│   └── e2e/
│
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

### Internal module structure

For example, the accounting module:

```text
internal/accounting/
│
├── domain/
│   ├── account.go
│   ├── journal_entry.go
│   ├── accounting_book.go
│   └── financial_period.go
│
├── service/
│   ├── journal_service.go
│   ├── account_service.go
│   └── posting_service.go
│
├── repository/
│   ├── postgres/
│   └── interfaces.go
│
├── handler/
│   └── http/
│
└── events/
```

Use these responsibilities:

- **domain:** entities, business rules and invariants.
- **service:** use cases and transaction orchestration.
- **repository:** database operations and interfaces.
- **handler:** HTTP request/response handling.
- **events:** events published by the module.

Avoid putting business logic inside HTTP handlers or allowing one module to directly modify another module's database tables.

---

## 4. Module boundaries

Each module should have a clear responsibility and communicate through application services or domain events.

| Module | Responsibility |
|---|---|
| Auth | Login, sessions, tokens, password management |
| Business | Business/organization profile |
| Membership | Users belonging to businesses |
| Authorization | Roles, permissions and access scopes |
| Outlet | Restaurant branches and settings |
| Employee | Employee profiles and employment records |
| Menu | Menus, categories, items and modifiers |
| Table | Tables, sections and reservations |
| POS | Billing interface and register sessions |
| Orders | Order lifecycle and order items |
| Kitchen | KDS tickets and preparation status |
| Payments | Payment collection, refunds and reconciliation |
| Inventory | Outlet stock, stock movements and stock counts |
| Recipes | Ingredients, recipes and theoretical consumption |
| Vendors | Supplier information and price lists |
| Procurement | Purchase requests, purchase orders and receiving |
| Warehouse | Central storage and outlet stock transfers |
| Accounting | Accounting books, ledgers and journal entries |
| Expenses | Expense recording and approval |
| Tax | GST configuration and tax calculations |
| Assets | Equipment, maintenance and depreciation |
| Reporting | Business and outlet reports |
| Subscription | Plans, feature entitlements and billing |
| Audit | User and transaction activity history |
| Support | Controlled SaaS support access |

### Module dependency rules

1. POS should use the Payments module for payment operations.
2. Orders should publish order lifecycle events.
3. Inventory should consume recipe and sales events to calculate stock consumption.
4. Procurement should request receiving operations through Inventory or Warehouse services.
5. Accounting should receive financial posting requests from approved business workflows.
6. Reporting should read authorized data and reporting projections, rather than changing operational records.
7. Audit should record important changes across all modules.

For example:

`Order Paid → Sales Event → Accounting Posting → Financial Reports`

An event should not automatically mean that a transaction is financially finalized. The receiving module must validate the event and its accounting implications.

---

## 5. PostgreSQL database design

Start with one PostgreSQL database and a shared schema for all customers.

Use explicit business and outlet ownership fields. Avoid creating a separate database for every restaurant at the beginning.

### 5.1 Platform and business tables

| Table | Important columns |
|---|---|
| users | id, name, email, phone, password_hash, status |
| businesses | id, name, legal_name, business_type, status |
| business_memberships | id, business_id, user_id, status |
| outlets | id, business_id, name, code, address, status |
| business_settings | id, business_id, setting_key, setting_value |
| subscriptions | id, business_id, plan_id, status |
| plans | id, name, configuration |
| feature_entitlements | id, business_id, feature_key, enabled |

A user should be able to belong to multiple businesses.

Do not store a single `business_id` on the user as the sole representation of membership.

### 5.2 Roles and permissions

| Table | Important columns |
|---|---|
| roles | id, business_id, name |
| permissions | id, module, action |
| role_permissions | role_id, permission_id |
| membership_roles | membership_id, role_id |
| membership_outlet_access | membership_id, outlet_id |
| membership_warehouse_access | membership_id, warehouse_id |

Examples of permissions:

- `pos.order.create`
- `pos.order.cancel`
- `accounts.invoice.view`
- `accounts.invoice.approve`
- `inventory.stock.adjust`
- `warehouse.transfer.approve`
- `users.manage`

Authorization must check both the permission and the resource scope.

### 5.3 Accounting tables

Accounting must support different legal and organizational structures.

| Table | Important columns |
|---|---|
| legal_entities | id, business_id, legal_name, gstin, status |
| accounting_books | id, business_id, legal_entity_id, name, currency, status |
| chart_of_accounts | id, accounting_book_id, account_code, name, account_type |
| journal_entries | id, accounting_book_id, entry_number, date, status |
| journal_entry_lines | id, journal_entry_id, account_id, debit, credit, outlet_id |
| financial_periods | id, accounting_book_id, start_date, end_date, status |
| sales_invoices | id, business_id, outlet_id, accounting_book_id, invoice_number, total |
| purchase_invoices | id, business_id, outlet_id, accounting_book_id, vendor_id, total |
| payments | id, business_id, outlet_id, accounting_book_id, amount, method |
| expenses | id, business_id, outlet_id, accounting_book_id, amount, category_id |

**Accounting design rule:**

An outlet does not necessarily need its own accounting book.

- One legal entity with five outlets: one accounting book with outlet-level dimensions may be appropriate.
- Five legally separate entities: each entity may have its own accounting book.
- A business with a more complex structure: multiple accounting books can be supported.

Allow consolidation across books, but do not combine financial statements without considering intercompany transactions and eliminations.

All finalized journal entries must balance:

`Total Debits = Total Credits`

Use a proper decimal/numeric representation for monetary values. Never use floating-point types for financial calculations.

### 5.4 POS and order tables

| Table | Important columns |
|---|---|
| pos_registers | id, outlet_id, name, status |
| pos_sessions | id, register_id, opened_by, opening_amount, closed_at |
| orders | id, business_id, outlet_id, order_number, order_type, status |
| order_items | id, order_id, menu_item_id, quantity, unit_price |
| order_item_modifiers | id, order_item_id, modifier_id, price |
| order_status_history | id, order_id, old_status, new_status |
| tables | id, outlet_id, section_id, table_number, capacity |
| kitchen_tickets | id, order_id, station_id, status |
| payment_transactions | id, order_id, payment_id, amount, status |
| refunds | id, payment_id, amount, reason, status |

Keep orders, invoices and payment transactions separate. They represent different stages of the business transaction.

### 5.5 Inventory tables

| Table | Important columns |
|---|---|
| inventory_items | id, business_id, name, base_unit_id |
| units_of_measure | id, name, abbreviation |
| inventory_categories | id, business_id, name |
| stock_locations | id, business_id, outlet_id, warehouse_id, name |
| stock_balances | id, stock_location_id, inventory_item_id, quantity |
| stock_movements | id, stock_location_id, inventory_item_id, quantity, movement_type |
| stock_counts | id, stock_location_id, status |
| stock_count_lines | id, stock_count_id, inventory_item_id, counted_quantity |
| recipes | id, outlet_id, menu_item_id |
| recipe_items | id, recipe_id, inventory_item_id, quantity |
| wastage_records | id, stock_location_id, inventory_item_id, quantity, reason |

**Important:** `stock_movements` should be the source of truth for inventory history. `stock_balances` is a calculated or maintained projection for fast queries.

Never silently overwrite inventory history.

### 5.6 Procurement and optional warehouse tables

| Table | Important columns |
|---|---|
| vendors | id, business_id, name, gstin, contact |
| vendor_items | id, vendor_id, inventory_item_id, purchase_price |
| purchase_requests | id, business_id, outlet_id, status |
| purchase_orders | id, business_id, vendor_id, status |
| purchase_order_lines | id, purchase_order_id, inventory_item_id, quantity, price |
| goods_receipts | id, purchase_order_id, received_at, status |
| goods_receipt_lines | id, goods_receipt_id, inventory_item_id, quantity |
| warehouses | id, business_id, name, status |
| stock_transfers | id, business_id, source_location_id, destination_location_id, status |
| stock_transfer_lines | id, stock_transfer_id, inventory_item_id, quantity |

Warehouse functionality should be feature-gated. A single restaurant should be able to operate with only its own outlet stock locations.

A central warehouse should be represented as a stock location belonging to a warehouse, not as an outlet.

### 5.7 Common database conventions

Use:

- UUID primary keys.
- `business_id` on business-owned records.
- `outlet_id` on outlet-specific records.
- `accounting_book_id` on accounting records.
- `warehouse_id` or `stock_location_id` on warehouse/inventory records.
- `created_at`, `updated_at` and, where useful, `created_by`.
- Explicit status fields.
- Foreign keys and database constraints.
- Unique indexes scoped to the relevant business or outlet.

Example:

```sql
CREATE TABLE outlets (
    id UUID PRIMARY KEY,
    business_id UUID NOT NULL REFERENCES businesses(id),
    name VARCHAR(150) NOT NULL,
    code VARCHAR(50) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (business_id, code),
    UNIQUE (business_id, id)
);
```

For tenant-owned records, consider composite foreign keys that include `business_id` to prevent accidentally associating records from different businesses.

Use migrations from the beginning. Avoid modifying production schemas manually.

---

## 6. Tenant isolation and security

Tenant isolation is one of the most important parts of this SaaS.

### Recommended model: shared database, shared schema

Each business shares the same PostgreSQL database, but all business-owned records carry a `business_id`.

Example:

```text
Business A
  ├── Outlet A1
  ├── Outlet A2
  └── Outlet A3

Business B
  ├── Outlet B1
  └── Outlet B2
```

A user from Business A must never be able to access Business B data simply by changing a URL, request body or UUID.

### Request authorization flow

```text
User logs in
     ↓
Backend validates session/token
     ↓
Load business membership
     ↓
Validate business access
     ↓
Validate outlet / warehouse access
     ↓
Validate module permission
     ↓
Execute authorized operation
```

Never trust a `business_id` or `outlet_id` supplied by the client without validating membership and access.

### PostgreSQL Row-Level Security

Use PostgreSQL RLS as an additional defense-in-depth mechanism.

For example:

```sql
ALTER TABLE outlets ENABLE ROW LEVEL SECURITY;

CREATE POLICY outlet_business_isolation
ON outlets
USING (
    business_id =
    current_setting('app.business_id', true)::uuid
);
```

Set the tenant context using transaction-local database settings after authorization. Use `SET LOCAL` or `set_config(..., true)` inside the same transaction.

Important precautions:

- The application database role must not bypass RLS.
- Do not use a superuser or `BYPASSRLS` role for normal application queries.
- Use `FORCE ROW LEVEL SECURITY` where appropriate.
- Set and clear tenant context safely for every transaction.
- Test connection-pool reuse and missing tenant context.
- Apply RLS policies consistently to all tenant-owned tables.

RLS does not replace application-level authorization. Both layers are needed.

### SaaS Super Admin

Keep platform administration separate from customer business membership.

Super Admin can manage:

- Businesses and subscriptions
- Platform-level metrics
- Feature flags
- System configuration
- Support requests
- Platform audit records

Access to actual customer data should require a controlled support-access workflow, with:

- Explicit authorization
- A recorded reason
- Time-limited access
- Audit logging
- Appropriate customer consent or contractual authorization

Do not give every Super Admin session unrestricted access to all customer financial and employee records.

---

## 7. Accounting architecture for India

Accounting should be flexible enough to support different legal entities and GST registrations.

### Legal entity and outlet relationship

```text
Business
   │
   ├── Legal Entity A
   │      ├── GST Registration A
   │      ├── Accounting Book A
   │      ├── Outlet 1
   │      └── Outlet 2
   │
   └── Legal Entity B
          ├── GST Registration B
          ├── Accounting Book B
          └── Outlet 3
```

Do not assume one business always equals one GST registration or one accounting book.

### India-specific data considerations

Plan for:

- GSTIN and registration details
- Place of supply
- CGST, SGST and IGST components
- Applicable cess where relevant
- HSN/SAC classification
- Tax-inclusive and tax-exclusive pricing
- Credit notes and debit notes
- Invoice numbering rules
- Tax-period reporting
- E-invoicing applicability and integration
- E-way bill integration where applicable
- Input tax credit tracking
- TDS/TCS where applicable to the relevant workflows
- Financial year and accounting period management

Keep tax rules configurable and effective-dated. Tax treatment should depend on the actual transaction and applicable regulations, not just a hardcoded percentage on a menu item.

Use expert review of GST calculations, invoice formats and statutory reporting before production deployment.

### Accounting posting example

For a completed sale, the accounting module might create:

```text
Debit: Cash / Bank / Payment Clearing
Credit: Sales Revenue
Credit: Output GST Payable
```

For inventory consumption:

```text
Debit: Cost of Goods Sold
Credit: Inventory
```

The exact accounts and tax treatment must depend on the transaction.

Purchasing stock should not automatically mean the entire amount is food cost consumed. Inventory consumption and stock purchases are different events.

---

## 8. API design

Use REST APIs with versioning:

```text
/api/v1/
```

Use resource-based endpoints, consistent status codes, pagination, validation and structured error responses.

### Authentication

```http
POST /api/v1/auth/login
POST /api/v1/auth/refresh
POST /api/v1/auth/logout
POST /api/v1/auth/forgot-password
```

### Business and outlets

```http
GET    /api/v1/businesses
POST   /api/v1/businesses
GET    /api/v1/businesses/{businessId}

GET    /api/v1/businesses/{businessId}/outlets
POST   /api/v1/businesses/{businessId}/outlets
GET    /api/v1/outlets/{outletId}
PATCH  /api/v1/outlets/{outletId}
```

### Users and permissions

```http
GET    /api/v1/businesses/{businessId}/members
POST   /api/v1/businesses/{businessId}/members/invite

GET    /api/v1/roles
POST   /api/v1/roles
PUT    /api/v1/roles/{roleId}/permissions

PUT    /api/v1/members/{membershipId}/outlet-access
```

### POS and orders

```http
POST   /api/v1/outlets/{outletId}/orders
GET    /api/v1/outlets/{outletId}/orders
GET    /api/v1/orders/{orderId}
PATCH  /api/v1/orders/{orderId}/status

POST   /api/v1/orders/{orderId}/payments
POST   /api/v1/orders/{orderId}/refunds
POST   /api/v1/pos/sessions/open
POST   /api/v1/pos/sessions/{sessionId}/close
```

### Inventory

```http
GET    /api/v1/outlets/{outletId}/inventory
POST   /api/v1/outlets/{outletId}/stock-adjustments
GET    /api/v1/inventory/{itemId}/movements
POST   /api/v1/inventory/stock-counts
```

### Procurement

```http
POST   /api/v1/purchase-requests
POST   /api/v1/purchase-orders
GET    /api/v1/purchase-orders
POST   /api/v1/goods-receipts
```

### Warehouse

```http
GET    /api/v1/warehouses
POST   /api/v1/warehouses

POST   /api/v1/stock-transfers
POST   /api/v1/stock-transfers/{transferId}/dispatch
POST   /api/v1/stock-transfers/{transferId}/receive
```

### Accounts

```http
GET    /api/v1/accounting-books
POST   /api/v1/accounting-books

GET    /api/v1/accounts
POST   /api/v1/journal-entries
GET    /api/v1/financial-reports/profit-loss
GET    /api/v1/financial-reports/balance-sheet

GET    /api/v1/sales-invoices
GET    /api/v1/purchase-invoices
GET    /api/v1/payments
GET    /api/v1/expenses
```

### API conventions

**Tenant context:** Derive business access from the authenticated user's membership and validated request scope. Do not treat client-supplied IDs as proof of authorization.

**Pagination:**

```http
GET /api/v1/orders?limit=50&cursor=...
```

**Filtering:**

```http
GET /api/v1/orders?outlet_id=...&status=completed
```

**Idempotency:** Require idempotency keys for operations that can create financial or operational duplicates, especially:

- Order creation from offline POS
- Payment requests
- Refunds
- Invoice posting
- Stock transfer dispatch and receipt

**Error format:**

```json
{
  "error": {
    "code": "INSUFFICIENT_STOCK",
    "message": "Not enough stock available.",
    "details": {}
  }
}
```

Document all endpoints using OpenAPI. Generate or validate frontend API clients from the specification.

---

## 9. Native POS architecture

The native POS deserves special attention because it must work during internet interruptions.

### Recommended stack

- React Native
- Expo
- TypeScript
- SQLite for local POS data
- Secure local credential storage
- REST API for synchronization
- WebSockets when connected

### Offline-first architecture

```text
             Native POS
                 │
          Local SQLite DB
                 │
          Local Operation Queue
                 │
          Sync Manager
                 │
           Internet Available?
             /       \
           No         Yes
           │           │
       Continue     Send queued
       offline      operations
                       │
                 Go Backend
                       │
                  PostgreSQL
```

### Local data

Cache only what is needed for outlet operations:

- Menu and modifiers
- Table information
- Tax and price configuration
- Active register/session information
- Orders created locally
- Payment status where appropriate
- Pending synchronization records

### Synchronization rules

Each offline operation should have:

- A globally unique operation ID
- A device ID
- An outlet ID
- A local creation timestamp
- A server synchronization status
- A retry count

The backend should maintain idempotency records so that retrying an operation cannot create a second order, payment or refund.

Do not use the device clock as the final authority for financial ordering. The server should record its own receipt and processing timestamps.

### Conflict handling

Different data requires different conflict rules:

| Data | Recommended handling |
|---|---|
| New orders | Accept once using idempotency |
| Payments | Verify and reconcile; never assume success offline |
| Menu changes | Server configuration wins after synchronization |
| Stock quantities | Reconcile through stock movements |
| Refunds | Require online authorization |
| Register closing | Reconcile local and server totals |

A POS can record a cash payment while offline if the business permits it, but online payment gateway success must not be fabricated when the gateway cannot be reached.

---

## 10. Important business workflows

### A. POS sale to accounting

```text
Order Created
     ↓
Items Added
     ↓
Order Confirmed
     ↓
Kitchen Ticket Created
     ↓
Payment Collected
     ↓
Invoice Finalized
     ↓
Sales Event Published
     ↓
Accounting Journal Posted
     ↓
Reports Updated
```

### B. Central procurement

```text
Outlet Stock Demand
       ↓
Purchase Request
       ↓
Central Approval
       ↓
Purchase Order
       ↓
Vendor Delivery
       ↓
Goods Receiving
       ↓
Global Warehouse Stock
       ↓
Transfer Request
       ↓
Warehouse Dispatch
       ↓
Outlet Receipt
       ↓
Outlet Inventory Updated
```

### C. Recipe consumption

```text
Completed Sale
      ↓
Recipe Quantity Calculation
      ↓
Ingredient Consumption
      ↓
Stock Movement
      ↓
Inventory Balance Updated
      ↓
Food Cost Calculation
```

For reliability, use a transactional outbox pattern when publishing important events. Save the business transaction and its event record in the same database transaction. A background worker publishes pending events and retries safely.

---

## 11. Frontend architecture

### React web application

Recommended stack:

| Technology | Purpose |
|---|---|
| React + TypeScript | UI |
| Vite | Development/build tooling |
| React Router | Routing |
| Tailwind CSS | Styling |
| shadcn/ui | UI components |
| TanStack Query | Server state |
| TanStack Table | Data tables |
| Zustand | Client state |
| React Hook Form | Forms |
| Zod | Validation |

Suggested structure:

```text
web/
├── src/
│   ├── app/
│   │   ├── router/
│   │   ├── providers/
│   │   └── layouts/
│   │
│   ├── modules/
│   │   ├── auth/
│   │   ├── dashboard/
│   │   ├── restaurants/
│   │   ├── accounts/
│   │   ├── users/
│   │   ├── warehouse/
│   │   ├── procurement/
│   │   ├── inventory/
│   │   └── reports/
│   │
│   ├── components/
│   ├── hooks/
│   ├── services/
│   ├── lib/
│   └── types/
│
└── package.json
```

Use feature-based frontend organization rather than placing every screen in one large shared folder.

### Native POS project

```text
pos-app/
├── src/
│   ├── app/
│   ├── modules/
│   │   ├── orders/
│   │   ├── billing/
│   │   ├── tables/
│   │   ├── payments/
│   │   ├── kitchen/
│   │   └── sync/
│   ├── database/
│   ├── api/
│   ├── devices/
│   ├── storage/
│   └── components/
└── package.json
```

Build POS for touch-first usage, common restaurant tablet sizes and supported receipt printers. Test the exact hardware and printer integrations you intend to support.

---

## 12. Development sequence

Build the platform in stages. Avoid building all modules at once.

### Phase 1 — SaaS foundation

- Go project setup
- PostgreSQL setup and migrations
- Authentication
- Business creation
- Membership management
- Outlet creation
- Basic RBAC
- Tenant isolation
- Audit logs
- React application shell

**Deliverable:** A business can register, create outlets and invite users with scoped access.

### Phase 2 — Restaurant operations foundation

- Menu management
- Categories and modifiers
- Tables and sections
- POS registers and sessions
- Orders
- Basic payments
- Kitchen order workflow
- Receipt generation

**Deliverable:** One restaurant can manage orders and sales.

### Phase 3 — Native offline POS

- React Native application
- Local SQLite database
- Offline order creation
- Sync queue
- Idempotency
- Retry and conflict handling
- Printer integration
- Device management

**Deliverable:** Restaurant POS works during network interruptions and synchronizes safely.

### Phase 4 — Inventory

- Inventory items and units
- Stock locations
- Stock receiving
- Stock adjustments
- Stock counts
- Recipes and ingredients
- Stock movements
- Theoretical consumption
- Wastage tracking

**Deliverable:** A restaurant can understand what it purchased, received, consumed and wasted.

### Phase 5 — Accounts and India tax foundation

- Accounting books
- Chart of accounts
- Journal entries
- Sales invoices
- Purchase invoices
- Payments
- Expenses
- GST configuration
- P&L and balance sheet
- Financial period closing

**Deliverable:** Financial records are traceable from restaurant transactions to accounting reports.

### Phase 6 — Vendors and procurement

- Vendor management
- Vendor price lists
- Purchase requests
- Purchase orders
- Approval workflows
- Goods receiving
- Purchase invoice integration

**Deliverable:** Restaurants can manage their purchasing workflow.

### Phase 7 — Multi-outlet business workspace

- Consolidated dashboard
- Outlet comparison
- Business-wide accounts
- Outlet-level accounting dimensions
- User management across outlets
- Cross-outlet reporting
- Business-wide vendor management

**Deliverable:** Owners can manage several outlets from one workspace.

### Phase 8 — Optional global warehouse

- Warehouse configuration
- Multiple warehouses
- Central receiving
- Stock transfers
- Dispatch and receipt confirmation
- Transfer tracking
- Warehouse reports
- Central purchasing integration

**Deliverable:** Larger restaurant groups can operate central warehouse workflows.

### Phase 9 — Advanced features

- Asset management
- Customer CRM and loyalty
- Reservations
- Advanced reporting
- Automated replenishment
- Procurement intelligence
- Operational alerts
- AI-assisted business insights

**Deliverable:** A more advanced restaurant operations platform.

---

## 13. Infrastructure and deployment

Start with a simple deployment architecture:

```text
                Internet
                   │
             Reverse Proxy
                   │
              Go API App
                   │
         ┌─────────┼──────────┐
         │         │          │
     PostgreSQL  Redis    Object Storage
         │
      Backups

        Go Background Worker
                 │
       Email / SMS / Reports /
       Notifications / Event Jobs
```

Recommended operational practices:

- Dockerize the API and workers.
- Use managed PostgreSQL where practical.
- Enable automated backups and test restoration.
- Use database migrations in deployment pipelines.
- Add structured logs and request IDs.
- Monitor API latency, errors and database performance.
- Use OpenTelemetry-compatible tracing.
- Add health and readiness endpoints.
- Keep secrets out of source control.
- Use separate development, staging and production environments.
- Encrypt sensitive data in transit and at rest.
- Establish retention and disaster-recovery policies.

---

## 14. Critical engineering rules

These rules should be treated as architecture requirements, not optional improvements.

1. Every tenant-owned database record must have a defined ownership scope.
2. All authorization must be enforced on the backend.
3. Financial transactions must use decimal-safe calculations.
4. Posted accounting entries must not be silently edited or deleted.
5. Refunds and cancellations must create traceable reversal records.
6. Inventory changes must produce stock movements.
7. Stock transfers must distinguish dispatch from receipt.
8. Payment and order APIs must support idempotency.
9. Offline synchronization must be safe to retry.
10. Important events should use transactional outbox processing.
11. Audit important changes, approvals and sensitive access.
12. Use UTC timestamps in storage and handle local display time appropriately.
13. GST and tax rules must be configurable and reviewed for Indian compliance.
14. Optional features must be controlled through business entitlements and backend authorization.
15. Never let reporting operations mutate accounting or inventory records.

---

## 15. Initial MVP scope

Do not attempt to launch every feature in the first release.

The first usable commercial release should focus on:

**Business foundation**
- Business registration
- Outlet management
- User invitations
- Roles and permissions

**Restaurant operations**
- Menu
- Tables
- Native POS
- Orders
- Payments
- Kitchen workflow

**Essential financial and stock features**
- Basic inventory
- Vendors
- Purchase recording
- Expenses
- Basic accounting
- Essential tax configuration
- Sales and profit reports

**SaaS foundation**
- Subscription plans
- Feature entitlements
- Audit history
- Tenant isolation

Build central warehouse, advanced procurement, AI insights and complex consolidation after the core restaurant workflows are reliable.

---

## 16. Final architecture recommendation

The recommended initial architecture is:

| Layer | Technology |
|---|---|
| Backend | Go modular monolith |
| Web | React + TypeScript + Vite |
| Native POS | React Native + Expo |
| Database | PostgreSQL |
| Tenant isolation | Business-scoped data + RLS |
| Cache | Redis |
| Local POS storage | SQLite |
| API | REST + OpenAPI |
| Real-time | WebSockets |
| Background tasks | Go workers |
| Event reliability | Transactional outbox |
| File storage | S3-compatible |
| Deployment | Docker |

**The most important design decision:** build the core around Business, Legal Entity, Outlet, Membership, Accounting Book and Stock Location. These relationships will determine whether your product can support both a single restaurant and a large multi-outlet restaurant group without requiring a major database redesign later.
