package memstore

import (
	"invoice-manager/internal/payment"
	"sync"
)

type PaymentRepo struct {
	mu   sync.RWMutex
	data map[string]*payment.Payment
}

func NewPaymentRepo() *PaymentRepo {
	return &PaymentRepo{
		data: make(map[string]*payment.Payment),
	}
}

func (r *PaymentRepo) Create(p *payment.Payment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[p.ID] = p
	return nil
}

func (r *PaymentRepo) Get(id string) (*payment.Payment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.data[id]
	if !ok {
		return nil, payment.ErrPaymentNotFound
	}
	return p, nil
}

func (r *PaymentRepo) ListByInvoice(invoiceID string) ([]*payment.Payment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var list []*payment.Payment
	for _, p := range r.data {
		if p.InvoiceID == invoiceID {
			list = append(list, p)
		}
	}
	return list, nil
}

func (r *PaymentRepo) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.data, id)
	return nil
}

func (r *PaymentRepo) TotalPaid(invoiceID string) (int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var total int64
	for _, p := range r.data {
		if p.InvoiceID == invoiceID {
			total += p.Amount
		}
	}
	return total, nil
}
