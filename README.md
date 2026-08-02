# Invoice Manager

A disciplined, authoritative invoice management system built with Go, React, and LuaLaTeX.

## 🏗️ Architecture

This project follows a strict separation of concerns to ensure financial integrity and predictability.

### Backend (Go)
- **Authoritative Domain**: All business rules, tax calculations, and state transitions are owned by the Go backend.
- **Domain-Driven Design**: Organized by business domains (`client`, `project`, `invoice`, `payment`, `schedule`, `reporting`, `rendering`, `audit`, `auth`).
- **Persistence**: SQLite database for durable, relational storage.
- **Rendering**: Generates structured JSON snapshots that are rendered into professional PDFs via LuaLaTeX.
- **Audit Trail**: All financial mutations and state transitions are captured in a durable audit log.
- **Scheduling**: Background workers handle recurring invoice generation.

### Frontend (Vite + React + TS)
- **Thin Presentation Layer**: The frontend is a purely visual representation of the backend state.
- **Zero Business Logic**: No tax or total calculations are performed in the browser; all values are server-authoritative.
- **Modern UI**: Styled with Tailwind CSS for a professional, clean user experience.

## 🚀 Quick Start

### Backend
```bash
# Optional: Set a custom API key
export API_KEY=your-secret-key

go run cmd/server/main.go
```
The server will start on `:8080`. Defaults to `test-api-key` if API_KEY is not set.

### Frontend
```bash
cd frontend
npm install
npm run dev
```

## 🛠️ API Summary
The API is versioned and requires an API key in the `X-API-Key` header.
- `GET /clients` - List all clients
- `POST /clients` - Create a new client
- `GET /projects` - List projects for a client
- `POST /invoices` - Generate a new invoice
- `POST /invoices/transition` - Transition invoice status (e.g., DRAFT $\rightarrow$ ISSUED)
- `GET /invoices/pdf` - Download the rendered PDF
- `POST /payments` - Record a payment against an invoice
- `GET /reports/summary` - Financial overview report

## ⚖️ Financial Rules
- **Precision**: All money is handled in the smallest currency unit (cents) using `int64`.
- **Adjustments**: Negative line items are supported for credits and deductions.
- **Reconciliation**: Invoice status automatically advances to `PAID` when total payments meet or exceed the invoice total.
