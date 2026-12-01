from fastapi import FastAPI
from pydantic import BaseModel
import networkx as nx


app = FastAPI(title="AlgoNode Python Worker")


class GraphData(BaseModel):
    edges: list[tuple[str, str]]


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