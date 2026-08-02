package sqlite

import (
	"database/sql"
	"fmt"
	"invoice-manager/internal/invoice"
	"invoice-manager/internal/schedule"
	"invoice-manager/internal/storage"
	"time"
)

type ScheduleRepo struct {
	db *sql.DB
}

func NewScheduleRepo(db *sql.DB) *ScheduleRepo {
	return &ScheduleRepo{db: db}
}

func (r *ScheduleRepo) Create(s *schedule.Schedule) error {
	_, err := r.db.Exec(
		"INSERT INTO schedules (id, client_id, project_id, recurrence, tax_rate, next_run_date, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		s.ID, s.ClientID, s.ProjectID, s.Recurrence, s.TaxRate, s.NextRunDate, s.CreatedAt,
	)
	if err != nil {
		return err
	}

	for _, item := range s.Items {
		_, err = r.db.Exec(
			"INSERT INTO schedule_items (schedule_id, description, quantity, rate) VALUES (?, ?, ?, ?)",
			s.ID, item.Description, item.Quantity, item.Rate,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *ScheduleRepo) ListDue() ([]*schedule.Schedule, error) {
	rows, err := r.db.Query("SELECT id, client_id, project_id, recurrence, tax_rate, next_run_date, created_at FROM schedules WHERE next_run_date <= ?", time.Now())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []*schedule.Schedule
	for rows.Next() {
		var s schedule.Schedule
		if err := rows.Scan(&s.ID, &s.ClientID, &s.ProjectID, &s.Recurrence, &s.TaxRate, &s.NextRunDate, &s.CreatedAt); err != nil {
			return nil, err
		}

		itemRows, err := r.db.Query("SELECT description, quantity, rate FROM schedule_items WHERE schedule_id = ?", s.ID)
		if err != nil {
			return nil, err
		}
		for itemRows.Next() {
			var itm schedule.InvoiceItem
			if err := itemRows.Scan(&itm.Description, &itm.Quantity, &itm.Rate); err != nil {
				itemRows.Close()
				return nil, err
			}
			s.Items = append(s.Items, itm)
		}
		itemRows.Close()

		schedules = append(schedules, &s)
	}
	return schedules, nil
}

func (r *ScheduleRepo) Update(s *schedule.Schedule) error {
	_, err := r.db.Exec(
		"UPDATE schedules SET next_run_date=? WHERE id=?",
		s.NextRunDate, s.ID,
	)
	return err
}

func (r *ScheduleRepo) Delete(id string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM schedule_items WHERE schedule_id=?", id); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM schedules WHERE id=?", id); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *ScheduleRepo) ProcessSchedule(sch *schedule.Schedule) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Allocate Invoice Number
	_, err = tx.Exec("INSERT INTO sequences (name, value) VALUES ('invoice_number', 1000) ON CONFLICT(name) DO NOTHING")
	if err != nil {
		return err
	}
	_, err = tx.Exec("UPDATE sequences SET value = value + 1 WHERE name = 'invoice_number'")
	if err != nil {
		return err
	}
	var nextNo int
	err = tx.QueryRow("SELECT value FROM sequences WHERE name = 'invoice_number'").Scan(&nextNo)
	if err != nil {
		return err
	}
	number := fmt.Sprintf("INV-%d", nextNo)

	// 2. Create Invoice
	invID := storage.GenerateID("inv")
	_, err = tx.Exec(
		"INSERT INTO invoices (id, number, client_id, project_id, status, subtotal, tax_rate, tax_amount, total_amount, issue_date, due_date, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		invID, number, sch.ClientID, sch.ProjectID, invoice.StatusDraft, 0, sch.TaxRate, 0, 0, time.Now(), time.Now().AddDate(0, 0, 30), time.Now().Unix(), time.Now().Unix(),
	)
	if err != nil {
		return err
	}

	// 3. Create Items
	for _, itm := range sch.Items {
		itemID := storage.GenerateID("itm")
		total := int64(itm.Quantity * float64(itm.Rate))
		_, err = tx.Exec(
			"INSERT INTO invoice_items (id, invoice_id, description, quantity, rate, total) VALUES (?, ?, ?, ?, ?, ?)",
			itemID, invID, itm.Description, itm.Quantity, itm.Rate, total,
		)
		if err != nil {
			return err
		}
	}

	// 4. Update Invoice Totals (simplified, normally calculateTotals would be used)
	var subtotal int64
	for _, itm := range sch.Items {
		subtotal += int64(itm.Quantity * float64(itm.Rate))
	}
	taxAmount := int64(float64(subtotal) * sch.TaxRate)
	totalAmount := subtotal + taxAmount

	_, err = tx.Exec("UPDATE invoices SET subtotal=?, tax_amount=?, total_amount=? WHERE id=?", subtotal, taxAmount, totalAmount, invID)
	if err != nil {
		return err
	}

	// 5. Advance Schedule
	now := time.Now()
	var nextRunDate time.Time
	switch sch.Recurrence {
	case schedule.Daily:
		nextRunDate = now.AddDate(0, 0, 1)
	case schedule.Weekly:
		nextRunDate = now.AddDate(0, 0, 7)
	case schedule.Monthly:
		nextRunDate = now.AddDate(0, 1, 0)
	}

	_, err = tx.Exec("UPDATE schedules SET next_run_date=? WHERE id=?", nextRunDate, sch.ID)
	if err != nil {
		return err
	}

	return tx.Commit()
}
