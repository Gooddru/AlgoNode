package storage

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

func Open(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("инициализация подключения к PostgreSQL: %w", err)
	}
	if err := waitForDatabase(db); err != nil {
		db.Close()
		return nil, err
	}
	if err := ensureSavedGraphsTable(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("инициализация таблицы сохранённых графов: %w", err)
	}
	return db, nil
}

func waitForDatabase(db *sql.DB) error {
	const attempts = 10
	for attempt := 1; attempt <= attempts; attempt++ {
		if err := db.Ping(); err == nil {
			log.Println("Успешное подключение к PostgreSQL")
			return nil
		} else {
			log.Printf("Ожидание PostgreSQL (попытка %d/%d): %v", attempt, attempts, err)
		}
		if attempt < attempts {
			time.Sleep(2 * time.Second)
		}
	}
	return fmt.Errorf("не удалось подключиться к PostgreSQL после %d попыток", attempts)
}

func ensureSavedGraphsTable(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS saved_graphs (
			id BIGSERIAL PRIMARY KEY,
			name VARCHAR(120) NOT NULL,
			graph_data JSONB NOT NULL,
			graph_gv TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}
	_, err = db.Exec("CREATE INDEX IF NOT EXISTS saved_graphs_updated_at_idx ON saved_graphs (updated_at DESC)")
	return err
}
