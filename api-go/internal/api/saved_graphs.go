package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"strconv"
	"time"

	"algonode/internal/graph"
	"github.com/gofiber/fiber/v2"
)

func registerSavedGraphRoutes(app *fiber.App, db *sql.DB) {
	app.Get("/graphs", listSavedGraphs(db))
	app.Post("/graphs", createSavedGraph(db))
	app.Get("/graphs/:id", getSavedGraph(db))
	app.Delete("/graphs/:id", deleteSavedGraph(db))
}

func listSavedGraphs(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		rows, err := db.QueryContext(
			c.UserContext(),
			"SELECT id, name, created_at, updated_at FROM saved_graphs ORDER BY updated_at DESC, id DESC",
		)
		if err != nil {
			log.Printf("Ошибка чтения списка графов: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Не удалось загрузить список графов"})
		}
		defer rows.Close()

		graphs := make([]fiber.Map, 0)
		for rows.Next() {
			var id int64
			var name string
			var createdAt, updatedAt time.Time
			if err := rows.Scan(&id, &name, &createdAt, &updatedAt); err != nil {
				log.Printf("Ошибка чтения записи графа: %v", err)
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Не удалось загрузить список графов"})
			}
			graphs = append(graphs, fiber.Map{
				"id": id, "name": name, "created_at": createdAt, "updated_at": updatedAt,
			})
		}
		if err := rows.Err(); err != nil {
			log.Printf("Ошибка обхода списка графов: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Не удалось загрузить список графов"})
		}
		return c.JSON(fiber.Map{"graphs": graphs})
	}
}

func createSavedGraph(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req graph.SaveRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Неверный формат графа"})
		}
		if err := graph.ValidateSaveRequest(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}

		graphData, err := json.Marshal(fiber.Map{"edges": req.Edges})
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Не удалось обработать граф"})
		}
		graphGV := graph.ToDOT(req.Edges)
		var id int64
		var createdAt, updatedAt time.Time
		err = db.QueryRowContext(
			c.UserContext(),
			"INSERT INTO saved_graphs (name, graph_data, graph_gv) VALUES ($1, $2::jsonb, $3) RETURNING id, created_at, updated_at",
			req.Name,
			string(graphData),
			graphGV,
		).Scan(&id, &createdAt, &updatedAt)
		if err != nil {
			log.Printf("Ошибка сохранения графа в PostgreSQL: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Не удалось сохранить граф"})
		}
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"id": id, "name": req.Name, "graph": json.RawMessage(graphData),
			"graph_gv": graphGV, "created_at": createdAt, "updated_at": updatedAt,
		})
	}
}

func getSavedGraph(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := parseGraphID(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Некорректный идентификатор графа"})
		}
		var name, graphGV string
		var graphData []byte
		var createdAt, updatedAt time.Time
		err = db.QueryRowContext(
			c.UserContext(),
			"SELECT name, graph_data, graph_gv, created_at, updated_at FROM saved_graphs WHERE id = $1",
			id,
		).Scan(&name, &graphData, &graphGV, &createdAt, &updatedAt)
		if errors.Is(err, sql.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Граф не найден"})
		}
		if err != nil {
			log.Printf("Ошибка чтения графа %d: %v", id, err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Не удалось загрузить граф"})
		}
		return c.JSON(fiber.Map{
			"id": id, "name": name, "graph": json.RawMessage(graphData), "graph_gv": graphGV,
			"created_at": createdAt, "updated_at": updatedAt,
		})
	}
}

func deleteSavedGraph(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := parseGraphID(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Некорректный идентификатор графа"})
		}
		result, err := db.ExecContext(c.UserContext(), "DELETE FROM saved_graphs WHERE id = $1", id)
		if err != nil {
			log.Printf("Ошибка удаления графа %d: %v", id, err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Не удалось удалить граф"})
		}
		rowsAffected, err := result.RowsAffected()
		if err != nil {
			log.Printf("Ошибка проверки удаления графа %d: %v", id, err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Не удалось удалить граф"})
		}
		if rowsAffected == 0 {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Граф не найден"})
		}
		return c.SendStatus(fiber.StatusNoContent)
	}
}

func parseGraphID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 {
		return 0, errors.New("invalid graph id")
	}
	return id, nil
}
