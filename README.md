# AlgoNode

AlgoNode — учебный микросервис для анализа ориентированных графов. Проект объединяет:

- API-шлюз на Go и Fiber;
- алгоритмический воркер на Python, FastAPI и NetworkX;
- PostgreSQL для кэширования результатов.

API принимает список ребер, проверяет PostgreSQL-кэш и при необходимости передает задачу Python-сервису.

## Возможности

- поиск циклов в ориентированном графе;
- генерация LaTeX/TikZ-кода для визуализации графа;
- кэширование результатов анализа по типу задачи и содержимому графа.

## Архитектура

```text
Клиент
  |
  | POST /solve/cycle
  v
Go API Gateway :8085
  |
  +--> PostgreSQL :5432
  |      поиск/сохранение graph_cache
  |
  +--> Python Worker :8000
         POST /api/v1/cycle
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

После запуска API доступен по адресу `http://localhost:8085`.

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
python -m unittest discover -s worker-python -v
```

## Структура проекта

```text
.
├── api-go/
│   ├── Dockerfile
│   ├── go.mod
│   ├── go.sum
│   └── main.go
├── worker-python/
│   ├── Dockerfile
│   ├── requirements.txt
│   ├── main.py
│   └── test_main.py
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
