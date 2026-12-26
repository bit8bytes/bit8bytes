package client

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
	"uuid"

	genclients "github.com/bit8bytes/bit8bytes/internal/client/queries/gen/clients"
	genstages "github.com/bit8bytes/bit8bytes/internal/client/queries/gen/stages"
	"github.com/bit8bytes/bit8bytes/internal/database"
)

// Repository implements persistence for clients using SQLC-generated queries.
type Repository struct {
	q *genclients.Queries
}

// NewRepo returns a new Repository backed by db.
func NewRepo(db *sql.DB) *Repository {
	return &Repository{q: genclients.New(db)}
}

// Insert inserts a new client record and returns it.
func (r *Repository) Insert(ctx context.Context, c Client) (Client, error) {
	now := time.Now().Unix()
	row, err := r.q.Insert(ctx, genclients.InsertParams{
		ID:             uuid.New().String(),
		FirstName:      c.FirstName,
		MiddleName:     database.NullString(c.MiddleName),
		LastName:       c.LastName,
		Email:          database.NullString(c.Email),
		Phone:          database.NullString(c.Phone),
		OrganizationID: database.NullUUID(c.OrganizationID),
		StageID:        c.StageID.String(),
		Notes:          database.NullString(c.Notes),
		CreatedAt:      now,
		UpdatedAt:      now,
	})
	if err != nil {
		return Client{}, fmt.Errorf("insert client: %w", database.NormalizeError(err))
	}
	return fromRow(row)
}

// Get returns the client with the given id, or database.ErrNotFound.
func (r *Repository) Get(ctx context.Context, id uuid.UUID) (Client, error) {
	row, err := r.q.Get(ctx, id.String())
	if errors.Is(err, sql.ErrNoRows) {
		return Client{}, database.ErrNotFound
	}
	if err != nil {
		return Client{}, fmt.Errorf("get client: %w", err)
	}
	return fromRow(row)
}

// List returns all clients with their current stage.
func (r *Repository) List(ctx context.Context) ([]WithStage, error) {
	rows, err := r.q.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list clients: %w", err)
	}
	cs := make([]WithStage, 0, len(rows))
	for _, row := range rows {
		c, err := fromRow(genclients.Client{
			ID:             row.ID,
			FirstName:      row.FirstName,
			MiddleName:     row.MiddleName,
			LastName:       row.LastName,
			Email:          row.Email,
			Phone:          row.Phone,
			OrganizationID: row.OrganizationID,
			StageID:        row.StageID,
			Notes:          row.Notes,
			CreatedAt:      row.CreatedAt,
			UpdatedAt:      row.UpdatedAt,
		})
		if err != nil {
			return nil, err
		}
		cs = append(cs, WithStage{Client: c, StageName: row.StageName})
	}
	return cs, nil
}

// Update updates a client record and returns it.
func (r *Repository) Update(ctx context.Context, c Client) (Client, error) {
	row, err := r.q.Update(ctx, genclients.UpdateParams{
		ID:             c.ID.String(),
		FirstName:      c.FirstName,
		MiddleName:     database.NullString(c.MiddleName),
		LastName:       c.LastName,
		Email:          database.NullString(c.Email),
		Phone:          database.NullString(c.Phone),
		OrganizationID: database.NullUUID(c.OrganizationID),
		StageID:        c.StageID.String(),
		Notes:          database.NullString(c.Notes),
		UpdatedAt:      time.Now().Unix(),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Client{}, database.ErrNotFound
	}
	if err != nil {
		return Client{}, fmt.Errorf("update client: %w", database.NormalizeError(err))
	}
	return fromRow(row)
}

// Delete removes the client with the given id.
func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.q.Delete(ctx, id.String()); err != nil {
		return fmt.Errorf("delete client: %w", err)
	}
	return nil
}

// StagesRepository implements persistence for client stages using SQLC-generated queries.
type StagesRepository struct {
	q *genstages.Queries
}

// NewStagesRepo returns a new StagesRepository backed by db.
func NewStagesRepo(db *sql.DB) *StagesRepository {
	return &StagesRepository{q: genstages.New(db)}
}

// List returns all client stages ordered by position.
func (r *StagesRepository) List(ctx context.Context) ([]Stage, error) {
	rows, err := r.q.ListStages(ctx)
	if err != nil {
		return nil, fmt.Errorf("list stages: %w", err)
	}
	stages := make([]Stage, 0, len(rows))
	for _, row := range rows {
		id, err := uuid.Parse(row.ID)
		if err != nil {
			return nil, fmt.Errorf("parse stage id: %w", err)
		}
		stages = append(stages, Stage{
			ID:       id,
			Name:     row.Name,
			Position: int(row.Position),
		})
	}
	return stages, nil
}

func fromRow(row genclients.Client) (Client, error) {
	id, err := uuid.Parse(row.ID)
	if err != nil {
		return Client{}, fmt.Errorf("parse client id: %w", err)
	}
	stageID, err := uuid.Parse(row.StageID)
	if err != nil {
		return Client{}, fmt.Errorf("parse stage id: %w", err)
	}
	orgID, err := database.UUID(row.OrganizationID)
	if err != nil {
		return Client{}, fmt.Errorf("parse organization id: %w", err)
	}
	return Client{
		ID:             id,
		FirstName:      row.FirstName,
		MiddleName:     database.String(row.MiddleName),
		LastName:       row.LastName,
		Email:          database.String(row.Email),
		Phone:          database.String(row.Phone),
		OrganizationID: orgID,
		StageID:        stageID,
		Notes:          database.String(row.Notes),
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}, nil
}
