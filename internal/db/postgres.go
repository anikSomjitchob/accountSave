package db

import (
    "fmt"
    _ "github.com/lib/pq"
    "github.com/jmoiron/sqlx"
)

func NewPostgres(dsn string) (*sqlx.DB, error) {
    db, err := sqlx.Connect("postgres", dsn)
    if err != nil {
        return nil, err
    }
    return db, nil
}

func RunMigrations(db *sqlx.DB) error {
    _, err := db.Exec(`
    CREATE TABLE IF NOT EXISTS person (
        id SERIAL PRIMARY KEY,
        first_name VARCHAR(100) NOT NULL,
        last_name VARCHAR(100) NOT NULL,
        address TEXT,
        birth_date DATE NOT NULL,
        created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
    );
    `)
    if err != nil {
        return fmt.Errorf("migration: %w", err)
    }
    return nil
}
