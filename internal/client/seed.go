package client

import (
	"context"
	"database/sql"
	"fmt"
	"uuid"

	"github.com/bit8bytes/bit8bytes/internal/client/queries/gen/stages"
)

// SeedStages upserts the default sales pipeline stages into db.
func SeedStages(ctx context.Context, db *sql.DB) error {
	defaultStages := []stages.UpsertStageParams{
		{ID: uuid.New().String(), Name: "Lead", Position: 1},
		{ID: uuid.New().String(), Name: "Outreach", Position: 2},
		{ID: uuid.New().String(), Name: "Demo", Position: 3},
		{ID: uuid.New().String(), Name: "Customer", Position: 4},
	}
	q := stages.New(db)
	for _, s := range defaultStages {
		if _, err := q.UpsertStage(ctx, s); err != nil {
			return fmt.Errorf("seed stage %q: %w", s.Name, err)
		}
	}
	return nil
}
