package memstore

import (
	"invoice-manager/internal/schedule"
	"sync"
	"time"
)

type ScheduleRepo struct {
	mu   sync.RWMutex
	data map[string]*schedule.Schedule
}

func NewScheduleRepo() *ScheduleRepo {
	return &ScheduleRepo{
		data: make(map[string]*schedule.Schedule),
	}
}

func (r *ScheduleRepo) Create(s *schedule.Schedule) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[s.ID] = s
	return nil
}

func (r *ScheduleRepo) ListDue() ([]*schedule.Schedule, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var due []*schedule.Schedule
	now := time.Now()
	for _, s := range r.data {
		if s.NextRunDate.Before(now) || s.NextRunDate.Equal(now) {
			due = append(due, s)
		}
	}
	return due, nil
}

func (r *ScheduleRepo) Update(s *schedule.Schedule) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[s.ID]; !ok {
		return nil // Or return error
	}
	r.data[s.ID] = s
	return nil
}

func (r *ScheduleRepo) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.data, id)
	return nil
}
