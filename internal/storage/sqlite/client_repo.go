package sqlite

import (
	"database/sql"
	"invoice-manager/internal/client"
	"time"
)

type ClientRepo struct {
	db *sql.DB
}

func NewClientRepo(db *sql.DB) *ClientRepo {
	return &ClientRepo{db: db}
}

func (r *ClientRepo) Create(c *client.Client) error {
	_, err := r.db.Exec(
		"INSERT INTO clients (id, name, email, address, tax_id, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		c.ID, c.Name, c.Email, c.Address, c.TaxID, c.CreatedAt,
	)
	return err
}

func (r *ClientRepo) Get(id string) (*client.Client, error) {
	var c client.Client
	err := r.db.QueryRow(
		"SELECT id, name, email, address, tax_id, created_at FROM clients WHERE id = ?",
		id,
	).Scan(&c.ID, &c.Name, &c.Email, &c.Address, &c.TaxID, &c.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, client.ErrClientNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *ClientRepo) List() ([]*client.Client, error) {
	rows, err := r.db.Query("SELECT id, name, email, address, tax_id, created_at FROM clients")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clients []*client.Client
	for rows.Next() {
		var c client.Client
		if err := rows.Scan(&c.ID, &c.Name, &c.Email, &c.Address, &c.TaxID, &c.CreatedAt); err != nil {
			return nil, err
		}
		clients = append(clients, &c)
	}
	return clients, nil
}

func (r *ClientRepo) Update(c *client.Client) error {
	_, err := r.db.Exec(
		"UPDATE clients SET name=?, email=?, address=?, tax_id=? WHERE id=?",
		c.Name, c.Email, c.Address, c.TaxID, c.ID,
	)
	return err
}

func (r *ClientRepo) Delete(id string) error {
	_, err := r.db.Exec("DELETE FROM clients WHERE id=?", id)
	return err
}
