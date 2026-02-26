package database

import (
	"database/sql"

	"fmt"
	"sync"
	"task-1/config"

	_ "github.com/lib/pq"
)

var (
	once sync.Once
	db   *sql.DB
)

func GetDB() (*sql.DB, error) {

	var err error

	once.Do(func() {

		db, err = initPostgresDB()

	})

	if err != nil {

		return db, err
	}

	return db, nil
}

func initPostgresDB() (*sql.DB, error) {

	cfg, err := config.NewDBConf()

	if err != nil {

		return nil, fmt.Errorf("can't load the database config: %w", err)
	}

	dsn := cfg.ConnectionString()

	db, err := sql.Open("postgres", dsn)

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return db, nil
}
