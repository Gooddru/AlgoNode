CREATE TABLE IF NOT EXISTS graph_cache (
    id SERIAL PRIMARY KEY,
    task_type VARCHAR(50) NOT NULL,
    graph_payload JSONB NOT NULL,
    result JSONB NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS graph_cache_task_payload_idx
    ON graph_cache (task_type, graph_payload);