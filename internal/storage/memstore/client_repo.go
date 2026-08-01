package memstore

import (
	"invoice-manager/internal/client"
	"sync"
)

type ClientRepo struct {
	mu   sync.RWMutex
	data map[string]*client.Client
}

func NewClientRepo() *ClientRepo {
	return &ClientRepo{
		data: make(map[string]*client.Client),
	}
}

func (r *ClientRepo) Create(c *client.Client) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[c.ID] = c
	return nil
}

func (r *ClientRepo) Get(id string) (*client.Client, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.data[id]
	if !ok {
		return nil, client.ErrClientNotFound
	}
	return c, nil
}

func (r *ClientRepo) List() ([]*client.Client, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]*client.Client, 0, len(r.data))
	for _, c := range r.data {
		list = append(list, c)
	}
	return list, nil
}

func (r *ClientRepo) Update(c *client.Client) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[c.ID]; !ok {
		return client.ErrClientNotFound
	}
	r.data[c.ID] = c
	return nil
}

func (r *ClientRepo) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.data, id)
	return nil
}
