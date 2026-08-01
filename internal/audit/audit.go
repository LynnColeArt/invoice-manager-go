package audit

import (
	"fmt"
	"time"
)

type Event struct {
	ID        string    `json:"id"`
	Domain    string    `json:"domain"` // e.g., "invoice", "payment"
	EntityID  string    `json:"entity_id"`
	Action    string    `json:"action"` // e.g., "create", "transition_status"
	OldValue  string    `json:"old_value"`
	NewValue  string    `json:"new_value"`
	Timestamp time.Time `json:"timestamp"`
	UserID    string    `json:"user_id"`
}

type Repository interface {
	Log(e *Event) error
	ListByEntity(domain, entityID string) ([]*Event, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) LogEvent(domain, entityID, action, oldVal, newVal, userID string) error {
	e := &Event{
		ID:        generateID(),
		Domain:    domain,
		EntityID:  entityID,
		Action:    action,
		OldValue:  oldVal,
		NewValue:  newVal,
		Timestamp: time.Now(),
		UserID:    userID,
	}
	return s.repo.Log(e)
}

func generateID() string {
	return fmt.Sprintf("aud_%d", time.Now().UnixNano())
}
