package db

import (
	"database/sql"

	_ "github.com/lib/pq"
)

// Open opens and pings a PostgreSQL connection pool via database/sql +
// lib/pq. Callers are responsible for closing the returned *sql.DB.
func Open(databaseURL string) (*sql.DB, error) {
	sqlDB, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, err
	}

	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, err
	}

	return sqlDB, nil
}
