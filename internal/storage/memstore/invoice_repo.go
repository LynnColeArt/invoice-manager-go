package memstore

import (
	"fmt"
	"invoice-manager/internal/invoice"
	"sync"
)

type InvoiceRepo struct {
	mu     sync.RWMutex
	data   map[string]*invoice.Invoice
	nextNo int
}

func NewInvoiceRepo() *InvoiceRepo {
	return &InvoiceRepo{
		data:   make(map[string]*invoice.Invoice),
		nextNo: 1000, // Start numbering at 1000
	}
}

func (r *InvoiceRepo) Create(i *invoice.Invoice) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[i.ID] = i
	return nil
}

func (r *InvoiceRepo) Get(id string) (*invoice.Invoice, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	i, ok := r.data[id]
	if !ok {
		return nil, invoice.ErrInvoiceNotFound
	}
	return i, nil
}

func (r *InvoiceRepo) ListByClient(clientID string) ([]*invoice.Invoice, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var list []*invoice.Invoice
	for _, i := range r.data {
		if i.ClientID == clientID {
			list = append(list, i)
		}
	}
	return list, nil
}

func (r *InvoiceRepo) ListAll() ([]*invoice.Invoice, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]*invoice.Invoice, 0, len(r.data))
	for _, i := range r.data {
		list = append(list, i)
	}
	return list, nil
}

func (r *InvoiceRepo) Update(i *invoice.Invoice) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[i.ID]; !ok {
		return invoice.ErrInvoiceNotFound
	}
	r.data[i.ID] = i
	return nil
}

func (r *InvoiceRepo) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.data, id)
	return nil
}

func (r *InvoiceRepo) GetNextNumber() (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextNo++
	return fmt.Sprintf("INV-%d", r.nextNo), nil
}
