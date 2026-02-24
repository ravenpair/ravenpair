CREATE TABLE IF NOT EXISTS agents (
    id            TEXT PRIMARY KEY,
    workspace_id  TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    role          TEXT NOT NULL CHECK (role IN ('huginn', 'muninn')),
    name          TEXT NOT NULL,
    model_id      TEXT NOT NULL,
    system_prompt TEXT NOT NULL DEFAULT '',
    config        JSONB NOT NULL DEFAULT '{}',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX ON agents (workspace_id);
CREATE UNIQUE INDEX ON agents (workspace_id, role);
