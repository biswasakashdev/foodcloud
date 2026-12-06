
#  DineWel restaurant SaaS — Engineering rules


## Critical engineering rules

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

