package sqlite

import (
	"database/sql"
	"invoice-manager/internal/project"
)

type ProjectRepo struct {
	db *sql.DB
}

func NewProjectRepo(db *sql.DB) *ProjectRepo {
	return &ProjectRepo{db: db}
}

func (r *ProjectRepo) Create(p *project.Project) error {
	_, err := r.db.Exec(
		"INSERT INTO projects (id, client_id, name, description, created_at) VALUES (?, ?, ?, ?, ?)",
		p.ID, p.ClientID, p.Name, p.Description, p.CreatedAt,
	)
	return err
}

func (r *ProjectRepo) Get(id string) (*project.Project, error) {
	var p project.Project
	err := r.db.QueryRow(
		"SELECT id, client_id, name, description, created_at FROM projects WHERE id = ?",
		id,
	).Scan(&p.ID, &p.ClientID, &p.Name, &p.Description, &p.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, project.ErrProjectNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProjectRepo) ListByClient(clientID string) ([]*project.Project, error) {
	rows, err := r.db.Query("SELECT id, client_id, name, description, created_at FROM projects WHERE client_id = ?", clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []*project.Project
	for rows.Next() {
		var p project.Project
		if err := rows.Scan(&p.ID, &p.ClientID, &p.Name, &p.Description, &p.CreatedAt); err != nil {
			return nil, err
		}
		projects = append(projects, &p)
	}
	return projects, nil
}

func (r *ProjectRepo) Update(p *project.Project) error {
	_, err := r.db.Exec(
		"UPDATE projects SET name=?, description=? WHERE id=?",
		p.Name, p.Description, p.ID,
	)
	return err
}

func (r *ProjectRepo) Delete(id string) error {
	_, err := r.db.Exec("DELETE FROM projects WHERE id=?", id)
	return err
}
