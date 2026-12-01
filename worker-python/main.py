from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
import networkx as nx


app = FastAPI(title="AlgoNode Python Worker")


class GraphData(BaseModel):
    edges: list[tuple[str, str]]


class WeightedGraphData(BaseModel):
    edges: list[tuple[str, str, float]]
    source: str
    target: str


@app.get("/health")
def health():
    return {"status": "ok"}


@app.post("/api/v1/cycle")
def detect_cycle(data: GraphData):
    """Поиск цикла в ориентированном графе."""
    graph = nx.DiGraph(data.edges)
    try:
        cycle = nx.find_cycle(graph, orientation="original")
        return {"has_cycle": True, "cycle": cycle}
    except nx.NetworkXNoCycle:
        return {"has_cycle": False, "cycle": []}


@app.post("/api/v1/shortest-path")
def find_shortest_path(data: WeightedGraphData):
    """Поиск кратчайшего пути в ориентированном взвешенном графе."""
    if any(weight < 0 for _, _, weight in data.edges):
        raise HTTPException(status_code=422, detail="Для алгоритма Дейкстры веса должны быть неотрицательными")

    graph = nx.DiGraph()
    graph.add_weighted_edges_from(data.edges)
    if data.source not in graph or data.target not in graph:
        return {"found": False, "path": [], "distance": None}

    try:
        path = nx.shortest_path(graph, data.source, data.target, weight="weight", method="dijkstra")
    except nx.NetworkXNoPath:
        return {"found": False, "path": [], "distance": None}

    return {
        "found": True,
        "path": path,
        "distance": nx.path_weight(graph, path, weight="weight"),
    }


@app.post("/api/v1/bellman-ford")
def bellman_ford(data: WeightedGraphData):
    """Поиск кратчайшего пути с поддержкой отрицательных весов."""
    graph = nx.DiGraph()
    graph.add_weighted_edges_from(data.edges)
    if data.source not in graph or data.target not in graph:
        return {"found": False, "path": [], "distance": None, "negative_cycle": False}

    try:
        path = nx.bellman_ford_path(graph, data.source, data.target, weight="weight")
    except nx.NetworkXUnbounded:
        return {"found": False, "path": [], "distance": None, "negative_cycle": True}
    except nx.NetworkXNoPath:
        return {"found": False, "path": [], "distance": None, "negative_cycle": False}

    return {
        "found": True,
        "path": path,
        "distance": nx.path_weight(graph, path, weight="weight"),
        "negative_cycle": False,
    }


@app.post("/api/v1/topological-sort")
def topological_sort(data: GraphData):
    """Топологическая сортировка ориентированного ациклического графа."""
    graph = nx.DiGraph(data.edges)
    if not nx.is_directed_acyclic_graph(graph):
        return {"is_dag": False, "order": []}
    return {"is_dag": True, "order": list(nx.lexicographical_topological_sort(graph))}


@app.post("/api/v1/strongly-connected-components")
def strongly_connected_components(data: GraphData):
    """Поиск компонент сильной связности ориентированного графа."""
    graph = nx.DiGraph(data.edges)
    components = [sorted(component) for component in nx.strongly_connected_components(graph)]
    components.sort()
    return {"components": components}


def escape_latex_label(label: str) -> str:
    replacements = {
        "\\": r"\textbackslash{}",
        "&": r"\&",
        "%": r"\%",
        "$": r"\$",
        "#": r"\#",
        "_": r"\_",
        "{": r"\{",
        "}": r"\}",
        "~": r"\textasciitilde{}",
        "^": r"\textasciicircum{}",
    }
    return "".join(replacements.get(character, character) for character in label)


@app.post("/api/v1/tikz")
def generate_tikz(data: GraphData):
    """Генерация LaTeX/TikZ-кода для визуализации графа."""
    graph = nx.DiGraph(data.edges)
    nodes = list(graph.nodes())
    node_ids = {node: f"node{index}" for index, node in enumerate(nodes)}

    tikz_lines = [
        r"\begin{tikzpicture}[->, >=stealth, auto, node distance=2cm, thick, main node/.style={circle,draw,font=\sffamily\Large\bfseries}]"
    ]

    for i, node in enumerate(nodes):
        angle = 360 / len(nodes) * i
        label = escape_latex_label(node)
        tikz_lines.append(f"  \\node[main node] ({node_ids[node]}) at ({angle}:2) {{{label}}};")

    for source, target in graph.edges():
        tikz_lines.append(
            f"  \\path ({node_ids[source]}) edge node {{}} ({node_ids[target]});"
        )

    tikz_lines.append("\\end{tikzpicture}")

    return {"latex_code": "\n".join(tikz_lines)}