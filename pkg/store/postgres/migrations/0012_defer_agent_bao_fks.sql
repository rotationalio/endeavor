-- The agents ↔ business_aligned_objectives relationship is cyclic (agents.bao_id → bao,
-- bao.agent_id → agents). Backup restore inserts in [models.Registry] order, which cannot
-- put both tables before the other, so these two constraints are DEFERRABLE so
-- SET CONSTRAINTS ALL DEFERRED (see Restorer.Run) can commit after both are loaded.
BEGIN;

ALTER TABLE agents_v1
    ALTER CONSTRAINT fk_agents_bao DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE business_aligned_objectives_v1
    ALTER CONSTRAINT fk_bao_agent DEFERRABLE INITIALLY IMMEDIATE;

COMMIT;
