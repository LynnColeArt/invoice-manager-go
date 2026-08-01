package memstore

import (
	"invoice-manager/internal/project"
	"sync"
)

type ProjectRepo struct {
	mu   sync.RWMutex
	data map[string]*project.Project
}

func NewProjectRepo() *ProjectRepo {
	return &ProjectRepo{
		data: make(map[string]*project.Project),
	}
}

func (r *ProjectRepo) Create(p *project.Project) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[p.ID] = p
	return nil
}

func (r *ProjectRepo) Get(id string) (*project.Project, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.data[id]
	if !ok {
		return nil, project.ErrProjectNotFound
	}
	return p, nil
}

func (r *ProjectRepo) ListByClient(clientID string) ([]*project.Project, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var list []*project.Project
	for _, p := range r.data {
		if p.ClientID == clientID {
			list = append(list, p)
		}
	}
	return list, nil
}

func (r *ProjectRepo) Update(p *project.Project) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[p.ID]; !ok {
		return project.ErrProjectNotFound
	}
	r.data[p.ID] = p
	return nil
}

func (r *ProjectRepo) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.data, id)
	return nil
}
