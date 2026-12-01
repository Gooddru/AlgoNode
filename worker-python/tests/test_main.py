import unittest

from fastapi import HTTPException

from main import (
    GraphData,
    WeightedGraphData,
    bellman_ford,
    detect_cycle,
    find_shortest_path,
    generate_tikz,
    strongly_connected_components,
    topological_sort,
)


class GraphEndpointTests(unittest.TestCase):
    def test_detect_cycle_returns_cycle_for_cyclic_graph(self):
        result = detect_cycle(GraphData(edges=[("A", "B"), ("B", "C"), ("C", "A")]))

        self.assertTrue(result["has_cycle"])
        self.assertEqual(len(result["cycle"]), 3)

    def test_detect_cycle_returns_empty_result_for_acyclic_graph(self):
        result = detect_cycle(GraphData(edges=[("A", "B"), ("B", "C")]))

        self.assertFalse(result["has_cycle"])
        self.assertEqual(result["cycle"], [])

    def test_shortest_path_uses_weights_to_choose_route(self):
        result = find_shortest_path(WeightedGraphData(
            edges=[("A", "B", 2), ("B", "D", 3), ("A", "D", 9)],
            source="A",
            target="D",
        ))

        self.assertEqual(result, {"found": True, "path": ["A", "B", "D"], "distance": 5})

    def test_shortest_path_returns_not_found_when_target_is_unreachable(self):
        result = find_shortest_path(WeightedGraphData(
            edges=[("A", "B", 2), ("C", "D", 1)],
            source="A",
            target="D",
        ))

        self.assertEqual(result, {"found": False, "path": [], "distance": None})

    def test_shortest_path_rejects_negative_weights(self):
        with self.assertRaises(HTTPException):
            find_shortest_path(WeightedGraphData(
                edges=[("A", "B", -1)],
                source="A",
                target="B",
            ))

    def test_bellman_ford_finds_shortest_path_with_negative_weights(self):
        result = bellman_ford(WeightedGraphData(
            edges=[("1", "2", 4), ("1", "3", 5), ("3", "2", -3), ("2", "4", 2)],
            source="1",
            target="4",
        ))

        self.assertEqual(result, {
            "found": True,
            "path": ["1", "3", "2", "4"],
            "distance": 4,
            "negative_cycle": False,
        })

    def test_bellman_ford_reports_reachable_negative_cycle(self):
        result = bellman_ford(WeightedGraphData(
            edges=[("1", "2", 1), ("2", "3", -2), ("3", "2", -2), ("3", "4", 1)],
            source="1",
            target="4",
        ))

        self.assertTrue(result["negative_cycle"])
        self.assertFalse(result["found"])

    def test_bellman_ford_reports_unreachable_target(self):
        result = bellman_ford(WeightedGraphData(
            edges=[("1", "2", -1), ("3", "4", 2)],
            source="1",
            target="4",
        ))

        self.assertEqual(result, {
            "found": False,
            "path": [],
            "distance": None,
            "negative_cycle": False,
        })

    def test_topological_sort_returns_order_for_dag(self):
        result = topological_sort(GraphData(edges=[("A", "C"), ("B", "C")]))
        positions = {node: index for index, node in enumerate(result["order"])}

        self.assertTrue(result["is_dag"])
        self.assertLess(positions["A"], positions["C"])
        self.assertLess(positions["B"], positions["C"])

    def test_strongly_connected_components_returns_sorted_components(self):
        result = strongly_connected_components(
            GraphData(edges=[
                ("1", "2"), ("2", "1"), ("2", "3"),
                ("3", "4"), ("4", "3"), ("5", "5"),
            ])
        )

        self.assertEqual(result, {"components": [["1", "2"], ["3", "4"], ["5"]]})

    def test_topological_sort_rejects_cyclic_graph(self):
        result = topological_sort(GraphData(edges=[("A", "B"), ("B", "A")]))

        self.assertEqual(result, {"is_dag": False, "order": []})

    def test_tikz_uses_safe_identifiers_and_escapes_labels(self):
        result = generate_tikz(GraphData(edges=[("A_1", "B #2")]))
        latex = result["latex_code"]

        self.assertIn(r"\node[main node] (node0)", latex)
        self.assertIn(r"{A\_1}", latex)
        self.assertIn(r"{B \#2}", latex)
        self.assertIn(r"\path (node0) edge node {} (node1);", latex)


if __name__ == "__main__":
    unittest.main()
