package organization

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/bit8bytes/bit8bytes/internal/database"
)

var (
	// ErrNotFound is returned when the requested organization does not exist.
	ErrNotFound = errors.New("organization not found")
	// ErrConflict is returned when an organization with the same identity already exists.
	ErrConflict = errors.New("organization already exists")
)

type repo interface {
	Insert(ctx context.Context, o Organization) (Organization, error)
	Get(ctx context.Context, id uuid.UUID) (Organization, error)
	List(ctx context.Context) ([]Organization, error)
	Update(ctx context.Context, o Organization) (Organization, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// Service provides business logic for organization operations.
type Service struct {
	r repo
}

// NewService returns a new Service using the given repo.
func NewService(r repo) *Service {
	return &Service{r: r}
}

// Create inserts a new organization and returns it.
func (s *Service) Create(ctx context.Context, o Organization) (Organization, error) {
	result, err := s.r.Insert(ctx, o)
	if err != nil {
		return Organization{}, fmt.Errorf("create: %w", err)
	}
	return result, nil
}

// Get returns the organization with the given id, or ErrNotFound.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (Organization, error) {
	o, err := s.r.Get(ctx, id)
	if errors.Is(err, database.ErrNotFound) {
		return Organization{}, ErrNotFound
	}
	if err != nil {
		return Organization{}, fmt.Errorf("get: %w", err)
	}
	return o, nil
}

// List returns all organizations.
func (s *Service) List(ctx context.Context) ([]Organization, error) {
	orgs, err := s.r.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list: %w", err)
	}
	return orgs, nil
}

// Update updates an organization record and returns it.
func (s *Service) Update(ctx context.Context, o Organization) (Organization, error) {
	result, err := s.r.Update(ctx, o)
	if errors.Is(err, database.ErrNotFound) {
		return Organization{}, ErrNotFound
	}
	if err != nil {
		return Organization{}, fmt.Errorf("update: %w", err)
	}
	return result, nil
}

// Delete removes the organization with the given id.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.r.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete: %w", err)
	}
	return nil
}
