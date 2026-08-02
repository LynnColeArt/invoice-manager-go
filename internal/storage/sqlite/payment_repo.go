package sqlite

import (
	"database/sql"
	"fmt"
	"invoice-manager/internal/invoice"
	"invoice-manager/internal/payment"
	"invoice-manager/internal/storage"
	"time"
)

type PaymentRepo struct {
	db *sql.DB
}

func NewPaymentRepo(db *sql.DB) *PaymentRepo {
	return &PaymentRepo{db: db}
}

func (r *PaymentRepo) Create(p *payment.Payment) error {
	_, err := r.db.Exec(
		"INSERT INTO payments (id, invoice_id, amount, date, method, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		p.ID, p.InvoiceID, p.Amount, p.Date, p.Method, p.CreatedAt,
	)
	return err
}

func (r *PaymentRepo) Get(id string) (*payment.Payment, error) {
	var p payment.Payment
	err := r.db.QueryRow(
		"SELECT id, invoice_id, amount, date, method, created_at FROM payments WHERE id = ?",
		id,
	).Scan(&p.ID, &p.InvoiceID, &p.Amount, &p.Date, &p.Method, &p.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, payment.ErrPaymentNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PaymentRepo) ListByInvoice(invoiceID string) ([]*payment.Payment, error) {
	rows, err := r.db.Query("SELECT id, invoice_id, amount, date, method, created_at FROM payments WHERE invoice_id = ?", invoiceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []*payment.Payment
	for rows.Next() {
		var p payment.Payment
		if err := rows.Scan(&p.ID, &p.InvoiceID, &p.Amount, &p.Date, &p.Method, &p.CreatedAt); err != nil {
			return nil, err
		}
		payments = append(payments, &p)
	}
	return payments, nil
}

func (r *PaymentRepo) Delete(id string) error {
	_, err := r.db.Exec("DELETE FROM payments WHERE id=?", id)
	return err
}

func (r *PaymentRepo) GetTotalPaid(invoiceID string) (int64, error) {
	var total int64
	err := r.db.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM payments WHERE invoice_id = ?", invoiceID).Scan(&total)
	if err != nil {
		return 0, err
	}
	return total, nil
}

func (r *PaymentRepo) GetTotalPaidAll() (int64, error) {
	var total int64
	err := r.db.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM payments").Scan(&total)
	if err != nil {
		return 0, err
	}
	return total, nil
}

func (r *PaymentRepo) RecordPaymentAndReconcile(p *payment.Payment) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Verify invoice status is ISSUED
	var status string
	var totalAmount int64
	err = tx.QueryRow("SELECT status, total_amount FROM invoices WHERE id = ?", p.InvoiceID).Scan(&status, &totalAmount)
	if err != nil {
		return fmt.Errorf("failed to fetch invoice: %w", err)
	}

	if status != string(invoice.StatusIssued) {
		return fmt.Errorf("payments can only be recorded against ISSUED invoices (current status: %s)", status)
	}

	// 2. Insert payment
	_, err = tx.Exec(
		"INSERT INTO payments (id, invoice_id, amount, date, method, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		p.ID, p.InvoiceID, p.Amount, p.Date, p.Method, p.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert payment: %w", err)
	}

	// 3. Audit Log Payment
	_, err = tx.Exec(
		"INSERT INTO audit_events (id, domain, entity_id, action, old_value, new_value, timestamp, user_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		storage.GenerateID("aud"), "payment", p.ID, "create", "", fmt.Sprintf("amount: %d", p.Amount), time.Now(), "system",
	)
	if err != nil {
		return fmt.Errorf("failed to log payment audit: %w", err)
	}

	// 4. Reconcile total paid
	var totalPaid int64
	err = tx.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM payments WHERE invoice_id = ?", p.InvoiceID).Scan(&totalPaid)
	if err != nil {
		return fmt.Errorf("failed to calculate total paid: %w", err)
	}

	// 5. Transition to PAID if fully paid
	if totalPaid >= totalAmount {
		_, err = tx.Exec(
			"UPDATE invoices SET status=?, updated_at=? WHERE id=?",
			invoice.StatusPaid, time.Now().Unix(), p.InvoiceID,
		)
		if err != nil {
			return fmt.Errorf("failed to update invoice status to PAID: %w", err)
		}

		// Log status transition audit
		_, err = tx.Exec(
			"INSERT INTO audit_events (id, domain, entity_id, action, old_value, new_value, timestamp, user_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
			storage.GenerateID("aud"), "invoice", p.InvoiceID, "transition", status, string(invoice.StatusPaid), time.Now(), "system",
		)
		if err != nil {
			return fmt.Errorf("failed to log status transition audit: %w", err)
		}
	}

	return tx.Commit()
}
