// Package organization provides domain types and service layer for CRM organization management.
package organization

import "uuid"

// Organization represents a company or group that clients belong to.
type Organization struct {
	ID        uuid.UUID
	Name      string
	ParentID  *uuid.UUID
	CreatedAt int64
	UpdatedAt int64
}
