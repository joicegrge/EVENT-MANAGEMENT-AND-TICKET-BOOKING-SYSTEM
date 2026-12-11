package database

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/lib/pq" // PostgreSQL driver

	"eventbooking/ent"
	"eventbooking/internal/config"
)

// Connect opens PostgreSQL, builds the Ent client and runs the auto-migration,
// which creates/updates the tables to match ent/schema.
func Connect(ctx context.Context, cfg config.Config) (*ent.Client, error) {
	drv, err := entsql.Open(dialect.Postgres, cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := drv.DB().PingContext(ctx); err != nil {
		drv.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	client := ent.NewClient(ent.Driver(drv))
	if err := client.Schema.Create(ctx); err != nil {
		client.Close()
		return nil, fmt.Errorf("run migration: %w", err)
	}
	return client, nil
}
