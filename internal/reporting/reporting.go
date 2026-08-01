package reporting

import (
	"fmt"
	"invoice-manager/internal/invoice"
	"time"
)

type Report struct {
	GeneratedAt time.Time `json:"generated_at"`
	TotalBilled int64     `json:"total_billed"`
	TotalPaid   int64     `json:"total_paid"`
	TotalOverdue int64    `json:"total_overdue"`
	InvoiceCount int       `json:"invoice_count"`
}

type Repository interface {
	GetInvoices() ([]*invoice.Invoice, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GenerateFinancialSummary() (*Report, error) {
	invs, err := s.repo.GetInvoices()
	if err != nil {
		return nil, err
	}

	var billed, overdue int64
	count := len(invs)
	now := time.Now()

	for _, inv := range invs {
		billed += int64(inv.TotalAmount)
		if inv.Status != invoice.StatusPaid && inv.DueDate.Before(now) {
			overdue += int64(inv.TotalAmount)
		}
	}

	return &Report{
		GeneratedAt:  now,
		TotalBilled:  billed,
		TotalOverdue: overdue,
		InvoiceCount: count,
	}, nil
}
