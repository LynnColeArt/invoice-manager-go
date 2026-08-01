package sqlite

import (
	"database/sql"
	"invoice-manager/internal/audit"
)

type AuditRepo struct {
	db *sql.DB
}

func NewAuditRepo(db *sql.DB) *AuditRepo {
	return &AuditRepo{db: db}
}

func (r *AuditRepo) Log(e *audit.Event) error {
	_, err := r.db.Exec(
		"INSERT INTO audit_events (id, domain, entity_id, action, old_value, new_value, timestamp, user_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		e.ID, e.Domain, e.EntityID, e.Action, e.OldValue, e.NewValue, e.Timestamp, e.UserID,
	)
	return err
}

func (r *AuditRepo) ListByEntity(domain, entityID string) ([]*audit.Event, error) {
	rows, err := r.db.Query("SELECT id, domain, entity_id, action, old_value, new_value, timestamp, user_id FROM audit_events WHERE domain = ? AND entity_id = ?", domain, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*audit.Event
	for rows.Next() {
		var e audit.Event
		if err := rows.Scan(&e.ID, &e.Domain, &e.EntityID, &e.Action, &e.OldValue, &e.NewValue, &e.Timestamp, &e.UserID); err != nil {
			return nil, err
		}
		events = append(events, &e)
	}
	return events, nil
}
