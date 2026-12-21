package migrations

import (
	"context"
	_ "embed"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed 005_smart_team_builder.up.sql
var migration005SQL string

//go:embed 006_roles_and_telegram_bot.up.sql
var migration006SQL string

// ApplyLatest executes idempotent schema migrations (005, 006) so newly deployed instances never miss required tables or columns.
func ApplyLatest(ctx context.Context, pool *pgxpool.Pool) error {
	steps := []struct {
		name string
		sql  string
	}{
		{name: "005_smart_team_builder.up.sql", sql: migration005SQL},
		{name: "006_roles_and_telegram_bot.up.sql", sql: migration006SQL},
	}

	for _, step := range steps {
		if _, err := pool.Exec(ctx, step.sql); err != nil {
			return fmt.Errorf("apply %s: %w", step.name, err)
		}
		log.Printf("✓ Verified migration %s", step.name)
	}
	return nil
}
