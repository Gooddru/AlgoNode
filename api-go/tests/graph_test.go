package tests

import (
	"strings"
	"testing"

	"algonode/internal/graph"
)

func TestToDOTQuotesLabelsAndWeights(t *testing.T) {
	got := graph.ToDOT([]graph.Edge{{Source: `A"B`, Target: `C\D`, Weight: 2.5}})
	want := "digraph AlgoNode {\n" +
		"  graph [rankdir=LR];\n" +
		"  node [shape=circle];\n" +
		`  "A\"B" -> "C\\D" [label="2.5"];` + "\n" +
		"}\n"
	if got != want {
		t.Fatalf("ToDOT() = %q, want %q", got, want)
	}
}

func TestValidateSaveRequestNormalizesFields(t *testing.T) {
	req := graph.SaveRequest{
		Name:  "  Routes  ",
		Edges: []graph.Edge{{Source: " 01 ", Target: " 02 ", Weight: 3}},
	}
	if err := graph.ValidateSaveRequest(&req); err != nil {
		t.Fatalf("ValidateSaveRequest() error = %v", err)
	}
	if req.Name != "Routes" || req.Edges[0].Source != "1" || req.Edges[0].Target != "2" {
		t.Fatalf("ValidateSaveRequest() did not normalize input: %#v", req)
	}
}

func TestValidateSaveRequestRejectsDuplicateEdges(t *testing.T) {
	req := graph.SaveRequest{
		Name: "Routes",
		Edges: []graph.Edge{
			{Source: "01", Target: "2", Weight: 2},
			{Source: "1", Target: "02", Weight: 5},
		},
	}
	err := graph.ValidateSaveRequest(&req)
	if err == nil || !strings.Contains(err.Error(), "указано несколько раз") {
		t.Fatalf("ValidateSaveRequest() error = %v, want duplicate-edge error", err)
	}
}

func TestValidateSaveRequestRejectsNamedVertices(t *testing.T) {
	req := graph.SaveRequest{
		Name:  "Routes",
		Edges: []graph.Edge{{Source: "North", Target: "2", Weight: 3}},
	}
	if err := graph.ValidateSaveRequest(&req); err == nil {
		t.Fatal("ValidateSaveRequest() accepted a non-numeric vertex")
	}
}
