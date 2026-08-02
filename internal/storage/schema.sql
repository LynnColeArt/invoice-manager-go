CREATE TABLE IF NOT EXISTS sequences (
    name TEXT PRIMARY KEY,
    value INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS clients (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT NOT NULL,
    address TEXT,
    tax_id TEXT,
    created_at INTEGER
);

CREATE TABLE IF NOT EXISTS projects (
    id TEXT PRIMARY KEY,
    client_id TEXT NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    created_at INTEGER,
    FOREIGN KEY (client_id) REFERENCES clients(id)
);

CREATE TABLE IF NOT EXISTS invoices (
    id TEXT PRIMARY KEY,
    number TEXT NOT NULL UNIQUE,
    client_id TEXT NOT NULL,
    project_id TEXT,
    status TEXT NOT NULL CHECK (status IN ('DRAFT', 'ISSUED', 'PAID', 'VOIDED')),
    subtotal INTEGER,
    tax_rate REAL,
    tax_amount INTEGER,
    total_amount INTEGER CHECK (total_amount >= 0),
    issue_date DATETIME,
    due_date DATETIME,
    created_at INTEGER,
    updated_at INTEGER,
    FOREIGN KEY (client_id) REFERENCES clients(id),
    FOREIGN KEY (project_id) REFERENCES projects(id)
);

CREATE TABLE IF NOT EXISTS invoice_items (
    id TEXT PRIMARY KEY,
    invoice_id TEXT NOT NULL,
    description TEXT,
    quantity REAL,
    rate INTEGER,
    total INTEGER CHECK (total >= 0),
    FOREIGN KEY (invoice_id) REFERENCES invoices(id)
);

CREATE TABLE IF NOT EXISTS payments (
    id TEXT PRIMARY KEY,
    invoice_id TEXT NOT NULL,
    amount INTEGER CHECK (amount > 0),
    date DATETIME,
    method TEXT,
    created_at INTEGER,
    FOREIGN KEY (invoice_id) REFERENCES invoices(id)
);

CREATE TABLE IF NOT EXISTS schedules (
    id TEXT PRIMARY KEY,
    client_id TEXT NOT NULL,
    project_id TEXT,
    recurrence TEXT CHECK (recurrence IN ('DAILY', 'WEEKLY', 'MONTHLY')),
    tax_rate REAL,
    next_run_date DATETIME,
    created_at INTEGER,
    FOREIGN KEY (client_id) REFERENCES clients(id),
    FOREIGN KEY (project_id) REFERENCES projects(id)
);

CREATE TABLE IF NOT EXISTS schedule_items (
    schedule_id TEXT NOT NULL,
    description TEXT,
    quantity REAL,
    rate INTEGER,
    FOREIGN KEY (schedule_id) REFERENCES schedules(id)
);

CREATE TABLE IF NOT EXISTS audit_events (
    id TEXT PRIMARY KEY,
    domain TEXT,
    entity_id TEXT,
    action TEXT,
    old_value TEXT,
    new_value TEXT,
    timestamp DATETIME,
    user_id TEXT
);
