#!/bin/bash

export PGPASSWORD=theeaglefliesatdawn
export PGUSER=rotational
export PGHOST=localhost
export PGPORT=6543
export PGDATABASE=endeavor

# Drop not null constraints and add default as null to experiments table
psql -c "ALTER TABLE experiments ALTER COLUMN model_id DROP NOT NULL"
psql -c "ALTER TABLE experiments ALTER COLUMN input_type DROP NOT NULL"
psql -c "ALTER TABLE experiments ALTER COLUMN input_modality DROP NOT NULL"
psql -c "ALTER TABLE experiments ALTER COLUMN output_type DROP NOT NULL"
psql -c "ALTER TABLE experiments ALTER COLUMN output_modality DROP NOT NULL"

psql -c "ALTER TABLE experiments ALTER COLUMN model_id SET DEFAULT NULL"
psql -c "ALTER TABLE experiments ALTER COLUMN input_type SET DEFAULT NULL"
psql -c "ALTER TABLE experiments ALTER COLUMN input_modality SET DEFAULT NULL"
psql -c "ALTER TABLE experiments ALTER COLUMN output_type SET DEFAULT NULL"
psql -c "ALTER TABLE experiments ALTER COLUMN output_modality SET DEFAULT NULL"

# Add status column to provider_credentials table
psql -c "ALTER TABLE provider_credentials ADD COLUMN IF NOT EXISTS status enumify NOT NULL DEFAULT 'unknown'"
