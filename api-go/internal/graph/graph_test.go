package graph

import (
	"strings"
	"testing"
)

func TestToDOTQuotesLabelsAndWeights(t *testing.T) {
	got := ToDOT([]Edge{{Source: `A"B`, Target: `C\D`, Weight: 2.5}})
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
	req := SaveRequest{
		Name:  "  Routes  ",
		Edges: []Edge{{Source: " A ", Target: " B ", Weight: 3}},
	}
	if err := ValidateSaveRequest(&req); err != nil {
		t.Fatalf("ValidateSaveRequest() error = %v", err)
	}
	if req.Name != "Routes" || req.Edges[0].Source != "A" || req.Edges[0].Target != "B" {
		t.Fatalf("ValidateSaveRequest() did not normalize input: %#v", req)
	}
}

func TestValidateSaveRequestRejectsDuplicateEdges(t *testing.T) {
	req := SaveRequest{
		Name: "Routes",
		Edges: []Edge{
			{Source: "A", Target: "B", Weight: 2},
			{Source: "A", Target: "B", Weight: 5},
		},
	}
	err := ValidateSaveRequest(&req)
	if err == nil || !strings.Contains(err.Error(), "указано несколько раз") {
		t.Fatalf("ValidateSaveRequest() error = %v, want duplicate-edge error", err)
	}
}
