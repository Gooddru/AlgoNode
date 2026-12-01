import unittest

from main import GraphData, detect_cycle, generate_tikz


class GraphEndpointTests(unittest.TestCase):
    def test_detect_cycle_returns_cycle_for_cyclic_graph(self):
        result = detect_cycle(GraphData(edges=[("A", "B"), ("B", "C"), ("C", "A")]))

        self.assertTrue(result["has_cycle"])
        self.assertEqual(len(result["cycle"]), 3)

    def test_detect_cycle_returns_empty_result_for_acyclic_graph(self):
        result = detect_cycle(GraphData(edges=[("A", "B"), ("B", "C")]))

        self.assertFalse(result["has_cycle"])
        self.assertEqual(result["cycle"], [])

    def test_tikz_uses_safe_identifiers_and_escapes_labels(self):
        result = generate_tikz(GraphData(edges=[("A_1", "B #2")]))
        latex = result["latex_code"]

        self.assertIn(r"\node[main node] (node0)", latex)
        self.assertIn(r"{A\_1}", latex)
        self.assertIn(r"{B \#2}", latex)
        self.assertIn(r"\path (node0) edge node {} (node1);", latex)


if __name__ == "__main__":
    unittest.main()
