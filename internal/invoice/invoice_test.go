package invoice

import (
	"testing"
)

func TestCalculateTotals(t *testing.T) {
	tests := []struct {
		name      string
		items     []*InvoiceItem
		taxRate   float64
		wantSub   Money
		wantTax   Money
		wantTotal Money
	}{
		{
			name: "Simple single item",
			items: []*InvoiceItem{
				{Quantity: 1, Rate: 1000},
			},
			taxRate:   0.1,
			wantSub:   1000,
			wantTax:   100,
			wantTotal: 1100,
		},
		{
			name: "Multiple items with different rates",
			items: []*InvoiceItem{
				{Quantity: 2, Rate: 500},  // 1000
				{Quantity: 1, Rate: 2000}, // 2000
			},
			taxRate:   0.2,
			wantSub:   3000,
			wantTax:   600,
			wantTotal: 3600,
		},
		{
			name: "Zero tax",
			items: []*InvoiceItem{
				{Quantity: 1, Rate: 1000},
			},
			taxRate:   0.0,
			wantSub:   1000,
			wantTax:   0,
			wantTotal: 1000,
		},
		{
			name: "Rounding check",
			items: []*InvoiceItem{
				{Quantity: 1.5, Rate: 1005}, // 1507.5 -> 1508
			},
			taxRate:   0.15, // 1508 * 0.15 = 226.2 -> 226
			wantSub:   1508,
			wantTax:   226,
			wantTotal: 1734,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewService(nil, nil, nil, nil)
			inv := &Invoice{
				Items:   tt.items,
				TaxRate: tt.taxRate,
			}

			svc.calculateTotals(inv)

			if inv.Subtotal != tt.wantSub {
				t.Errorf("Subtotal = %v, want %v", inv.Subtotal, tt.wantSub)
			}
			if inv.TaxAmount != tt.wantTax {
				t.Errorf("TaxAmount = %v, want %v", inv.TaxAmount, tt.wantTax)
			}
			if inv.TotalAmount != tt.wantTotal {
				t.Errorf("TotalAmount = %v, want %v", inv.TotalAmount, tt.wantTotal)
			}
		})
	}
}
