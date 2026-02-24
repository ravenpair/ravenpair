CREATE TABLE IF NOT EXISTS run_steps (
    id          TEXT PRIMARY KEY,
    run_id      TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    step_index  INT NOT NULL,
    agent_role  TEXT NOT NULL CHECK (agent_role IN ('huginn', 'muninn')),
    instruction TEXT NOT NULL DEFAULT '',
    result      TEXT NOT NULL DEFAULT '',
    tokens_used INT NOT NULL DEFAULT 0,
    duration_ms BIGINT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX ON run_steps (run_id);
CREATE INDEX ON run_steps (run_id, step_index);
