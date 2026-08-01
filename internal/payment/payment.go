package payment

import (
	"errors"
	"fmt"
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
}

type InvoiceReconciler interface {
	ReconcileStatus(id string) (*invoice.Invoice, error)
	UpdateStatus(id string, status string) error
}

type AuditLogger interface {
	LogEvent(domain, entityID, action, oldVal, newVal, userID string) error
}

func NewService(repo Repository, invSvc InvoiceReconciler, auditSvc AuditLogger) *Service {
	return &Service{
		repo:       repo,
		invoiceSvc: invSvc,
		auditSvc:   auditSvc,
	}
}

func (s *Service) RecordPayment(invoiceID string, amount int64, method string) (*Payment, error) {
	if amount <= 0 {
		return nil, errors.New("payment amount must be positive")
	}

	p := &Payment{
		ID:        generateID(),
		InvoiceID: invoiceID,
		Amount:    amount,
		Date:      time.Now(),
		Method:    method,
		CreatedAt: time.Now().Unix(),
	}

	if err := s.repo.Create(p); err != nil {
		return nil, err
	}

	s.auditSvc.LogEvent("payment", p.ID, "create", "", fmt.Sprintf("amount: %d", amount), "system")

	// Reconcile invoice status
	_ = s.invoiceSvc.ReconcileStatus(invoiceID)

	return p, nil
}

func (s *Service) ListPayments(invoiceID string) ([]*Payment, error) {
	return s.repo.ListByInvoice(invoiceID)
}

func generateID() string {
	return fmt.Sprintf("pay_%d", time.Now().UnixNano())
}
