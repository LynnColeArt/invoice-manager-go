package memstore

import (
	"invoice-manager/internal/audit"
	"sync"
)

type AuditRepo struct {
	mu   sync.RWMutex
	data []*audit.Event
}

func NewAuditRepo() *AuditRepo {
	return &AuditRepo{
		data: make([]*audit.Event, 0),
	}
}

func (r *AuditRepo) Log(e *audit.Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data = append(r.data, e)
	return nil
}

func (r *AuditRepo) ListByEntity(domain, entityID string) ([]*audit.Event, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var list []*audit.Event
	for _, e := range r.data {
		if e.Domain == domain && e.EntityID == entityID {
			list = append(list, e)
		}
	}
	return list, nil
}
