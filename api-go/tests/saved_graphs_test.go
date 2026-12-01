package tests

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"algonode/internal/api"
	"algonode/internal/graph"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gofiber/fiber/v2"
)

func newSavedGraphTestApp(t *testing.T) (*fiber.App, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet SQL expectations: %v", err)
		}
	})
	return api.New(db, "", []byte("<html></html>")), mock
}

func performGraphRequest(t *testing.T, app *fiber.App, method, path string, body any) (int, []byte) {
	t.Helper()
	var requestBody io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}
		requestBody = strings.NewReader(string(encoded))
	}
	request := httptest.NewRequest(method, path, requestBody)
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("reading response body: %v", err)
	}
	return response.StatusCode, content
}

func TestListSavedGraphs(t *testing.T) {
	app, mock := newSavedGraphTestApp(t)
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	query := "SELECT id, name, created_at, updated_at FROM saved_graphs ORDER BY updated_at DESC, id DESC"
	mock.ExpectQuery(regexp.QuoteMeta(query)).WillReturnRows(
		sqlmock.NewRows([]string{"id", "name", "created_at", "updated_at"}).
			AddRow(7, "Routes", now, now),
	)

	status, content := performGraphRequest(t, app, http.MethodGet, "/graphs", nil)
	if status != http.StatusOK {
		t.Fatalf("GET /graphs status = %d, want %d: %s", status, http.StatusOK, content)
	}
	var response struct {
		Graphs []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"graphs"`
	}
	if err := json.Unmarshal(content, &response); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if len(response.Graphs) != 1 || response.Graphs[0].ID != 7 || response.Graphs[0].Name != "Routes" {
		t.Fatalf("GET /graphs response = %#v", response.Graphs)
	}
}

func TestCreateSavedGraphPersistsGraphvizAndEdges(t *testing.T) {
	app, mock := newSavedGraphTestApp(t)
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	edges := []graph.Edge{{Source: "1", Target: "2", Weight: 3}}
	graphGV := graph.ToDOT(edges)
	query := "INSERT INTO saved_graphs (name, graph_data, graph_gv) VALUES ($1, $2::jsonb, $3) RETURNING id, created_at, updated_at"
	mock.ExpectQuery(regexp.QuoteMeta(query)).
		WithArgs("Routes", sqlmock.AnyArg(), graphGV).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(12, now, now))

	status, content := performGraphRequest(t, app, http.MethodPost, "/graphs", graph.SaveRequest{
		Name:  " Routes ",
		Edges: edges,
	})
	if status != http.StatusCreated {
		t.Fatalf("POST /graphs status = %d, want %d: %s", status, http.StatusCreated, content)
	}
	var response struct {
		ID    int64  `json:"id"`
		Name  string `json:"name"`
		Graph struct {
			Edges []graph.Edge `json:"edges"`
		} `json:"graph"`
		GraphGV string `json:"graph_gv"`
	}
	if err := json.Unmarshal(content, &response); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if response.ID != 12 || response.Name != "Routes" || response.GraphGV != graphGV {
		t.Fatalf("POST /graphs response = %#v", response)
	}
	if len(response.Graph.Edges) != 1 || response.Graph.Edges[0].Weight != 3 {
		t.Fatalf("POST /graphs returned edges = %#v", response.Graph.Edges)
	}
}

func TestCreateSavedGraphRejectsInvalidEdgesBeforeDatabaseWrite(t *testing.T) {
	app, _ := newSavedGraphTestApp(t)
	status, content := performGraphRequest(t, app, http.MethodPost, "/graphs", graph.SaveRequest{
		Name: "Routes",
		Edges: []graph.Edge{
			{Source: "1", Target: "2", Weight: 3},
			{Source: "1", Target: "2", Weight: 4},
		},
	})
	if status != http.StatusBadRequest {
		t.Fatalf("POST /graphs status = %d, want %d: %s", status, http.StatusBadRequest, content)
	}
}

func TestGetSavedGraphReturnsStoredDOT(t *testing.T) {
	app, mock := newSavedGraphTestApp(t)
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	graphData := []byte(`{"edges":[{"source":"1","target":"2","weight":2}]}`)
	graphGV := graph.ToDOT([]graph.Edge{{Source: "1", Target: "2", Weight: 2}})
	query := "SELECT name, graph_data, graph_gv, created_at, updated_at FROM saved_graphs WHERE id = $1"
	mock.ExpectQuery(regexp.QuoteMeta(query)).WithArgs(int64(12)).WillReturnRows(
		sqlmock.NewRows([]string{"name", "graph_data", "graph_gv", "created_at", "updated_at"}).
			AddRow("Routes", graphData, graphGV, now, now),
	)

	status, content := performGraphRequest(t, app, http.MethodGet, "/graphs/12", nil)
	if status != http.StatusOK {
		t.Fatalf("GET /graphs/12 status = %d, want %d: %s", status, http.StatusOK, content)
	}
	var response struct {
		Name    string          `json:"name"`
		Graph   json.RawMessage `json:"graph"`
		GraphGV string          `json:"graph_gv"`
	}
	if err := json.Unmarshal(content, &response); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if response.Name != "Routes" || response.GraphGV != graphGV || string(response.Graph) != string(graphData) {
		t.Fatalf("GET /graphs/12 response = %#v", response)
	}
}

func TestGetSavedGraphNotFound(t *testing.T) {
	app, mock := newSavedGraphTestApp(t)
	query := "SELECT name, graph_data, graph_gv, created_at, updated_at FROM saved_graphs WHERE id = $1"
	mock.ExpectQuery(regexp.QuoteMeta(query)).WithArgs(int64(404)).WillReturnRows(
		sqlmock.NewRows([]string{"name", "graph_data", "graph_gv", "created_at", "updated_at"}),
	)

	status, _ := performGraphRequest(t, app, http.MethodGet, "/graphs/404", nil)
	if status != http.StatusNotFound {
		t.Fatalf("GET /graphs/404 status = %d, want %d", status, http.StatusNotFound)
	}
}

func TestDeleteSavedGraph(t *testing.T) {
	app, mock := newSavedGraphTestApp(t)
	query := "DELETE FROM saved_graphs WHERE id = $1"
	mock.ExpectExec(regexp.QuoteMeta(query)).WithArgs(int64(12)).WillReturnResult(sqlmock.NewResult(0, 1))

	status, content := performGraphRequest(t, app, http.MethodDelete, "/graphs/12", nil)
	if status != http.StatusNoContent || len(content) != 0 {
		t.Fatalf("DELETE /graphs/12 = (%d, %q), want (%d, empty)", status, content, http.StatusNoContent)
	}
}

func TestDeleteSavedGraphNotFound(t *testing.T) {
	app, mock := newSavedGraphTestApp(t)
	query := "DELETE FROM saved_graphs WHERE id = $1"
	mock.ExpectExec(regexp.QuoteMeta(query)).WithArgs(int64(404)).WillReturnResult(sqlmock.NewResult(0, 0))

	status, _ := performGraphRequest(t, app, http.MethodDelete, "/graphs/404", nil)
	if status != http.StatusNotFound {
		t.Fatalf("DELETE /graphs/404 status = %d, want %d", status, http.StatusNotFound)
	}
}
