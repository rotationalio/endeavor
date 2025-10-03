-- Adds Business Aligned Objectives (BAO) to agents.
BEGIN;

CREATE TABLE IF NOT EXISTS business_aligned_objectives (
    id              BYTEA PRIMARY KEY,
    agent_id        BYTEA DEFAULT NULL REFERENCES agents(id) ON DELETE CASCADE,
    task_id         BYTEA DEFAULT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    objectives      VARCHAR(512) NOT NULL,
    status          VARCHAR(16) NOT NULL,
    kpis            JSONB DEFAULT NULL,
    end_users       TEXT[] DEFAULT NULL,
    sponsor         JSONB DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE agents
    ADD COLUMN bao_id BYTEA DEFAULT NULL REFERENCES business_aligned_objectives(id) ON DELETE SET NULL;

COMMIT;