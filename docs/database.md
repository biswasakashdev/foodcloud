#  DineWel restaurant SaaS — Backend Architecture Blueprint


Start with one PostgreSQL database and a shared schema for all customers.

Use explicit business and outlet ownership fields. Avoid creating a separate database for every restaurant at the beginning.

## 1 Platform and business tables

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

## 2 Roles and permissions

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

## 3 Accounting tables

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

## 4 POS and order tables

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

## Inventory tables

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

## 6 Procurement and optional warehouse tables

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

## 7 Common database conventions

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
    name VARCHAR(1) NOT NULL,
    code VARCHAR() NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (business_id, code),
    UNIQUE (business_id, id)
);
```

For tenant-owned records, consider composite foreign keys that include `business_id` to prevent accidentally associating records from different businesses.

Use migrations from the beginning. Avoid modifying production schemas manually.

