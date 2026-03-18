package databasesqlite

import "database/sql"

func InitializeConnection() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "../../gigo.db")

	if err != nil {
		return nil, err
	}

	return db, nil
}
