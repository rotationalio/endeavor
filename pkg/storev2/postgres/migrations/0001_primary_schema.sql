-- Primary schema for Endeavor's relational data storage.
-- This schema has been collapsed and refactored from the v0.36.0 schemas and should is
-- the primary schema for Endeavor v1.0.0 data storage. Pre-v0.36.0 databases must be
-- backed up and restored to this schema using the endb tools.


/*
 * Table Definitions and Entities
 * Tables are defined in a logical order of data dependencies.
 */

-- Providers are the external services that Endeavor uses to access LLMs, VLMs, and
-- other AI services including statistical model execution. The Provider defines the
-- access credentials, endpoint(s), and other configuration so that Endeavor can
-- successfully invoke the provider services.
CREATE TABLE IF NOT EXISTS providers (
    id              BYTEA PRIMARY KEY,
    name            VARCHAR(256) NOT NULL,
    slug            VARCHAR(256) UNIQUE NOT NULL,
    link            VARCHAR(2000) DEFAULT NULL,
    description     TEXT DEFAULT NULL,
    client_type     VARCHAR(16) NOT NULL,
    endpoint        VARCHAR(2000) NOT NULL,
    catalog_type    VARCHAR(16) NOT NULL,
    catalog_url     VARCHAR(2000) NOT NULL,
    catalog_cached  TIMESTAMPTZ DEFAULT NULL,
    auth_type       VARCHAR(16) NOT NULL,
    credentials     BYTEA NOT NULL,
    extra           JSONB DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Models are the specific instances of LLMs, VLMs, and other AI services that providers
-- offer. Models are used by tasks to perform inferences and AI generations.
CREATE TABLE IF NOT EXISTS models (
    id              BYTEA PRIMARY KEY,
    provider_id     BYTEA DEFAULT NULL,
    name            VARCHAR(256) NOT NULL,
    slug            VARCHAR(256) UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    links           JSONB DEFAULT NULL,
    author          VARCHAR(256) DEFAULT NULL,
    published       DATE DEFAULT NULL,
    license_id      BYTEA DEFAULT NULL,
    input_modality  VARCHAR(16) DEFAULT NULL,
    output_modality VARCHAR(16) DEFAULT NULL,
    architecture    JSONB DEFAULT NULL,
    size            VARCHAR(16) DEFAULT NULL,
    context_size    INTEGER DEFAULT NULL,
    parameters      JSONB DEFAULT NULL,
    pricing         JSONB DEFAULT NULL,
    input_cost      NUMERIC(15,4) DEFAULT NULL, -- used to estimate the cost of generation
    output_cost     NUMERIC(15,4) DEFAULT NULL, -- used to estimate the cost of generation
    tpm_limit       INTEGER DEFAULT NULL,       -- used to slow down generation requests
    rpm_limit       INTEGER DEFAULT NULL,       -- used to slow down generation requests
    limits          JSONB DEFAULT NULL,
    is_moderated    BOOLEAN DEFAULT NULL,
    energy_usage    JSONB DEFAULT NULL,
    client_type     VARCHAR(16) DEFAULT NULL,
    endpoint        VARCHAR(2000) DEFAULT NULL,
    auth_type       VARCHAR(16) DEFAULT NULL,
    credentials     BYTEA DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Licenses are the legal agreements that models are subject to.
CREATE TABLE IF NOT EXISTS licenses (
    id              BYTEA PRIMARY KEY,
    name            VARCHAR(256) NOT NULL,
    slug            VARCHAR(256) UNIQUE NOT NULL,
    license         TEXT DEFAULT NULL,
    category        VARCHAR(32) NOT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Agents are the primary container for most Endeavor objects and can be thought of as
-- a project or namespace for tasks, workflows, environments, etc.
CREATE TABLE IF NOT EXISTS agents (
    id              BYTEA PRIMARY KEY,
    name            VARCHAR(256) NOT NULL,
    slug            VARCHAR(256) UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    bao_id          BYTEA DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Business Aligned Objectives (BAOs) are used to align the agent with non-technical
-- goals and metrics. BAOs are used by users to determine if the agent is delivering
-- value and also used to help Compass make better suggestions and generations.
CREATE TABLE IF NOT EXISTS business_aligned_objectives (
    id              BYTEA PRIMARY KEY,
    agent_id        BYTEA DEFAULT NULL,
    task_id         BYTEA DEFAULT NULL,
    objectives      VARCHAR(512) NOT NULL,
    kpis            JSONB DEFAULT NULL,
    end_users       JSONB DEFAULT NULL,
    sponsor         JSONB DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Environments are used to group deployed task versions according to a specific
-- execution pattern (e.g. staging vs. production), a different region, or a different
-- version set of the available tasks. By default, all tasks are deployed into a
-- global "production" environment.
CREATE TABLE IF NOT EXISTS environments (
    id              BYTEA PRIMARY KEY,
    name            VARCHAR(256) NOT NULL,
    slug            VARCHAR(256) UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    version         VARCHAR(64) DEFAULT NULL,
    region          INTEGER DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Tasks are the core unit of work in Endeavor and represent a specific goal or problem
-- to be solved using AI. Tasks are associated with a single agent and can be part of
-- an agentic workflow. Tasks are evaluated independently using experiments and have
-- deployed versions that can be used in production.
CREATE TABLE IF NOT EXISTS tasks (
    id              BYTEA PRIMARY KEY,
    agent_id        BYTEA NOT NULL,
    bao_id          BYTEA DEFAULT NULL,
    name            VARCHAR(256) NOT NULL,
    slug            VARCHAR(256) UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    status          VARCHAR(16) NOT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Task Versions are deployed versions of tasks that can be used via an API or a
-- workflow to execute generations. Task Versions are immutable and can only be
-- replaced by a new version.
CREATE TABLE IF NOT EXISTS task_versions (
    id              BYTEA PRIMARY KEY,
    task_id         BYTEA NOT NULL,
    experiment_id   BYTEA DEFAULT NULL,
    version         VARCHAR(64) NOT NULL,
    horizon         JSONB NOT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Task Environments are a many-to-many association between tasks and environments.
CREATE TABLE IF NOT EXISTS task_environments (
    id              BYTEA PRIMARY KEY,
    task_id         BYTEA NOT NULL,
    environment_id  BYTEA NOT NULL,
    is_deprecated   BOOLEAN DEFAULT FALSE,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

 -- Users are an Endeavor-specific profile table that is used to store user-specific
 -- settings and reviewer information. Users are not used for authentication, but are
 -- cached and updated with authentication information from Quarterdeck, particularly
 -- with the user's ID, name, and email address.
CREATE TABLE IF NOT EXISTS users (
    id              BYTEA PRIMARY KEY,
    name            VARCHAR(256) NOT NULL,
    email           VARCHAR(256) UNIQUE NOT NULL,
    avatar          VARCHAR(256) DEFAULT NULL,
    cached          TIMESTAMPTZ DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


/*
 * Add Foreign Key Relationships
 * Added after table creation to avoid circular dependency issues.
 */

ALTER TABLE agents ADD CONSTRAINT fk_agents_bao
    FOREIGN KEY (bao_id) REFERENCES business_aligned_objectives(id)
    ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE business_aligned_objectives ADD CONSTRAINT fk_bao_agent
    FOREIGN KEY (agent_id) REFERENCES agents(id)
    ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE tasks ADD CONSTRAINT fk_tasks_bao
    FOREIGN KEY (bao_id) REFERENCES business_aligned_objectives(id)
    ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE business_aligned_objectives ADD CONSTRAINT fk_bao_task
    FOREIGN KEY (task_id) REFERENCES tasks(id)
    ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

-- A BAO can only be associated with either an Agent or a Task but not both.
ALTER TABLE business_aligned_objectives ADD CONSTRAINT ck_bao_agent_or_task
    CHECK (agent_id IS NULL OR task_id IS NULL);