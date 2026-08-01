package sqlite

import (
	"database/sql"
	"invoice-manager/internal/payment"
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
