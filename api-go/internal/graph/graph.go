package graph

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Edge struct {
	Source string  `json:"source"`
	Target string  `json:"target"`
	Weight float64 `json:"weight"`
}

type SaveRequest struct {
	Name  string `json:"name"`
	Edges []Edge `json:"edges"`
}

func ValidateSaveRequest(req *SaveRequest) error {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(req.Name) > 120 {
		return fmt.Errorf("имя графа должно содержать от 1 до 120 символов")
	}
	if len(req.Edges) == 0 {
		return fmt.Errorf("граф должен содержать хотя бы одно ребро")
	}

	seen := make(map[string]struct{}, len(req.Edges))
	for i := range req.Edges {
		edge := &req.Edges[i]
		edge.Source = strings.TrimSpace(edge.Source)
		edge.Target = strings.TrimSpace(edge.Target)
		if edge.Source == "" || edge.Target == "" || len(edge.Source) > 100 || len(edge.Target) > 100 {
			return fmt.Errorf("вершины ребра %d должны содержать от 1 до 100 символов", i+1)
		}
		source, err := normalizeVertexNumber(edge.Source)
		if err != nil {
			return fmt.Errorf("вершина-источник ребра %d должна быть положительным целым номером", i+1)
		}
		target, err := normalizeVertexNumber(edge.Target)
		if err != nil {
			return fmt.Errorf("вершина-назначение ребра %d должна быть положительным целым номером", i+1)
		}
		edge.Source = source
		edge.Target = target
		if math.IsNaN(edge.Weight) || math.IsInf(edge.Weight, 0) {
			return fmt.Errorf("вес ребра %d должен быть конечным числом", i+1)
		}
		key := edge.Source + "\x00" + edge.Target
		if _, exists := seen[key]; exists {
			return fmt.Errorf("ребро %s → %s указано несколько раз", edge.Source, edge.Target)
		}
		seen[key] = struct{}{}
	}
	return nil
}

func normalizeVertexNumber(value string) (string, error) {
	for _, digit := range value {
		if digit < '0' || digit > '9' {
			return "", fmt.Errorf("vertex number must contain digits only")
		}
	}
	number, err := strconv.ParseUint(value, 10, 64)
	if err != nil || number == 0 {
		return "", fmt.Errorf("vertex number must be positive")
	}
	return strconv.FormatUint(number, 10), nil
}

func ToDOT(edges []Edge) string {
	var dot strings.Builder
	dot.WriteString("digraph AlgoNode {\n  graph [rankdir=LR];\n  node [shape=circle];\n")
	for _, edge := range edges {
		weight := strconv.FormatFloat(edge.Weight, 'g', -1, 64)
		fmt.Fprintf(
			&dot,
			"  %s -> %s [label=%s];\n",
			quoteDOT(edge.Source),
			quoteDOT(edge.Target),
			quoteDOT(weight),
		)
	}
	dot.WriteString("}\n")
	return dot.String()
}

func quoteDOT(value string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(value) + `"`
}
