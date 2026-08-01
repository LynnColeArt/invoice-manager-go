package sqlite

import (
	"database/sql"
	"invoice-manager/internal/schedule"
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

		// Load items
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
