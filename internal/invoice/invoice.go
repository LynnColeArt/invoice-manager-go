package invoice

import (
	"errors"
	"fmt"
	"invoice-manager/internal/project"
	"invoice-manager/internal/storage"
	"math"
	"time"
)

var ErrInvoiceNotFound = errors.New("invoice not found")

// Money represents currency in the smallest unit (e.g., cents).
type Money int64

func (m Money) ToFloat() float64 {
	return float64(m) / 100.0
}

func FromFloat(f float64) Money {
	return Money(math.Round(f * 100))
}

func RoundHalfUp(f float64) Money {
	return Money(math.Round(f))
}

type InvoiceItem struct {
	ID          string  `json:"id"`
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	Rate        Money   `json:"rate"`
	Total       Money   `json:"total"`
}

type InvoiceStatus string

const (
	StatusDraft   InvoiceStatus = "DRAFT"
	StatusIssued  InvoiceStatus = "ISSUED"
	StatusPaid    InvoiceStatus = "PAID"
	StatusVoided  InvoiceStatus = "VOIDED"
)

type Invoice struct {
	ID            string        `json:"id"`
	Number        string        `json:"number"`
	ClientID      string        `json:"client_id"`
	ProjectID     string        `json:"project_id"`
	Status        InvoiceStatus `json:"status"`
	Items         []*InvoiceItem `json:"items"`
	Subtotal      Money         `json:"subtotal"`
	TaxRate       float64       `json:"tax_rate"`
	TaxAmount     Money         `json:"tax_amount"`
	TotalAmount   Money         `json:"total_amount"`
	IssueDate     time.Time      `json:"issue_date"`
	DueDate       time.Time      `json:"due_date"`
	CreatedAt     int64          `json:"created_at"`
	UpdatedAt     int64          `json:"updated_at"`
}

type Repository interface {
	CreateWithNextNumber(i *Invoice) (string, error)
	Get(id string) (*Invoice, error)
	ListByClient(clientID string) ([]*Invoice, error)
	Update(i *Invoice) error
	Delete(id string) error
}

type PaymentProvider interface {
	GetTotalPaid(invoiceID string) (int64, error)
}

type Service struct {
	repo       Repository
	projectSvc *project.Service
	auditSvc   AuditLogger
	paySvc     PaymentProvider
}

type AuditLogger interface {
	LogEvent(domain, entityID, action, oldVal, newVal, userID string) error
}

func NewService(repo Repository, projectSvc *project.Service, auditSvc AuditLogger, paySvc PaymentProvider) *Service {
	return &Service{repo: repo, projectSvc: projectSvc, auditSvc: auditSvc, paySvc: paySvc}
}

func (s *Service) CreateInvoice(clientID, projectID string, items []*InvoiceItem, taxRate float64) (*Invoice, error) {
	if clientID == "" {
		return nil, errors.New("client ID is required")
	}

	if len(items) == 0 {
		return nil, errors.New("at least one line item is required")
	}

	// Validation
	for _, item := range items {
		if item == nil {
			return nil, errors.New("line items cannot be nil")
		}
		if item.Description == "" {
			return nil, errors.New("line item description is required")
		}
		if math.IsInf(item.Quantity, 0) || math.IsNaN(item.Quantity) {
			return nil, errors.New("invalid quantity")
		}
		if math.IsInf(float64(item.Rate), 0) || math.IsNaN(float64(item.Rate)) {
			return nil, errors.New("invalid rate")
		}
	}

	if math.IsInf(taxRate, 0) || math.IsNaN(taxRate) {
		return nil, errors.New("invalid tax rate")
	}

	// Verify project belongs to client
	if projectID != "" {
		p, err := s.projectSvc.GetProject(projectID)
		if err != nil {
			return nil, fmt.Errorf("project not found: %w", err)
		}
		if p.ClientID != clientID {
			return nil, errors.New("project does not belong to the specified client")
		}
	}

	// Generate IDs for the invoice and all its items
	invID := storage.GenerateID("inv")
	var itemsWithIDs []*InvoiceItem
	for _, item := range items {
		item.ID = storage.GenerateID("itm")
		itemsWithIDs = append(itemsWithIDs, item)
	}

	inv := &Invoice{
		ID:        invID,
		ClientID:  clientID,
		ProjectID: projectID,
		Status:    StatusDraft,
		Items:     itemsWithIDs,
		TaxRate:   taxRate,
		IssueDate: time.Now(),
		DueDate:   time.Now().AddDate(0, 0, 30), // Default 30 days
		CreatedAt: time.Now().Unix(),
		UpdatedAt: time.Now().Unix(),
	}

	s.calculateTotals(inv)

	num, err := s.repo.CreateWithNextNumber(inv)
	if err != nil {
		return nil, fmt.Errorf("failed to create invoice with number: %w", err)
	}
	inv.Number = num

	return inv, nil
}

func (s *Service) calculateTotals(inv *Invoice) {
	var subtotal Money
	for _, item := range inv.Items {
		item.Total = RoundHalfUp(item.Quantity * float64(item.Rate))
		subtotal += item.Total
	}

	inv.Subtotal = subtotal
	inv.TaxAmount = RoundHalfUp(float64(subtotal) * inv.TaxRate)
	inv.TotalAmount = inv.Subtotal + inv.TaxAmount
}

func (s *Service) GetInvoice(id string) (*Invoice, error) {
	return s.repo.Get(id)
}

func (s *Service) UpdateStatus(id string, status string) error {
	inv, err := s.repo.Get(id)
	if err != nil {
		return err
	}
	inv.Status = InvoiceStatus(status)
	inv.UpdatedAt = time.Now().Unix()
	return s.repo.Update(inv)
}

func (s *Service) ReconcileStatus(id string) (*Invoice, error) {
	inv, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}

	totalPaid, err := s.paySvc.GetTotalPaid(id)
	if err != nil {
		return nil, err
	}

	if inv.Status != StatusPaid && totalPaid >= int64(inv.TotalAmount) {
		return s.TransitionStatus(id, StatusPaid)
	}

	return inv, nil
}

func (s *Service) TransitionStatus(id string, to InvoiceStatus) (*Invoice, error) {
	inv, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}

	oldStatus := string(inv.Status)
	valid := false
	switch inv.Status {
	case StatusDraft:
		if to == StatusIssued || to == StatusVoided {
			valid = true
		}
	case StatusIssued:
		if to == StatusPaid || to == StatusVoided {
			valid = true
		}
	case StatusPaid:
		if to == StatusVoided {
			valid = true
		}
	case StatusVoided:
	}

	if !valid {
		return nil, fmt.Errorf("invalid transition from %s to %s", inv.Status, to)
	}

	inv.Status = to
	inv.UpdatedAt = time.Now().Unix()

	if err := s.repo.Update(inv); err != nil {
		return nil, err
	}

	s.auditSvc.LogEvent("invoice", id, "transition", oldStatus, string(to), "system")
	return inv, nil
}

func (s *Service) ListInvoices(clientID string) ([]*Invoice, error) {
	return s.repo.ListByClient(clientID)
}

func generateID() string {
	return storage.GenerateID("inv")
}
