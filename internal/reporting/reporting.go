package reporting

import (
	"invoice-manager/internal/invoice"
	"time"
)

type Report struct {
	GeneratedAt  time.Time `json:"generated_at"`
	TotalBilled  int64     `json:"total_billed"`
	TotalPaid    int64     `json:"total_paid"`
	TotalOverdue int64     `json:"total_overdue"`
	InvoiceCount int       `json:"invoice_count"`
}

type Repository interface {
	ListAll() ([]*invoice.Invoice, error)
}

type PaymentProvider interface {
	GetTotalPaidAll() (int64, error)
}

type Service struct {
	repo      Repository
	paymentSvc PaymentProvider
}

func NewService(repo Repository, paySvc PaymentProvider) *Service {
	return &Service{repo: repo, paymentSvc: paySvc}
}

func (s *Service) GenerateFinancialSummary() (*Report, error) {
	invs, err := s.repo.ListAll()
	if err != nil {
		return nil, err
	}

	var billed, overdue int64
	var count int
	now := time.Now()

	for _, inv := range invs {
		// Policy: Only ISSUED and PAID invoices count toward totals
		if inv.Status == invoice.StatusIssued || inv.Status == invoice.StatusPaid {
			billed += int64(inv.TotalAmount)
			count++
			if inv.Status != invoice.StatusPaid && inv.DueDate.Before(now) {
				overdue += int64(inv.TotalAmount)
			}
		}
	}

	totalPaid, err := s.paymentSvc.GetTotalPaidAll()
	if err != nil {
		return nil, err
	}

	return &Report{
		GeneratedAt:  now,
		TotalBilled:  billed,
		TotalPaid:    totalPaid,
		TotalOverdue: overdue,
		InvoiceCount: count,
	}, nil
}
