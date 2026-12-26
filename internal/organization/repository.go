package organization

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/bit8bytes/bit8bytes/internal/database"
	genorgs "github.com/bit8bytes/bit8bytes/internal/organization/queries/gen/organizations"
)

// Repository implements persistence for organizations using SQLC-generated queries.
type Repository struct {
	q *genorgs.Queries
}

// NewRepo returns a new Repository backed by db.
func NewRepo(db *sql.DB) *Repository {
	return &Repository{q: genorgs.New(db)}
}

// Insert inserts a new organization record and returns it.
func (r *Repository) Insert(ctx context.Context, o Organization) (Organization, error) {
	now := time.Now().Unix()
	row, err := r.q.InsertOrganization(ctx, genorgs.InsertOrganizationParams{
		ID:        uuid.New().String(),
		Name:      o.Name,
		ParentID:  toNullString(o.ParentID),
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		return Organization{}, fmt.Errorf("insert organization: %w", database.NormalizeError(err))
	}
	return fromRow(row)
}

// Get returns the organization with the given id, or database.ErrNotFound.
func (r *Repository) Get(ctx context.Context, id uuid.UUID) (Organization, error) {
	row, err := r.q.GetOrganization(ctx, id.String())
	if errors.Is(err, sql.ErrNoRows) {
		return Organization{}, database.ErrNotFound
	}
	if err != nil {
		return Organization{}, fmt.Errorf("get organization: %w", err)
	}
	return fromRow(row)
}

// List returns all organizations.
func (r *Repository) List(ctx context.Context) ([]Organization, error) {
	rows, err := r.q.ListOrganizations(ctx)
	if err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}
	orgs := make([]Organization, 0, len(rows))
	for _, row := range rows {
		o, err := fromRow(row)
		if err != nil {
			return nil, err
		}
		orgs = append(orgs, o)
	}
	return orgs, nil
}

// Update updates an organization record and returns it.
func (r *Repository) Update(ctx context.Context, o Organization) (Organization, error) {
	row, err := r.q.UpdateOrganization(ctx, genorgs.UpdateOrganizationParams{
		ID:        o.ID.String(),
		Name:      o.Name,
		ParentID:  toNullString(o.ParentID),
		UpdatedAt: time.Now().Unix(),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Organization{}, database.ErrNotFound
	}
	if err != nil {
		return Organization{}, fmt.Errorf("update organization: %w", database.NormalizeError(err))
	}
	return fromRow(row)
}

// Delete removes the organization with the given id.
func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.q.DeleteOrganization(ctx, id.String()); err != nil {
		return fmt.Errorf("delete organization: %w", err)
	}
	return nil
}

func fromRow(row genorgs.Organization) (Organization, error) {
	id, err := uuid.Parse(row.ID)
	if err != nil {
		return Organization{}, fmt.Errorf("parse organization id: %w", err)
	}
	var parentID *uuid.UUID
	if row.ParentID.Valid {
		parsed, err := uuid.Parse(row.ParentID.String)
		if err != nil {
			return Organization{}, fmt.Errorf("parse organization parent_id: %w", err)
		}
		parentID = &parsed
	}
	return Organization{
		ID:        id,
		Name:      row.Name,
		ParentID:  parentID,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}

func toNullString(id *uuid.UUID) sql.NullString {
	if id == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: id.String(), Valid: true}
}
