// Package client provides domain types and service layer for CRM client management.
package client

import "uuid"

// Stage represents a sales pipeline stage.
type Stage struct {
	ID       uuid.UUID
	Name     string
	Position int
}

// Client represents a CRM client contact.
type Client struct {
	ID             uuid.UUID
	FirstName      string
	MiddleName     *string
	LastName       string
	Email          *string
	Phone          *string
	OrganizationID *uuid.UUID
	StageID        uuid.UUID
	Notes          *string
	CreatedAt      int64
	UpdatedAt      int64
}

// WithStage embeds Client and includes the associated stage name and activity metrics.
type WithStage struct {
	Client
	StageName       string
	DaysSinceUpdate int
}
