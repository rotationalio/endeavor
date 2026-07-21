-- Add provider_id column to model_governance_policies table.
ALTER TABLE model_governance_policies ADD COLUMN provider_id UUID DEFAULT NULL;

-- Add foreign key constraint to provider_id column.
ALTER TABLE model_governance_policies ADD CONSTRAINT fk_model_governance_policies_provider FOREIGN KEY (provider_id) REFERENCES providers(id);