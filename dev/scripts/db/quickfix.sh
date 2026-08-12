#!/bin/bash

export PGPASSWORD=theeaglefliesatdawn
export PGUSER=rotational
export PGHOST=localhost
export PGPORT=6543
export PGDATABASE=endeavor

: <<'LEGACY_QUICKFIXES'
## Make experiments more flexible to edit during draft stage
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

## Rename input to context on test case version
psql -c "ALTER TABLE test_case_versions RENAME COLUMN input_data TO context;"
psql -c "ALTER TABLE test_case_versions RENAME COLUMN input_type TO context_type;"

## Add provider_id column to model_governance_policies table
psql -c "ALTER TABLE model_governance_policies ADD COLUMN IF NOT EXISTS provider_id UUID DEFAULT NULL"
psql -c "ALTER TABLE model_governance_policies ADD CONSTRAINT fk_model_governance_policies_provider FOREIGN KEY (provider_id) REFERENCES providers(id) ON DELETE SET NULL"

## Add status column to provider_credentials table
psql -c "ALTER TABLE provider_credentials ADD COLUMN IF NOT EXISTS status enumify NOT NULL DEFAULT 'unknown'"

## Widen model cost columns for per-token USD pricing
psql -c "ALTER TABLE models ALTER COLUMN input_cost TYPE DOUBLE PRECISION"
psql -c "ALTER TABLE models ALTER COLUMN output_cost TYPE DOUBLE PRECISION"

# Make Metric slugs globally unique
psql -c "ALTER TABLE metrics DROP CONSTRAINT IF EXISTS metrics_task_id_slug_key"
psql -c "ALTER TABLE metrics ADD CONSTRAINT metrics_slug_key UNIQUE (slug)"

# Add fields for system (computed) metrics
psql -c "ALTER TABLE metrics ADD COLUMN IF NOT EXISTS icon VARCHAR(256) DEFAULT NULL"
psql -c "ALTER TABLE metrics ADD COLUMN IF NOT EXISTS is_system BOOLEAN DEFAULT FALSE"
psql -c "ALTER TABLE metrics RENAME COLUMN type TO scoring"
psql -c "ALTER TABLE metrics ADD COLUMN IF NOT EXISTS system_id SMALLINT DEFAULT NULL"

# Allow multiple media rows per checksum; blob store deduplicates bytes
psql -c "ALTER TABLE media DROP CONSTRAINT IF EXISTS media_checksum_key"
psql -c "CREATE INDEX IF NOT EXISTS idx_media_checksum ON media (checksum)"

# Change usage invocations to integer and add errors column
psql -c "ALTER TABLE usage ALTER COLUMN invocations TYPE INTEGER USING invocations::INTEGER"
psql -c "ALTER TABLE usage ADD COLUMN IF NOT EXISTS errors INTEGER NOT NULL DEFAULT 0"

# Scope model slug uniqueness to (provider_id, slug)
psql -c "ALTER TABLE models DROP CONSTRAINT IF EXISTS models_slug_key"
psql -c "ALTER TABLE models ADD CONSTRAINT models_provider_slug_unique UNIQUE (provider_id, slug)"

# Make environment provider_id optional
psql -c "ALTER TABLE environments ALTER COLUMN provider_id DROP NOT NULL"

# Rename task_environments to deployed_tasks
psql -c "ALTER TABLE task_environments RENAME TO deployed_tasks"
psql -c "ALTER TABLE deployed_tasks ADD COLUMN IF NOT EXISTS deployed_on TIMESTAMPTZ DEFAULT NULL"
psql -c "ALTER TABLE task_versions ADD CONSTRAINT task_versions_task_id_version_key UNIQUE (task_id, version)"

# Add active column to model_governance_policies table
psql -c "ALTER TABLE model_governance_policies ADD COLUMN IF NOT EXISTS active BOOLEAN NOT NULL DEFAULT TRUE"

# Add is_default column to providers table
psql -c "ALTER TABLE providers ADD COLUMN IF NOT EXISTS is_default BOOLEAN NOT NULL DEFAULT FALSE"
psql -c "CREATE UNIQUE INDEX IF NOT EXISTS idx_providers_default ON providers ((TRUE)) WHERE is_default = TRUE"

# Modify experiments table to use JSONB for input and output types and add context_type column
psql -c "ALTER TABLE experiments RENAME COLUMN input_type TO context_type"
psql -c "ALTER TABLE experiments DROP COLUMN IF EXISTS output_type"
psql -c "ALTER TABLE experiments ADD COLUMN IF NOT EXISTS input_types JSONB DEFAULT NULL"
psql -c "ALTER TABLE experiments ADD COLUMN IF NOT EXISTS output_types JSONB DEFAULT NULL"

# Modify generations table for horizon compatibility
psql -c "ALTER TABLE generations DROP COLUMN IF EXISTS prompt"
psql -c "ALTER TABLE generations ADD COLUMN IF NOT EXISTS prompt JSONB DEFAULT NULL"
psql -c "ALTER TABLE generations ADD COLUMN IF NOT EXISTS model JSONB DEFAULT NULL"

# Modify experiment_test_cases table to add radish_id and status columns
psql -c "ALTER TABLE experiment_test_cases ADD COLUMN IF NOT EXISTS radish_id BIGINT DEFAULT NULL"
psql -c "ALTER TABLE experiment_test_cases ADD COLUMN IF NOT EXISTS status enumify DEFAULT 'pending'::enumify"
psql -c "ALTER TABLE experiment_test_cases ADD COLUMN IF NOT EXISTS modified TIMESTAMPTZ NOT NULL DEFAULT NOW()"
LEGACY_QUICKFIXES

# Release schema. Development databases are disposable for this release candidate;
# the commands below intentionally rebuild the affected tables without preserving
# historical Release/Generation data.
psql -c "ALTER TABLE generations DROP CONSTRAINT IF EXISTS fk_generations_task_version"
psql -c "ALTER TABLE generations DROP CONSTRAINT IF EXISTS ck_generations_task_version_xor_experiment"
psql -c "ALTER TABLE generations DROP CONSTRAINT IF EXISTS fk_generations_release"
psql -c "ALTER TABLE generations DROP CONSTRAINT IF EXISTS ck_generations_release_xor_experiment"
psql -c "TRUNCATE TABLE generations CASCADE"
psql -c "DO \$\$ BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='generations' AND column_name='task_version_id')
       AND NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='generations' AND column_name='release_id') THEN
        ALTER TABLE generations RENAME COLUMN task_version_id TO release_id;
    END IF;
END \$\$;"
psql -c "DROP TABLE IF EXISTS release_integrations"
psql -c "DROP TABLE IF EXISTS release_prompts"
psql -c "DROP TABLE IF EXISTS release_resources"
psql -c "DROP TABLE IF EXISTS release_tools"
psql -c "DROP TABLE IF EXISTS task_version_integrations"
psql -c "DROP TABLE IF EXISTS deployed_tasks"
psql -c "DROP TABLE IF EXISTS releases"
psql -c "DROP TABLE IF EXISTS task_versions"
# Release ownership: tasks and environments own deployment scope; nullable
# experiment/provider/usage references are cleared when those parents are removed.
psql -c "CREATE TABLE IF NOT EXISTS releases (
    id UUID PRIMARY KEY,
    task_id UUID NOT NULL,
    experiment_id UUID DEFAULT NULL,
    environment_id UUID NOT NULL,
    provider_id UUID DEFAULT NULL,
    usage_id UUID DEFAULT NULL,
    version VARCHAR(64) NOT NULL,
    horizon JSONB NOT NULL,
    deployed_on TIMESTAMPTZ DEFAULT NULL,
    retired_on TIMESTAMPTZ DEFAULT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(task_id, environment_id, version),
    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
    FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE SET NULL,
    FOREIGN KEY (environment_id) REFERENCES environments(id) ON DELETE CASCADE,
    FOREIGN KEY (provider_id) REFERENCES providers(id) ON DELETE SET NULL,
    FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL
)"
# Snapshot integration associations per release. Release deletion cascades to
# snapshots, while integrations remain protected while referenced.
psql -c "CREATE TABLE IF NOT EXISTS release_integrations (
    release_id UUID NOT NULL,
    integration_id UUID NOT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (release_id, integration_id),
    FOREIGN KEY (release_id) REFERENCES releases(id) ON DELETE CASCADE,
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE RESTRICT
)"
# Snapshot the exact experiment-selected MCP prompts for immutable releases.
psql -c "CREATE TABLE IF NOT EXISTS release_prompts (
    release_id UUID NOT NULL,
    prompt_id UUID NOT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (release_id, prompt_id),
    FOREIGN KEY (release_id) REFERENCES releases(id) ON DELETE CASCADE,
    FOREIGN KEY (prompt_id) REFERENCES mcp_prompts(id) ON DELETE RESTRICT
)"
# Snapshot the exact experiment-selected MCP resources for immutable releases.
psql -c "CREATE TABLE IF NOT EXISTS release_resources (
    release_id UUID NOT NULL,
    resource_id UUID NOT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (release_id, resource_id),
    FOREIGN KEY (release_id) REFERENCES releases(id) ON DELETE CASCADE,
    FOREIGN KEY (resource_id) REFERENCES mcp_resources(id) ON DELETE RESTRICT
)"
# Snapshot the exact experiment-selected MCP tools for immutable releases.
psql -c "CREATE TABLE IF NOT EXISTS release_tools (
    release_id UUID NOT NULL,
    tool_id UUID NOT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (release_id, tool_id),
    FOREIGN KEY (release_id) REFERENCES releases(id) ON DELETE CASCADE,
    FOREIGN KEY (tool_id) REFERENCES mcp_tools(id) ON DELETE RESTRICT
)"
# Supports deployment-summary lookups by environment/task and active lifecycle.
psql -c "CREATE INDEX IF NOT EXISTS idx_releases_environment_task_live
    ON releases (environment_id, task_id, retired_on, deployed_on, created)"
psql -c "ALTER TABLE generations
    ADD CONSTRAINT fk_generations_release FOREIGN KEY (release_id) REFERENCES releases(id) ON DELETE RESTRICT"
psql -c "ALTER TABLE generations
    ADD CONSTRAINT ck_generations_release_xor_experiment CHECK (
        (release_id IS NOT NULL AND experiment_id IS NULL) OR
        (release_id IS NULL AND experiment_id IS NOT NULL)
    )"