package mysql

import (
	"context"
	"database/sql"
	"fmt"
)

func EnsureSchema(ctx context.Context, db *sql.DB) error {
	columns := []struct {
		name string
		def  string
	}{
		{"source_url", "VARCHAR(1000) NOT NULL DEFAULT '' AFTER id"},
		{"repo_owner", "VARCHAR(255) NOT NULL DEFAULT '' AFTER source_url"},
		{"repo_name", "VARCHAR(255) NOT NULL DEFAULT '' AFTER repo_owner"},
		{"issue_number", "INT NOT NULL DEFAULT 0 AFTER repo_name"},
		{"published_comment_url", "VARCHAR(1000) NOT NULL DEFAULT '' AFTER issue_number"},
	}
	for _, column := range columns {
		var exists int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'tasks' AND column_name = ?`, column.name).Scan(&exists); err != nil {
			return fmt.Errorf("check task column %s: %w", column.name, err)
		}
		if exists == 0 {
			if _, err := db.ExecContext(ctx, fmt.Sprintf("ALTER TABLE tasks ADD COLUMN %s %s", column.name, column.def)); err != nil {
				return fmt.Errorf("add task column %s: %w", column.name, err)
			}
		}
	}
	return nil
}
