CREATE TABLE IF NOT EXISTS graph_cache (
    id SERIAL PRIMARY KEY,
    task_type VARCHAR(50) NOT NULL,
    graph_payload JSONB NOT NULL,
    result JSONB NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS graph_cache_task_payload_idx
    ON graph_cache (task_type, graph_payload);

CREATE TABLE IF NOT EXISTS saved_graphs (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(120) NOT NULL,
    graph_data JSONB NOT NULL,
    graph_gv TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS saved_graphs_updated_at_idx
    ON saved_graphs (updated_at DESC);