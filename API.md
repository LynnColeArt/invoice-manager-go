# Invoice Manager API Specification v1

## Authentication
All requests except `/health` require an API key in the header:
`X-API-Key: <your-api-key>`

---

## Endpoints

### Health
`GET /health`
- **Response**: `200 OK` -> `"OK"`

### Clients
`GET /clients`
- **Response**: `200 OK` -> `Client[]`

`POST /clients`
- **Request**: `{ "name": string, "email": string, "address": string, "tax_id": string }`
- **Response**: `201 Created` -> `Client`

### Projects
`GET /projects?client_id=<id>`
- **Response**: `200 OK` -> `Project[]`

`POST /projects`
- **Request**: `{ "client_id": string, "name": string, "description": string }`
- **Response**: `201 Created` -> `Project`

### Invoices
`GET /invoices?client_id=<id>`
- **Response**: `200 OK` -> `Invoice[]`

`POST /invoices`
- **Request**: `{ "client_id": string, "project_id": string, "tax_rate": float, "items": InvoiceItem[] }`
- **Response**: `201 Created` -> `Invoice`

`POST /invoices/transition`
- **Request**: `{ "id": string, "status": "DRAFT"|"ISSUED"|"PAID"|"VOIDED" }`
- **Response**: `200 OK` -> `Invoice`

`GET /invoices/pdf?id=<id>`
- **Response**: `application/pdf` file

### Payments
`GET /payments?invoice_id=<id>`
- **Response**: `200 OK` -> `Payment[]`

`POST /payments`
- **Request**: `{ "invoice_id": string, "amount": int64, "method": string }`
- **Response**: `201 Created` -> `Payment`

### Reporting
`GET /reports/summary`
- **Response**: `200 OK` -> `Report`
