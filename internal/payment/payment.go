package payment

import (
	"database/sql"
	"errors"
	"fmt"
	"invoice-manager/internal/invoice"
	"invoice-manager/internal/storage"
	"time"
)

var ErrPaymentNotFound = errors.New("payment not found")

type Payment struct {
	ID        string  `json:"id"`
	InvoiceID string  `json:"invoice_id"`
	Amount    int64   `json:"amount"` // Cents
	Date      time.Time `json:"date"`
	Method    string  `json:"method"`
	CreatedAt int64   `json:"created_at"`
}

type Repository interface {
	Create(p *Payment) error
	Get(id string) (*Payment, error)
	ListByInvoice(invoiceID string) ([]*Payment, error)
	Delete(id string) error
}

type Service struct {
	repo       Repository
	invoiceSvc InvoiceReconciler
	auditSvc   AuditLogger
	db         *sql.DB // Added for transactions
}

type InvoiceReconciler interface {
	ReconcileStatus(id string) (*invoice.Invoice, error)
	UpdateStatus(id string, status string) error
}

type AuditLogger interface {
	LogEvent(domain, entityID, action, oldVal, newVal, userID string) error
}

func NewService(repo Repository, invSvc InvoiceReconciler, auditSvc AuditLogger, db *sql.DB) *Service {
	return &Service{
		repo:       repo,
		invoiceSvc: invSvc,
		auditSvc:   auditSvc,
		db:         db,
	}
}

func (s *Service) RecordPayment(invoiceID string, amount int64, method string) (*Payment, error) {
	if amount <= 0 {
		return nil, errors.New("payment amount must be positive")
	}

	p := &Payment{
		ID:        storage.GenerateID("pay"),
		InvoiceID: invoiceID,
		Amount:    amount,
		Date:      time.Now(),
		Method:    method,
		CreatedAt: time.Now().Unix(),
	}

	// Start transaction to ensure payment, audit, and reconciliation are atomic
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// 1. Create Payment
	_, err = tx.Exec(
		"INSERT INTO payments (id, invoice_id, amount, date, method, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		p.ID, p.InvoiceID, p.Amount, p.Date, p.Method, p.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	// 2. Audit Log
	_, err = tx.Exec(
		"INSERT INTO audit_events (id, domain, entity_id, action, old_value, new_value, timestamp, user_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		storage.GenerateID("aud"), "payment", p.ID, "create", "", fmt.Sprintf("amount: %d", amount), time.Now(), "system",
	)
	if err != nil {
		return nil, err
	}

	// 3. Reconcile Invoice Status
	var totalPaid int64
	err = tx.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM payments WHERE invoice_id = ?", invoiceID).Scan(&totalPaid)
	if err != nil {
		return nil, err
	}

	var totalAmount int64
	var status string
	err = tx.QueryRow("SELECT total_amount, status FROM invoices WHERE id = ?", invoiceID).Scan(&totalAmount, &status)
	if err != nil {
		return nil, err
	}

	if status != string(invoice.StatusPaid) && totalPaid >= totalAmount {
		_, err = tx.Exec(
			"UPDATE invoices SET status=?, updated_at=? WHERE id=?",
			invoice.StatusPaid, time.Now().Unix(), invoiceID,
		)
		if err != nil {
			return nil, err
		}
		// Log status transition audit
		_, err = tx.Exec(
			"INSERT INTO audit_events (id, domain, entity_id, action, old_value, new_value, timestamp, user_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
			storage.GenerateID("aud"), "invoice", invoiceID, "transition", status, string(invoice.StatusPaid), time.Now(), "system",
		)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return p, nil
}

func (s *Service) ListPayments(invoiceID string) ([]*Payment, error) {
	return s.repo.ListByInvoice(invoiceID)
}

func generateID() string {
	return storage.GenerateID("pay")
}
