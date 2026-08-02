package schedule

import (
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
	ProcessSchedule(sch *Schedule) error
}

type Service struct {
	repo Repository
}

func NewService(repo Repository, invSvc InvoiceCreator) *Service {
	return &Service{repo: repo}
}

type InvoiceCreator interface {
	CreateInvoice(clientID, projectID string, items []*invoice.InvoiceItem, taxRate float64) (*invoice.Invoice, error)
}

func (s *Service) ProcessSchedules() error {
	due, err := s.repo.ListDue()
	if err != nil {
		return err
	}

	for _, sch := range due {
		if err := s.repo.ProcessSchedule(sch); err != nil {
			fmt.Printf("Failed to process schedule %s: %v\n", sch.ID, err)
			continue
		}
	}

	return nil
}

func generateID() string {
	return fmt.Sprintf("sch_%d", time.Now().UnixNano())
}
