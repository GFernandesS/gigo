package database

import (
	"database/sql"
	"log/slog"

	"github.com/GFernandesS/gigo/internal/database/sqlite"
	_ "modernc.org/sqlite"
)

func ListTemplates() (map[string]struct{}, error) {
	db, err := databasesqlite.InitializeConnection()

	if err != nil {
		return nil, err
	}

	defer func(db *sql.DB) {
		if err := db.Close(); err != nil {
			slog.Warn("Error closing database connection", err)
		}
	}(db)

	listTemplatesQuery := `SELECT id FROM Templates ORDER BY name ASC`

	templates := make(map[string]struct{})

	rows, err := db.Query(listTemplatesQuery)

	defer func(rows *sql.Rows) {
		if rows != nil {
			err := rows.Close()

			if err != nil {
				slog.Warn("Error closing rows enumerable", err)
			}
		}
	}(rows)

	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var name string

		if err := rows.Scan(&name); err != nil {
			continue
		}

		templates[name] = struct{}{}
	}

	return templates, nil
}
