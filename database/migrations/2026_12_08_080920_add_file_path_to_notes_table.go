package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addFilePathToNotesTable(ctx context.Context) error {
	return schema.Alter(ctx, "notes", func(table *schema.Blueprint) {
		table.String("file_path").Nullable()
	})
}
