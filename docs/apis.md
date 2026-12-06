#  DineWel restaurant SaaS — API Designs


Use REST APIs with versioning:

```text
/api/v1/
```

Use resource-based endpoints, consistent status codes, pagination, validation and structured error responses.

## Authentication

```http
POST /api/v1/auth/login
POST /api/v1/auth/refresh
POST /api/v1/auth/logout
POST /api/v1/auth/forgot-password
```

## Business and outlets

```http
GET    /api/v1/businesses
POST   /api/v1/businesses
GET    /api/v1/businesses/{businessId}

GET    /api/v1/businesses/{businessId}/outlets
POST   /api/v1/businesses/{businessId}/outlets
GET    /api/v1/outlets/{outletId}
PATCH  /api/v1/outlets/{outletId}
```

## Users and permissions

```http
GET    /api/v1/businesses/{businessId}/members
POST   /api/v1/businesses/{businessId}/members/invite

GET    /api/v1/roles
POST   /api/v1/roles
PUT    /api/v1/roles/{roleId}/permissions

PUT    /api/v1/members/{membershipId}/outlet-access
```

## POS and orders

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

## Inventory

```http
GET    /api/v1/outlets/{outletId}/inventory
POST   /api/v1/outlets/{outletId}/stock-adjustments
GET    /api/v1/inventory/{itemId}/movements
POST   /api/v1/inventory/stock-counts
```

## Procurement

```http
POST   /api/v1/purchase-requests
POST   /api/v1/purchase-orders
GET    /api/v1/purchase-orders
POST   /api/v1/goods-receipts
```

## Warehouse

```http
GET    /api/v1/warehouses
POST   /api/v1/warehouses

POST   /api/v1/stock-transfers
POST   /api/v1/stock-transfers/{transferId}/dispatch
POST   /api/v1/stock-transfers/{transferId}/receive
```

## Accounts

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

## API conventions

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


