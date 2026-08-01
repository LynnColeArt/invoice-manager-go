package schedule

import (
	"errors"
	"fmt"
	"invoice-manager/internal/invoice"
	"time"
)

type Recurrence string

const (
	Monthly Recurrence = "MONTHLY"
	Weekly  Recurrence = "WEEKLY"
	Daily   Recurrence = "DAILY"
)

type Schedule struct {
	ID            string     `json:"id"`
	ClientID      string     `json:"client_id"`
	ProjectID     string     `json:"project_id"`
	Recurrence    Recurrence `json:"recurrence"`
	Items         []InvoiceItem `json:"items"`
	TaxRate       float64    `json:"tax_rate"`
	NextRunDate   time.Time  `json:"next_run_date"`
	CreatedAt     int64      `json:"created_at"`
}

type InvoiceItem struct {
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	Rate        int64   `json:"rate"`
}

type Repository interface {
	Create(s *Schedule) error
	ListDue() ([]*Schedule, error)
	Update(s *Schedule) error
	Delete(id string) error
}

type Service struct {
	repo Repository
	invoiceSvc InvoiceCreator
}

type InvoiceCreator interface {
	CreateInvoice(clientID, projectID string, items []*invoice.InvoiceItem, taxRate float64) (*invoice.Invoice, error)
}

func NewService(repo Repository, invSvc InvoiceCreator) *Service {
	return &Service{repo: repo, invoiceSvc: invSvc}
}

func (s *Service) ProcessSchedules() error {
	due, err := s.repo.ListDue()
	if err != nil {
		return err
	}

	for _, sch := range due {
		// Create the actual invoice
		var items []*invoice.InvoiceItem
		for _, itm := range sch.Items {
			items = append(items, &invoice.InvoiceItem{
				Description: itm.Description,
				Quantity:    itm.Quantity,
				Rate:        invoice.Money(itm.Rate),
			})
		}

		_, err := s.invoiceSvc.CreateInvoice(sch.ClientID, sch.ProjectID, items, sch.TaxRate)
		if err != nil {
			fmt.Printf("Failed to create scheduled invoice for %s: %v\n", sch.ID, err)
			continue
		}

		// Update next run date
		s.advanceSchedule(sch)
		s.repo.Update(sch)
	}

	return nil
}

func (s *Service) advanceSchedule(sch *Schedule) {
	now := time.Now()
	switch sch.Recurrence {
	case Daily:
		sch.NextRunDate = now.AddDate(0, 0, 1)
	case Weekly:
		sch.NextRunDate = now.AddDate(0, 0, 7)
	case Monthly:
		sch.NextRunDate = now.AddDate(0, 1, 0)
	}
}

func generateID() string {
	return fmt.Sprintf("sch_%d", time.Now().UnixNano())
}
