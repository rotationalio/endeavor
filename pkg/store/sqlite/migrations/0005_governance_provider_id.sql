-- Add provider_id column to model_governance_policies table.
ALTER TABLE model_governance_policies ADD COLUMN provider_id BLOB DEFAULT NULL;