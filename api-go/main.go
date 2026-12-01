package main

import (
	"embed"
	"fmt"
	"log"
	"os"

	"algonode/internal/api"
	"algonode/internal/storage"
)

//go:embed web/index.html
var webFiles embed.FS

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	pythonURL := os.Getenv("PYTHON_WORKER_URL")
	if pythonURL == "" {
		pythonURL = "http://localhost:8000"
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://admin:password@localhost:5432/algonode?sslmode=disable"
	}

	db, err := storage.Open(dbURL)
	if err != nil {
		return err
	}
	defer db.Close()

	indexHTML, err := webFiles.ReadFile("web/index.html")
	if err != nil {
		return fmt.Errorf("чтение веб-интерфейса: %w", err)
	}
	app := api.New(db, pythonURL, indexHTML)

	log.Println("AlgoNode API Gateway запущен на порту 8080")
	return app.Listen(":8080")
}
