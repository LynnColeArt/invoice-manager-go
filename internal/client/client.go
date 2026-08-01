package client

import (
	"errors"
	"fmt"
	"time"
)

var ErrClientNotFound = errors.New("client not found")

type Client struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Address   string `json:"address"`
	TaxID     string `json:"tax_id"`
	CreatedAt int64  `json:"created_at"`
}

type Repository interface {
	Create(c *Client) error
	Get(id string) (*Client, error)
	List() ([]*Client, error)
	Update(c *Client) error
	Delete(id string) error
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateClient(name, email, address, taxID string) (*Client, error) {
	if name == "" || email == "" {
		return nil, errors.New("name and email are required")
	}

	c := &Client{
		ID:        generateID(),
		Name:      name,
		Email:     email,
		Address:   address,
		TaxID:     taxID,
		CreatedAt: time.Now().Unix(),
	}

	if err := s.repo.Create(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetClient(id string) (*Client, error) {
	return s.repo.Get(id)
}

func (s *Service) ListClients() ([]*Client, error) {
	return s.repo.List()
}

func generateID() string {
	return fmt.Sprintf("cli_%d", time.Now().UnixNano())
}
