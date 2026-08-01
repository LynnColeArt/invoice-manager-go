package project

import (
	"errors"
	"fmt"
	"time"
)

var ErrProjectNotFound = errors.New("project not found")

type Project struct {
	ID          string `json:"id"`
	ClientID    string `json:"client_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   int64  `json:"created_at"`
}

type Repository interface {
	Create(p *Project) error
	Get(id string) (*Project, error)
	ListByClient(clientID string) ([]*Project, error)
	Update(p *Project) error
	Delete(id string) error
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateProject(clientID, name, description string) (*Project, error) {
	if clientID == "" || name == "" {
		return nil, errors.New("client ID and name are required")
	}

	p := &Project{
		ID:          generateID(),
		ClientID:    clientID,
		Name:        name,
		Description: description,
		CreatedAt:   time.Now().Unix(),
	}

	if err := s.repo.Create(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) GetProject(id string) (*Project, error) {
	return s.repo.Get(id)
}

func (s *Service) ListProjects(clientID string) ([]*Project, error) {
	return s.repo.ListByClient(clientID)
}

func generateID() string {
	return fmt.Sprintf("prj_%d", time.Now().UnixNano())
}
