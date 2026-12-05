package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRefreshTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "refresh_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("token_hash").Length(64).Unique()
		table.Timestamp("expires_at")
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "expires_at")
	})
}
