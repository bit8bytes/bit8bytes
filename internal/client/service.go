package client

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/bit8bytes/bit8bytes/internal/database"
)

var (
	// ErrNotFound is returned when the requested client does not exist.
	ErrNotFound = errors.New("client not found")
	// ErrConflict is returned when a client with the same identity already exists.
	ErrConflict = errors.New("client already exists")
)

type repo interface {
	Insert(ctx context.Context, c Client) (Client, error)
	Get(ctx context.Context, id uuid.UUID) (Client, error)
	List(ctx context.Context) ([]WithStage, error)
	Update(ctx context.Context, c Client) (Client, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type stagesRepo interface {
	List(ctx context.Context) ([]Stage, error)
}

// Service provides business logic for client operations.
type Service struct {
	r  repo
	sr stagesRepo
}

// NewService returns a new Service using the given repo and stages repo.
func NewService(r repo, sr stagesRepo) *Service {
	return &Service{r: r, sr: sr}
}

// ListStages returns all available sales pipeline stages.
func (s *Service) ListStages(ctx context.Context) ([]Stage, error) {
	stages, err := s.sr.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list stages: %w", err)
	}
	return stages, nil
}

// Create inserts a new client and returns it.
func (s *Service) Create(ctx context.Context, c Client) (Client, error) {
	result, err := s.r.Insert(ctx, c)
	if err != nil {
		return Client{}, fmt.Errorf("create: %w", err)
	}
	return result, nil
}

// Get returns the client with the given id, or ErrNotFound.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (Client, error) {
	c, err := s.r.Get(ctx, id)
	if errors.Is(err, database.ErrNotFound) {
		return Client{}, ErrNotFound
	}
	if err != nil {
		return Client{}, fmt.Errorf("get: %w", err)
	}
	return c, nil
}

// List returns all clients with their current stage and activity metrics.
func (s *Service) List(ctx context.Context) ([]WithStage, error) {
	cs, err := s.r.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list: %w", err)
	}
	now := time.Now()
	for i, c := range cs {
		cs[i].DaysSinceUpdate = int(now.Sub(time.Unix(c.UpdatedAt, 0)).Hours() / 24)
	}
	return cs, nil
}

// Update updates a client record and returns it.
func (s *Service) Update(ctx context.Context, c Client) (Client, error) {
	result, err := s.r.Update(ctx, c)
	if errors.Is(err, database.ErrNotFound) {
		return Client{}, ErrNotFound
	}
	if err != nil {
		return Client{}, fmt.Errorf("update: %w", err)
	}
	return result, nil
}

// Delete removes the client with the given id.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.r.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete: %w", err)
	}
	return nil
}
