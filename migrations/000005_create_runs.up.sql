CREATE TABLE IF NOT EXISTS runs (
    id           TEXT PRIMARY KEY,
    task_id      TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    huginn_id    TEXT NOT NULL REFERENCES agents(id),
    muninn_id    TEXT NOT NULL REFERENCES agents(id),
    status       TEXT NOT NULL DEFAULT 'started'
                   CHECK (status IN ('started','running','completed','failed')),
    started_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX ON runs (task_id);
CREATE INDEX ON runs (status);
