package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
)

const (
	taskTypeCycleDetection = "cycle_detection"
	cycleEndpoint          = "/api/v1/cycle"
	maxRequestBodySize     = 1 << 20
)

type GraphRequest struct {
	Edges [][]string `json:"edges"`
}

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

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return fmt.Errorf("инициализация подключения к PostgreSQL: %w", err)
	}
	defer db.Close()

	if err := waitForDatabase(db); err != nil {
		return err
	}

	app := fiber.New(fiber.Config{BodyLimit: maxRequestBodySize})
	client := &http.Client{Timeout: 10 * time.Second}

	app.Get("/health", func(c *fiber.Ctx) error {
		if err := db.PingContext(c.UserContext()); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "unavailable",
				"error":  "База данных недоступна",
			})
		}
		return c.JSON(fiber.Map{"status": "ok"})
	})

	app.Post("/solve/cycle", func(c *fiber.Ctx) error {
		var req GraphRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Неверный формат JSON"})
		}

		payloadBytes, err := json.Marshal(req)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Не удалось обработать граф"})
		}
		payload := string(payloadBytes)

		var cachedResult []byte
		err = db.QueryRowContext(
			c.UserContext(),
			"SELECT result FROM graph_cache WHERE task_type = $1 AND graph_payload = $2::jsonb LIMIT 1",
			taskTypeCycleDetection,
			payload,
		).Scan(&cachedResult)
		switch {
		case err == nil:
			return c.JSON(fiber.Map{
				"status": "success",
				"source": "database_cache",
				"data":   json.RawMessage(cachedResult),
			})
		case errors.Is(err, sql.ErrNoRows):
		default:
			log.Printf("Ошибка чтения кэша PostgreSQL: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Не удалось проверить кэш"})
		}

		workerRequest, err := http.NewRequestWithContext(
			c.UserContext(),
			http.MethodPost,
			strings.TrimRight(pythonURL, "/")+cycleEndpoint,
			bytes.NewReader(payloadBytes),
		)
		if err != nil {
			log.Printf("Ошибка создания запроса к Python-воркеру: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Не удалось подготовить запрос"})
		}
		workerRequest.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)

		resp, err := client.Do(workerRequest)
		if err != nil {
			log.Printf("Ошибка запроса к Python-воркеру: %v", err)
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "Python-микросервис недоступен"})
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(io.LimitReader(resp.Body, maxRequestBodySize+1))
		if err != nil {
			log.Printf("Ошибка чтения ответа Python-воркера: %v", err)
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "Не удалось прочитать ответ Python-микросервиса"})
		}
		if len(body) > maxRequestBodySize {
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "Ответ Python-микросервиса слишком большой"})
		}
		if resp.StatusCode != http.StatusOK {
			log.Printf("Python-воркер вернул HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
			if resp.StatusCode >= http.StatusBadRequest && resp.StatusCode < http.StatusInternalServerError {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Некорректный формат графа"})
			}
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "Python-микросервис не смог обработать граф"})
		}
		if !json.Valid(body) {
			log.Printf("Python-воркер вернул некорректный JSON")
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "Python-микросервис вернул некорректный ответ"})
		}

		var resultObject map[string]json.RawMessage
		if err := json.Unmarshal(body, &resultObject); err != nil || resultObject == nil {
			log.Printf("Python-воркер вернул ответ неожиданного формата")
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "Python-микросервис вернул некорректный ответ"})
		}

		_, err = db.ExecContext(
			c.UserContext(),
			"INSERT INTO graph_cache (task_type, graph_payload, result) VALUES ($1, $2::jsonb, $3::jsonb) ON CONFLICT (task_type, graph_payload) DO NOTHING",
			taskTypeCycleDetection,
			payload,
			string(body),
		)
		if err != nil {
			log.Printf("Ошибка сохранения результата в кэш: %v", err)
		}

		return c.JSON(fiber.Map{
			"status": "success",
			"source": "python_worker",
			"data":   json.RawMessage(body),
		})
	})

	log.Println("AlgoNode API Gateway запущен на порту 8080")
	return app.Listen(":8080")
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
