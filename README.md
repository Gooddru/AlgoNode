# AlgoNode

AlgoNode — учебный микросервис для анализа ориентированных графов. Проект объединяет:

- API-шлюз на Go и Fiber;
- алгоритмический воркер на Python, FastAPI и NetworkX;
- PostgreSQL для кэширования результатов.

API принимает список ребер, проверяет PostgreSQL-кэш и при необходимости передает задачу Python-сервису.

## Возможности

- поиск циклов в ориентированном графе;
- поиск кратчайшего пути во взвешенном графе алгоритмом Дейкстры;
- топологическая сортировка ориентированного ациклического графа;
- генерация LaTeX/TikZ-кода для визуализации графа;
- тёмный веб-интерфейс для ввода и визуализации взвешенных графов;
- сохранение именованных графов в PostgreSQL, включая Graphviz DOT (`.gv`);
- импорт и экспорт файлов Graphviz DOT;
- кэширование результатов анализа по типу задачи и содержимому графа.

## Архитектура

```text
Клиент
  |
  | POST /solve/*
  | GET/POST /graphs
  v
Go API Gateway :8085
  |
  +--> PostgreSQL :5432
  |      поиск/сохранение graph_cache
  |
  +--> Python Worker :8000
         POST /api/v1/cycle
         POST /api/v1/shortest-path
         POST /api/v1/topological-sort
         POST /api/v1/tikz
```

Компоненты внутри Docker Compose используют внутренние адреса:

- Go API: `go-api:8080`;
- Python воркер: `python-worker:8000`;
- PostgreSQL: `db:5432`.

На локальной машине доступны порты `8085`, `8000` и `5432` (сервисы привязаны к `127.0.0.1`).

## Быстрый запуск

Требования:

- Docker;
- Docker Compose.

Сборка и запуск всех сервисов:

```bash
docker compose up --build
```

Для запуска в фоновом режиме:

```bash
docker compose up --build -d
```

Остановить сервисы:

```bash
docker compose down
```

Остановить сервисы и удалить данные PostgreSQL:

```bash
docker compose down -v
```

После запуска веб-интерфейс и API доступны по адресу `http://localhost:8085`. Добавляйте рёбра в таблицу, указывая исходную вершину, конечную вершину и вес, выберите алгоритм и запустите его. Дейкстра ищет кратчайший путь с неотрицательными весами, Беллман—Форд также поддерживает отрицательные веса и обнаруживает отрицательные циклы, а компонентный анализ находит компоненты сильной связности. Топологическая сортировка доступна для графов без циклов.

В интерфейсе вершины нумеруются положительными целыми числами, а в таблице задаются только номера начальной и конечной вершин и вес ребра. Библиотека сохраняет имя, рёбра и Graphviz DOT в PostgreSQL; граф можно открыть или удалить. Файл `.gv` можно импортировать и экспортировать отдельно. При импорте старого графа с текстовыми метками интерфейс перенумеровывает вершины в порядке появления. Файлы используют ориентированный синтаксис Graphviz DOT:

```text
digraph AlgoNode {
  graph [rankdir=LR];
  node [shape=circle];
  "1" -> "2" [label="4"];
  "2" -> "3" [label="2"];
}
```

Импорт принимает DOT-файлы в формате, создаваемом AlgoNode: объявления графа и узлов, затем рёбра с весами в атрибуте `label`.

Интерактивная документация Python воркера доступна по адресу `http://localhost:8000/docs`.

## REST API

### Поиск циклов

Основная точка входа Go API:

```http
POST /solve/cycle
Content-Type: application/json
```

Пример запроса:

```bash
curl -X POST http://localhost:8085/solve/cycle \
  -H "Content-Type: application/json" \
  -d '{
    "edges": [
      ["A", "B"],
      ["B", "C"],
      ["C", "A"]
    ]
  }'
```

Пример ответа воркера при наличии цикла:

```json
{
  "status": "success",
  "source": "python_worker",
  "data": {
    "has_cycle": true,
    "cycle": [
      ["A", "B", "forward"],
      ["B", "C", "forward"],
      ["C", "A", "forward"]
    ]
  }
}
```

Повторный запрос для того же графа может вернуть кэшированный ответ:

```json
{
  "status": "success",
  "source": "database_cache",
  "data": {
    "has_cycle": true,
    "cycle": [
      ["A", "B", "forward"],
      ["B", "C", "forward"],
      ["C", "A", "forward"]
    ]
  }
}
```

Граф без циклов:

```bash
curl -X POST http://localhost:8085/solve/cycle \
  -H "Content-Type: application/json" \
  -d '{"edges": [["A", "B"], ["B", "C"]]}'
```

### Кратчайший путь

Алгоритм Дейкстры учитывает веса рёбер. Все веса должны быть неотрицательными.

```bash
curl -X POST http://localhost:8085/solve/shortest-path \
  -H "Content-Type: application/json" \
  -d '{
    "edges": [["A", "B", 2], ["B", "D", 3], ["A", "D", 9]],
    "source": "A",
    "target": "D"
  }'
```

Для этого графа кратчайший путь — `A → B → D` с общей длиной `5`. Если пути нет, ответ содержит `"found": false`.

### Кратчайший путь с отрицательными весами

Алгоритм Беллмана—Форда поддерживает отрицательные веса. Если из начальной вершины достижим отрицательный цикл, ответ содержит `"negative_cycle": true`.

```bash
curl -X POST http://localhost:8085/solve/bellman-ford \
  -H "Content-Type: application/json" \
  -d '{
    "edges": [["1", "2", 4], ["1", "3", 5], ["3", "2", -3], ["2", "4", 2]],
    "source": "1",
    "target": "4"
  }'
```

### Топологическая сортировка

```bash
curl -X POST http://localhost:8085/solve/topological-sort \
  -H "Content-Type: application/json" \
  -d '{"edges": [["A", "C"], ["B", "C"]]}'
```

Для графа с циклом ответ содержит `"is_dag": false` и пустой список `order`.

### Компоненты сильной связности

Группирует вершины ориентированного графа, внутри каждой группы все вершины достижимы друг из друга.

```bash
curl -X POST http://localhost:8085/solve/strongly-connected-components \
  -H "Content-Type: application/json" \
  -d '{"edges": [["1", "2"], ["2", "1"], ["2", "3"], ["3", "4"], ["4", "3"]]}'
```

### Сохранённые графы

Создание графа сохраняет структурированные рёбра и Graphviz DOT в PostgreSQL:

```bash
curl -X POST http://localhost:8085/graphs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Маршруты",
    "edges": [
      {"source": "1", "target": "2", "weight": 4},
      {"source": "2", "target": "3", "weight": 2}
    ]
  }'
```

- `GET /graphs` — список сохранённых графов;
- `GET /graphs/{id}` — рёбра и поле `graph_gv` с DOT-текстом;
- `DELETE /graphs/{id}` — удалить сохранённый граф.

### Поиск циклов напрямую в воркере

```bash
curl -X POST http://localhost:8000/api/v1/cycle \
  -H "Content-Type: application/json" \
  -d '{"edges": [["A", "B"], ["B", "C"], ["C", "A"]]}'
```

### Генерация TikZ-кода

```bash
curl -X POST http://localhost:8000/api/v1/tikz \
  -H "Content-Type: application/json" \
  -d '{"edges": [["A", "B"], ["B", "C"], ["C", "A"]]}'
```

Ответ содержит поле `latex_code`. Идентификаторы узлов в TikZ создаются отдельно от их подписей, а специальные символы подписей экранируются. Сгенерированный фрагмент можно вставить в документ LaTeX с поддержкой библиотеки TikZ.

### Проверка состояния

Оба сервиса предоставляют `GET /health`. Go API возвращает HTTP 503, если не удается подключиться к PostgreSQL.

```bash
curl http://localhost:8085/health
curl http://localhost:8000/health
```

## Переменные окружения

Go API получает настройки из переменных окружения:

| Переменная | Значение в Docker Compose | Назначение |
| --- | --- | --- |
| `DATABASE_URL` | `postgres://admin:password@db:5432/algonode?sslmode=disable` | подключение к PostgreSQL |
| `PYTHON_WORKER_URL` | `http://python-worker:8000` | адрес Python воркера |

Docker Compose также читает переменные `POSTGRES_USER`, `POSTGRES_PASSWORD` и `POSTGRES_DB` из окружения или файла `.env`. Если значения не заданы, используются показанные выше локальные значения по умолчанию.

При локальном запуске вне Docker используются значения по умолчанию:

```text
DATABASE_URL=postgres://admin:password@localhost:5432/algonode?sslmode=disable
PYTHON_WORKER_URL=http://localhost:8000
```

Для Docker Compose учетные данные PostgreSQL заданы в `Docker-compose.yml`:

- база данных: `algonode`;
- пользователь: `admin`;
- пароль: `password`.

Не используйте эти учетные данные в рабочем окружении без замены на секреты.

## Локальная разработка

### Python воркер

Требуется Python 3.11:

```bash
cd worker-python
python -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
uvicorn main:app --reload --host 0.0.0.0 --port 8000
```

### Go API

Требуется Go 1.21 и запущенный PostgreSQL.

```bash
cd api-go
go mod tidy
go run main.go
```

API запустится на порту `8080`. Можно переопределить адрес воркера и PostgreSQL:

```bash
PYTHON_WORKER_URL=http://localhost:8000 \
DATABASE_URL='postgres://admin:password@localhost:5432/algonode?sslmode=disable' \
go run main.go
```

### Тесты

Go API:

```bash
cd api-go
go test ./...
```

Python воркер (после установки `worker-python/requirements.txt`):

```bash
cd worker-python
python -m unittest discover -s tests -t . -v
```

## Структура проекта

```text
.
├── api-go/
│   ├── Dockerfile
│   ├── go.mod
│   ├── go.sum
│   ├── main.go
│   ├── internal/
│   │   ├── api/
│   │   │   ├── analysis.go
│   │   │   ├── saved_graphs.go
│   │   │   └── server.go
│   │   ├── graph/
│   │   │   ├── graph.go
│   │   └── storage/
│   │       └── postgres.go
│   ├── tests/
│   │   ├── graph_test.go
│   │   └── saved_graphs_test.go
│   └── web/
│       └── index.html
├── worker-python/
│   ├── Dockerfile
│   ├── requirements.txt
│   ├── main.py
│   └── tests/
│       ├── __init__.py
│       └── test_main.py
├── db/
│   └── init.sql
├── Docker-compose.yml
└── README.md
```

## Схема кэша

При первом запуске PostgreSQL выполняет `db/init.sql` и создает таблицу `graph_cache`:

| Поле | Тип | Назначение |
| --- | --- | --- |
| `id` | `SERIAL` | первичный ключ |
| `task_type` | `VARCHAR(50)` | тип задачи |
| `graph_payload` | `JSONB` | исходный запрос |
| `result` | `JSONB` | сохраненный ответ |
| `created_at` | `TIMESTAMP` | время создания записи |

Таблица `saved_graphs` создаётся при запуске API (и также описана в `db/init.sql`). Она хранит имя графа, структуру рёбер в `JSONB`, Graphviz DOT в `TEXT`, а также время создания и обновления.
