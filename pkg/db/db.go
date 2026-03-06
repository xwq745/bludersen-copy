package db

import (
	"os"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func connect() (*sqlx.DB, error) {
	pgdsn := os.Getenv("POSTGRES_DSN")

	db, err := sqlx.Connect("postgres", pgdsn)
	if err != nil {
		return nil, err
	}

	return db, nil
}
