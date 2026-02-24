CREATE TABLE IF NOT EXISTS tool_definitions (
    id            TEXT PRIMARY KEY,
    plugin_id     TEXT NOT NULL REFERENCES plugins(id) ON DELETE CASCADE,
    name          TEXT NOT NULL,
    description   TEXT NOT NULL DEFAULT '',
    input_schema  JSONB NOT NULL DEFAULT '{}',
    output_schema JSONB NOT NULL DEFAULT '{}',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX ON tool_definitions (plugin_id);
CREATE UNIQUE INDEX ON tool_definitions (plugin_id, name);
