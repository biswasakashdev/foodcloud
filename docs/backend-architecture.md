#  DineWel restaurant SaaS — Backend Architecture Blueprint

## 1. Architecture decisions


## 1. Architecture decisions

| Area | Decision |
|---|---|
| Backend | Go |
| Database | PostgreSQL |
| Cache and temporary data | Redis |
| API | REST + OpenAPI |
| Real-time communication | WebSockets |
| Background processing (If needed) | Go workers |
| File storage | S3-compatible object storage |
| Deployment | Docker, initially a modular monolith |
| Market | India first |
| Accounting | Flexible accounting books based on legal entities |
| Global warehouse | Optional business-level feature |
| POS | Native application with offline-first functionality |


## 2. Go backend project structure

Use a feature-oriented structure. Each module owns its business logic, application services and database access. Some of the files may created but not all of them but the go code architecture must follow this convention.

Suggested structure:

```text
dinewel/
│
├── cmd/
│   ├── api/ # Main application
│   │   └── main.go
│   └── worker/ # Later if needed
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
│   │   ├── storage/
│   │
│   ├── auth/
│   │   ├── domain/
│   │   ├── service/
│   │   ├── repository/
│   │   └── handler/
│   │
│   ├── inventory/
│   ├── warehouse/
│   │
│   ├── accounting/
│   │
│   ├── notifications/
│   ├── audit/
│   └── support/
│
├── migrations/ # Used goose to manage migrations
│   ├── 000001_<what-changes-this-migration-does>.sql
│   └── ...
├── api/
│   ├── openapi.yaml
│   └── schemas/
├── pkg/
│   ├── money/
│   ├── pagination/
│   └── validation/
│
├── deployments/
│   ├── docker/
│   └── compose/
├── web/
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
│   ├── interfaces/
│   │   └── account.go # Repository interface of accounts and there can be multiple
│   ├── postgres/
│   │   └── account.go # Postgres implementation of account interface
│   └── models/
│       └── user.go # Database entities or models fetched from database
│
├── handler/
│   └── http/
│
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

Always use services to modify other services.

## Frontend architecture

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



