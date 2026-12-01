package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"
)

const (
	taskTypeCycleDetection   = "cycle_detection"
	taskTypeShortestPath     = "shortest_path"
	taskTypeTopological      = "topological_sort"
	taskTypeBellmanFord      = "bellman_ford"
	taskTypeStrongComponents = "strong_components"
	cycleEndpoint            = "/api/v1/cycle"
	shortestPathEndpoint     = "/api/v1/shortest-path"
	topologicalEndpoint      = "/api/v1/topological-sort"
	bellmanFordEndpoint      = "/api/v1/bellman-ford"
	strongComponentsEndpoint = "/api/v1/strongly-connected-components"
)

type graphRequest struct {
	Edges [][]string `json:"edges"`
}

func registerAnalysisRoutes(app *fiber.App, db *sql.DB, client *http.Client, pythonURL string) {
	app.Post("/solve/cycle", func(c *fiber.Ctx) error {
		var req graphRequest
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

	app.Post("/solve/shortest-path", func(c *fiber.Ctx) error {
		return proxyTask(c, db, client, pythonURL, taskTypeShortestPath, shortestPathEndpoint)
	})
	app.Post("/solve/topological-sort", func(c *fiber.Ctx) error {
		return proxyTask(c, db, client, pythonURL, taskTypeTopological, topologicalEndpoint)
	})
	app.Post("/solve/bellman-ford", func(c *fiber.Ctx) error {
		return proxyTask(c, db, client, pythonURL, taskTypeBellmanFord, bellmanFordEndpoint)
	})
	app.Post("/solve/strongly-connected-components", func(c *fiber.Ctx) error {
		return proxyTask(c, db, client, pythonURL, taskTypeStrongComponents, strongComponentsEndpoint)
	})
}

func proxyTask(c *fiber.Ctx, db *sql.DB, client *http.Client, pythonURL, taskType, endpoint string) error {
	payloadBytes := bytes.TrimSpace(c.Body())
	if !json.Valid(payloadBytes) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Неверный формат JSON"})
	}
	payload := string(payloadBytes)

	var cachedResult []byte
	err := db.QueryRowContext(
		c.UserContext(),
		"SELECT result FROM graph_cache WHERE task_type = $1 AND graph_payload = $2::jsonb LIMIT 1",
		taskType,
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
		log.Printf("Ошибка чтения кэша PostgreSQL для %s: %v", taskType, err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Не удалось проверить кэш"})
	}

	workerRequest, err := http.NewRequestWithContext(
		c.UserContext(),
		http.MethodPost,
		strings.TrimRight(pythonURL, "/")+endpoint,
		bytes.NewReader(payloadBytes),
	)
	if err != nil {
		log.Printf("Ошибка создания запроса к Python-воркеру для %s: %v", taskType, err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Не удалось подготовить запрос"})
	}
	workerRequest.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)

	resp, err := client.Do(workerRequest)
	if err != nil {
		log.Printf("Ошибка запроса к Python-воркеру для %s: %v", taskType, err)
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "Python-микросервис недоступен"})
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxRequestBodySize+1))
	if err != nil {
		log.Printf("Ошибка чтения ответа Python-воркера для %s: %v", taskType, err)
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "Не удалось прочитать ответ Python-микросервиса"})
	}
	if len(body) > maxRequestBodySize {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "Ответ Python-микросервиса слишком большой"})
	}
	if resp.StatusCode != http.StatusOK {
		log.Printf("Python-воркер вернул HTTP %d для %s: %s", resp.StatusCode, taskType, strings.TrimSpace(string(body)))
		if resp.StatusCode >= http.StatusBadRequest && resp.StatusCode < http.StatusInternalServerError {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Некорректный запрос графа"})
		}
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "Python-микросервис не смог обработать граф"})
	}
	if !json.Valid(body) {
		log.Printf("Python-воркер вернул некорректный JSON для %s", taskType)
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "Python-микросервис вернул некорректный ответ"})
	}

	var resultObject map[string]json.RawMessage
	if err := json.Unmarshal(body, &resultObject); err != nil || resultObject == nil {
		log.Printf("Python-воркер вернул ответ неожиданного формата для %s", taskType)
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "Python-микросервис вернул некорректный ответ"})
	}

	_, err = db.ExecContext(
		c.UserContext(),
		"INSERT INTO graph_cache (task_type, graph_payload, result) VALUES ($1, $2::jsonb, $3::jsonb) ON CONFLICT (task_type, graph_payload) DO NOTHING",
		taskType,
		payload,
		string(body),
	)
	if err != nil {
		log.Printf("Ошибка сохранения результата в кэш для %s: %v", taskType, err)
	}

	return c.JSON(fiber.Map{
		"status": "success",
		"source": "python_worker",
		"data":   json.RawMessage(body),
	})
}
