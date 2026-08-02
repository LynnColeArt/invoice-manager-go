package payment

import (
	"errors"
	"invoice-manager/internal/invoice"
	"invoice-manager/internal/storage"
	"time"
)

var ErrPaymentNotFound = errors.New("payment not found")

type Payment struct {
	ID        string    `json:"id"`
	InvoiceID string    `json:"invoice_id"`
	Amount    int64     `json:"amount"` // Cents
	Date      time.Time `json:"date"`
	Method    string    `json:"method"`
	CreatedAt int64     `json:"created_at"`
}

type Repository interface {
	Create(p *Payment) error
	Get(id string) (*Payment, error)
	ListByInvoice(invoiceID string) ([]*Payment, error)
	Delete(id string) error
	GetTotalPaid(invoiceID string) (int64, error)
	RecordPaymentAndReconcile(p *Payment) error
}

type Service struct {
	repo Repository
}

func NewService(repo Repository, invSvc InvoiceReconciler, auditSvc AuditLogger, db any) *Service {
	// Signature kept for compatibility with main.go, but logic is now in the repo.
	return &Service{
		repo: repo,
	}
}

type InvoiceReconciler interface {
	ReconcileStatus(id string) (*invoice.Invoice, error)
	UpdateStatus(id string, status string) error
}

type AuditLogger interface {
	LogEvent(domain, entityID, action, oldVal, newVal, userID string) error
}

func (s *Service) RecordPayment(invoiceID string, amount int64, method string) (*Payment, error) {
	if amount <= 0 {
		return nil, errors.New("payment amount must be positive")
	}
	if method == "" {
		return nil, errors.New("payment method is required")
	}

	p := &Payment{
		ID:        storage.GenerateID("pay"),
		InvoiceID: invoiceID,
		Amount:    amount,
		Date:      time.Now(),
		Method:    method,
		CreatedAt: time.Now().Unix(),
	}

	if err := s.repo.RecordPaymentAndReconcile(p); err != nil {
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
