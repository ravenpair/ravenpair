CREATE TABLE IF NOT EXISTS knowledge_sources (
    id               TEXT PRIMARY KEY,
    workspace_id     TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name             TEXT NOT NULL,
    source_type      TEXT NOT NULL CHECK (source_type IN ('file', 'url', 'text')),
    uri              TEXT NOT NULL DEFAULT '',
    ingestion_status TEXT NOT NULL DEFAULT 'pending'
                       CHECK (ingestion_status IN ('pending','processing','completed','failed')),
    error_msg        TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX ON knowledge_sources (workspace_id);
CREATE INDEX ON knowledge_sources (ingestion_status);
