package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTodosTable(ctx context.Context) error {
	return schema.Create(ctx, "todos", func(table *schema.Blueprint) {
		table.UUID("id").Primary().Unique()
		table.String("name").Length(350)
		table.Boolean("complete").Default(false)
		table.Timestamp("complete_at").Nullable()
		table.Timestamps()
	})
}
