package sqlite

import (
	"database/sql"
	"fmt"
	"invoice-manager/internal/invoice"
)

type InvoiceRepo struct {
	db *sql.DB
}

func NewInvoiceRepo(db *sql.DB) *InvoiceRepo {
	return &InvoiceRepo{db: db}
}

func (r *InvoiceRepo) Create(i *invoice.Invoice) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		"INSERT INTO invoices (id, number, client_id, project_id, status, subtotal, tax_rate, tax_amount, total_amount, issue_date, due_date, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		i.ID, i.Number, i.ClientID, i.ProjectID, i.Status, i.Subtotal, i.TaxRate, i.TaxAmount, i.TotalAmount, i.IssueDate, i.DueDate, i.CreatedAt, i.UpdatedAt,
	)
	if err != nil {
		return err
	}

	for _, item := range i.Items {
		_, err = tx.Exec(
			"INSERT INTO invoice_items (id, invoice_id, description, quantity, rate, total) VALUES (?, ?, ?, ?, ?, ?)",
			item.ID, i.ID, item.Description, item.Quantity, item.Rate, item.Total,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *InvoiceRepo) Get(id string) (*invoice.Invoice, error) {
	var i invoice.Invoice
	err := r.db.QueryRow(
		"SELECT id, number, client_id, project_id, status, subtotal, tax_rate, tax_amount, total_amount, issue_date, due_date, created_at, updated_at FROM invoices WHERE id = ?",
		id,
	).Scan(&i.ID, &i.Number, &i.ClientID, &i.ProjectID, &i.Status, &i.Subtotal, &i.TaxRate, &i.TaxAmount, &i.TotalAmount, &i.IssueDate, &i.DueDate, &i.CreatedAt, &i.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, invoice.ErrInvoiceNotFound
	}
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query("SELECT id, description, quantity, rate, total FROM invoice_items WHERE invoice_id = ?", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item invoice.InvoiceItem
		if err := rows.Scan(&item.ID, &item.Description, &item.Quantity, &item.Rate, &item.Total); err != nil {
			return nil, err
		}
		i.Items = append(i.Items, &item)
	}

	return &i, nil
}

func (r *InvoiceRepo) ListByClient(clientID string) ([]*invoice.Invoice, error) {
	rows, err := r.db.Query("SELECT id, number, client_id, project_id, status, subtotal, tax_rate, tax_amount, total_amount, issue_date, due_date, created_at, updated_at FROM invoices WHERE client_id = ?", clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var invoices []*invoice.Invoice
	for rows.Next() {
		var i invoice.Invoice
		if err := rows.Scan(&i.ID, &i.Number, &i.ClientID, &i.ProjectID, &i.Status, &i.Subtotal, &i.TaxRate, &i.TaxAmount, &i.TotalAmount, &i.IssueDate, &i.DueDate, &i.CreatedAt, &i.UpdatedAt); err != nil {
			return nil, err
		}
		invoices = append(invoices, &i)
	}
	return invoices, nil
}

func (r *InvoiceRepo) ListAll() ([]*invoice.Invoice, error) {
	rows, err := r.db.Query("SELECT id, number, client_id, project_id, status, subtotal, tax_rate, tax_amount, total_amount, issue_date, due_date, created_at, updated_at FROM invoices")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var invoices []*invoice.Invoice
	for rows.Next() {
		var i invoice.Invoice
		if err := rows.Scan(&i.ID, &i.Number, &i.ClientID, &i.ProjectID, &i.Status, &i.Subtotal, &i.TaxRate, &i.TaxAmount, &i.TotalAmount, &i.IssueDate, &i.DueDate, &i.CreatedAt, &i.UpdatedAt); err != nil {
			return nil, err
		}
		invoices = append(invoices, &i)
	}
	return invoices, nil
}

func (r *InvoiceRepo) Update(i *invoice.Invoice) error {
	_, err := r.db.Exec(
		"UPDATE invoices SET status=?, updated_at=? WHERE id=?",
		i.Status, i.UpdatedAt, i.ID,
	)
	return err
}

func (r *InvoiceRepo) Delete(id string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM invoice_items WHERE invoice_id=?", id); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM invoices WHERE id=?", id); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *InvoiceRepo) GetNextNumber() (string, error) {
	var nextNo int
	err := r.db.QueryRow("SELECT COALESCE(MAX(CAST(SUBSTR(number, 5) AS INTEGER)), 1000) + 1 FROM invoices").Scan(&nextNo)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("INV-%d", nextNo), nil
}
