# DineWel restaurant SaaS — Web frontend Architecture Blueprint


## Tech stack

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

## Suggested structure:

```text
dinewel
├── ...
└── web/
    ├── src/
    │   ├── app/
    │   │   ├── router/ # Route definition for each module
    │   │   ├── providers/ # Context and respected providers
    │   │   └── layouts/ 
    │   │
    │   ├── modules/ # Under each dirs contain all the small ui components and its functionality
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
    │   ├── components/ # Global components like input and button etc
    │   ├── hooks/
    │   ├── services/ # Contain functions which call API or respective business logic
    │   ├── lib/
    │   └── types/
    │
    └── package.json
```
