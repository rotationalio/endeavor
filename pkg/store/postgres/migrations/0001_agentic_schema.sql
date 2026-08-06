-- Primary schema for Endeavor's relational data storage of AI agents and operations.
-- This schema has been collapsed and refactored from the v0.36.0 schemas and should is
-- the primary schema for Endeavor v1.0.0 data storage. Pre-v0.36.0 databases must be
-- backed up and restored to this schema using the endb tools.

/*
 * Type Definitions
 */

CREATE DOMAIN enumify AS VARCHAR(32)
    DEFAULT 'unknown'::VARCHAR(32)
    NOT NULL
    CONSTRAINT not_empty CHECK (VALUE != '');

/*
 * Table Definitions and Entities
 * Tables are defined in a logical order of data dependencies.
 */

-- Providers are the external services that Endeavor uses to access LLMs, VLMs, and
-- other AI services including statistical model execution. The Provider defines the
-- access credentials, endpoint(s), and other configuration so that Endeavor can
-- successfully invoke the provider services.
CREATE TABLE IF NOT EXISTS providers (
    id              UUID PRIMARY KEY,
    name            VARCHAR(256) NOT NULL,
    slug            VARCHAR(256) UNIQUE NOT NULL,
    link            VARCHAR(2000) DEFAULT NULL,
    description     TEXT DEFAULT NULL,
    provider_type   enumify,
    endpoint        VARCHAR(2000) NOT NULL,
    api_type        enumify,
    catalog_url     VARCHAR(2000) NOT NULL,
    catalog_cached  TIMESTAMPTZ DEFAULT NULL,
    extra           JSONB DEFAULT NULL,
    usage_id        UUID DEFAULT NULL,
    status          enumify NOT NULL DEFAULT 'unknown',
    is_default      BOOLEAN NOT NULL DEFAULT FALSE,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Provider credentials junction table with full credential linkage and metadata
CREATE TABLE IF NOT EXISTS provider_credentials (
    provider_id     UUID NOT NULL,
    secret_id       UUID NOT NULL,
    name            VARCHAR(256) NOT NULL,
    auth_type       enumify NOT NULL DEFAULT 'unknown',
    is_default      BOOLEAN NOT NULL DEFAULT FALSE,
    self_hosted     BOOLEAN NOT NULL DEFAULT FALSE,
    last_used       TIMESTAMPTZ DEFAULT NULL,
    status          enumify NOT NULL DEFAULT 'unknown',
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (provider_id, secret_id)
);

-- At most one default credential per provider.
CREATE UNIQUE INDEX IF NOT EXISTS idx_provider_credentials_default_by_provider
    ON provider_credentials(provider_id)
    WHERE is_default = TRUE;

-- At most one default provider globally.
CREATE UNIQUE INDEX IF NOT EXISTS idx_providers_default
    ON providers ((TRUE))
    WHERE is_default = TRUE;

-- Models are the specific instances of LLMs, VLMs, and other AI services that providers
-- offer. Models are used by tasks to perform inferences and AI generations.
CREATE TABLE IF NOT EXISTS models (
    id              UUID PRIMARY KEY,
    provider_id     UUID DEFAULT NULL,
    name            VARCHAR(256) NOT NULL,
    slug            VARCHAR(256) NOT NULL,
    description     TEXT DEFAULT NULL,
    links           JSONB DEFAULT NULL,
    author          VARCHAR(512) DEFAULT NULL,
    published       TIMESTAMPTZ DEFAULT NULL,
    license_id      UUID DEFAULT NULL,
    input_modality  SMALLINT DEFAULT NULL,
    output_modality SMALLINT DEFAULT NULL,
    architecture    JSONB DEFAULT NULL,
    size            VARCHAR(64) DEFAULT NULL,
    context_size    INTEGER DEFAULT NULL,
    parameters      JSONB DEFAULT NULL,
    pricing         JSONB DEFAULT NULL,
    input_cost      DOUBLE PRECISION DEFAULT NULL, -- USD per input token
    output_cost     DOUBLE PRECISION DEFAULT NULL, -- USD per output token
    tpm_limit       INTEGER DEFAULT NULL,       -- used to slow down generation requests
    rpm_limit       INTEGER DEFAULT NULL,       -- used to slow down generation requests
    limits          JSONB DEFAULT NULL,
    is_moderated    BOOLEAN DEFAULT NULL,
    energy_usage    JSONB DEFAULT NULL,
    api_type        enumify,
    endpoint        VARCHAR(2000) DEFAULT NULL,
    auth_type       enumify,
    credentials     UUID DEFAULT NULL,
    usage_id        UUID DEFAULT NULL,
    restricted      BOOLEAN DEFAULT FALSE,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT models_provider_slug_unique UNIQUE (provider_id, slug)
);

-- Licenses are the legal agreements that models are subject to.
CREATE TABLE IF NOT EXISTS model_licenses (
    id              UUID PRIMARY KEY,
    name            VARCHAR(256) NOT NULL,
    slug            VARCHAR(256) UNIQUE NOT NULL,
    license         TEXT DEFAULT NULL,
    category        enumify,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Model Governance Policies are used to enforce restrictions on what models can be
-- used in the Endeavor system. These fields should be able to match against model
-- catalog responses and models in the database.
CREATE TABLE IF NOT EXISTS model_governance_policies (
    id              UUID PRIMARY KEY,
    provider_id     UUID DEFAULT NULL,
    name            VARCHAR(256) NOT NULL,
    description     TEXT DEFAULT NULL,
    policy_type     enumify,
    constraints     JSONB NOT NULL,
    active          BOOLEAN NOT NULL DEFAULT TRUE,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Associates governance policies with models that causes them to be restricted.
-- A model becomes unrestricted when all of the policies that restrict it are removed.
CREATE TABLE IF NOT EXISTS model_restrictions (
    model_id        UUID NOT NULL,
    policy_id       UUID NOT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (model_id, policy_id)
);

-- Agents are the primary container for most Endeavor objects and can be thought of as
-- a project or namespace for tasks, workflows, environments, etc.
CREATE TABLE IF NOT EXISTS agents (
    id              UUID PRIMARY KEY,
    name            VARCHAR(256) NOT NULL,
    slug            VARCHAR(256) UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    bao_id          UUID DEFAULT NULL,
    usage_id        UUID DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Environments are used to group deployed task versions according to a specific
-- execution pattern (e.g. staging vs. production), a specific provider, a different
-- region, or a different version set of the available tasks. By default, all tasks are
-- deployed into a global "production" environment. The environment specifies a single
-- "default" provider that is used to execute tasks that themselves do not specify a
-- provider in that environment. Environments can be associated with multiple providers
-- via the deployed_tasks table.
CREATE TABLE IF NOT EXISTS environments (
    id              UUID PRIMARY KEY,
    name            VARCHAR(256) NOT NULL,
    slug            VARCHAR(256) UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    version         VARCHAR(64) DEFAULT NULL,
    region          INTEGER DEFAULT NULL,
    provider_id     UUID DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Business Aligned Objectives (BAOs) are used to align the agent with non-technical
-- goals and metrics. BAOs are used by users to determine if the agent is delivering
-- value and also used to help Compass make better suggestions and generations. BAOs
-- can also be associated with tasks and workflows to help guide development and
-- Compass for detailed business value analysis.
CREATE TABLE IF NOT EXISTS business_aligned_objectives (
    id              UUID PRIMARY KEY,
    agent_id        UUID DEFAULT NULL,
    task_id         UUID DEFAULT NULL,
    workflow_id     UUID DEFAULT NULL,
    objectives      VARCHAR(512) NOT NULL,
    kpis            JSONB DEFAULT NULL,
    end_users       JSONB DEFAULT NULL,
    sponsor         JSONB DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- BAO can only be associated with exactly one agent, task, or workflow (3 way XOR).
    CONSTRAINT ck_bao_exactly_one_owner CHECK (
        (agent_id IS NOT NULL)::integer + (task_id IS NOT NULL)::integer + (workflow_id IS NOT NULL)::integer = 1
    )
);

-- Tasks are the core unit of work in Endeavor and represent a specific goal or problem
-- to be solved using AI. Tasks are associated with a single agent and can be part of
-- an agentic workflow. Tasks are evaluated independently using experiments and have
-- deployed versions that can be used in production.
CREATE TABLE IF NOT EXISTS tasks (
    id              UUID PRIMARY KEY,
    agent_id        UUID NOT NULL,
    bao_id          UUID DEFAULT NULL,
    usage_id        UUID DEFAULT NULL,
    name            VARCHAR(256) NOT NULL,
    slug            VARCHAR(256) UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    status          enumify DEFAULT 'draft'::enumify,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Task Versions are deployed versions of tasks that can be used via an API or a
-- workflow to execute generations. Task Versions are immutable and can only be
-- replaced by a new version.
CREATE TABLE IF NOT EXISTS task_versions (
    id              UUID PRIMARY KEY,
    task_id         UUID NOT NULL,
    experiment_id   UUID DEFAULT NULL,
    usage_id        UUID DEFAULT NULL,
    version         VARCHAR(64) NOT NULL,
    horizon         JSONB NOT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(task_id, version) -- ensures that a task can only have one version with a given version number.
);

-- Usage is a statistical summary of the usage information for a task (aggregated
-- across all task versions) or a specific task version. See the go.rtnl.ai/x/stats
-- package for more information on how these summaries are stored in a database.
CREATE TABLE IF NOT EXISTS usage (
    id              UUID PRIMARY KEY,
    invocations     INTEGER NOT NULL DEFAULT 0,
    errors          INTEGER NOT NULL DEFAULT 0,
    latency         BYTEA NOT NULL,
    input_tokens    BYTEA NOT NULL,
    output_tokens   BYTEA NOT NULL,
    total_tokens    BYTEA NOT NULL,
    api_cost        BYTEA NOT NULL,
    energy_cost     BYTEA NOT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Deployed Tasks are a many-to-many association between tasks and environments.
-- Tasks are generally provider agnostic, but task environments can be configured with
-- specific providers or credentials
CREATE TABLE IF NOT EXISTS deployed_tasks (
    task_version_id UUID NOT NULL,
    environment_id  UUID NOT NULL,
    provider_id     UUID DEFAULT NULL,
    is_deprecated   BOOLEAN DEFAULT FALSE,
    deployed_on     TIMESTAMPTZ DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (task_version_id, environment_id)
);

-- A generation is the output produced by an LLM or VLM. Generations can be text,
-- images, or other media types that an LLM can generate. A generation contains the
-- full record of the generation process for auditing, explanation, and evaluation.
CREATE TABLE IF NOT EXISTS generations (
    id              UUID PRIMARY KEY,
    task_version_id UUID DEFAULT NULL,
    experiment_id   UUID DEFAULT NULL,
    title           VARCHAR(256) DEFAULT NULL,
    error           VARCHAR(512) DEFAULT NULL,
    context         JSONB DEFAULT NULL,
    prompt          JSONB DEFAULT NULL,
    model           JSONB DEFAULT NULL,
    input_modality  SMALLINT DEFAULT NULL,
    output_modality SMALLINT DEFAULT NULL,
    output_text     TEXT DEFAULT NULL,
    started         TIMESTAMPTZ DEFAULT NULL,
    latency         BIGINT DEFAULT NULL,  -- latency of the generation in nanoseconds
    input_tokens    BIGINT DEFAULT NULL,
    output_tokens   BIGINT DEFAULT NULL,
    total_tokens    BIGINT DEFAULT NULL,
    token_usage     JSONB DEFAULT NULL,
    api_cost        NUMERIC(15,4) DEFAULT NULL,
    energy_cost     NUMERIC(15,4) DEFAULT NULL,
    energy_usage    JSONB DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Many-to-many association between generations and media files. This represents any
-- non-text input (attachments) to the generation or any non-text generated output.
-- Generally speaking, a single piece of media will be associated with a single
-- generation, except in the case of input attachments which many be associated with
-- multiple generations.
CREATE TABLE IF NOT EXISTS generation_media (
    generation_id   UUID NOT NULL,
    media_id        UUID NOT NULL,
    is_output       BOOLEAN NOT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (generation_id, media_id)
);

-- An experiment is a fixed configuration of a task that is used to evaluate its
-- performance. Experiments are associated with a single task and represent a single
-- horizon configuration to execute AI model generations. Experiments can be "promoted"
-- into a production state by creating a task version record associated with the
-- experiment.
--
-- NOTE: several required fields are currently nullable to support draft mode
-- experiments. Rather than a database constraint, these should be validated by the
-- application layer before the draft status is changed.
CREATE TABLE IF NOT EXISTS experiments (
    id                  UUID PRIMARY KEY,
    name                VARCHAR(256) NOT NULL,
    slug                VARCHAR(256) UNIQUE NOT NULL,
    description         TEXT DEFAULT NULL,
    status              enumify,
    task_id             UUID NOT NULL,
    usage_id            UUID DEFAULT NULL,
    model_id            UUID DEFAULT NULL,
    context_type        VARCHAR(256) DEFAULT NULL,
    input_types         JSONB DEFAULT NULL,
    input_modality      SMALLINT DEFAULT NULL,
    input_schema_id     UUID DEFAULT NULL,
    output_types        JSONB DEFAULT NULL,
    output_modality     SMALLINT DEFAULT NULL,
    output_schema_id    UUID DEFAULT NULL,
    renderer            enumify DEFAULT 'go'::enumify,
    prompts             JSONB DEFAULT '[]'::JSONB,
    parameters          JSONB DEFAULT '{}'::JSONB,
    created             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Schema objects or references that define the data representation of model input and
-- outputs. These are generally JSON schemas and are passed directly to the models.
CREATE TABLE IF NOT EXISTS schemas (
    id              UUID PRIMARY KEY,
    name            VARCHAR(256) NOT NULL,
    slug            VARCHAR(256) UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    strict          BOOLEAN DEFAULT NULL,
    mime_type       VARCHAR(256) NOT NULL,
    version         VARCHAR(64) NOT NULL,
    uri             VARCHAR(2000) DEFAULT NULL,
    data            TEXT DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Metrics are used to evaluate the performance of specific tasks. Each metric is
-- unique to a task and is evaluated independently of other metrics.
CREATE TABLE IF NOT EXISTS metrics (
    id              UUID PRIMARY KEY,
    task_id         UUID NOT NULL,
    name            VARCHAR(256) NOT NULL,
    slug            VARCHAR(256) UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    icon            VARCHAR(256) DEFAULT NULL,
    scoring         enumify,
    widget          enumify,
    options         JSONB DEFAULT NULL,
    max_score       NUMERIC(20,10) DEFAULT NULL,
    min_score       NUMERIC(20,10) DEFAULT NULL,
    step            NUMERIC(20,10) DEFAULT NULL,
    is_system       BOOLEAN DEFAULT FALSE,
    system_id       SMALLINT DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Scores are a mapping of metric ID to the score value provided by the user. A
-- Generation can have multiple scores for a single metric from multiple reviewers,
-- and a single reviewer can only provide one score per metric per generation.
CREATE TABLE IF NOT EXISTS scores (
    reviewer_id     UUID NOT NULL, -- no fk relationship, could be user, API key, or external ID (is indexed)
    generation_id   UUID NOT NULL,
    metric_id       UUID NOT NULL,
    review_id       UUID DEFAULT NULL,
    score           NUMERIC(20,10) NOT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (reviewer_id, generation_id, metric_id)
);

-- Test Cases are saved inputs that can be used to execute experiments against. They
-- are generally independent of tasks and experiments but are associated with them
-- when an experiment is conducted that utilizes the test case.
CREATE TABLE IF NOT EXISTS test_cases (
    id              UUID PRIMARY KEY,
    title           VARCHAR(256) NOT NULL,
    description     VARCHAR(512) DEFAULT NULL,
    golden_example  UUID DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Test Case versions track changes across test cases. This ensures that tests cases
-- are immutable with respect to the input data and attachments, so we can identify
-- the exact input that went into an experimental generation.
CREATE TABLE IF NOT EXISTS test_case_versions (
    id              UUID PRIMARY KEY,
    version         INTEGER DEFAULT 1 NOT NULL,
    test_case_id    UUID NOT NULL,
    context         JSONB DEFAULT NULL,
    context_type    VARCHAR(256) NOT NULL,
    generation_id   UUID DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(test_case_id, version)
);

-- Test Case Attachments are files that are associated with a test case. This is a
-- many-to-many association because a test case can have multiple attachments and an
-- attachment can be associated with multiple test cases.
CREATE TABLE IF NOT EXISTS test_case_attachments (
    test_case_version_id UUID NOT NULL,
    media_id             UUID NOT NULL,
    created              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (test_case_version_id, media_id)
);

-- Test Cases can be associated with multiple tasks in a many-to-many relationship.
CREATE TABLE IF NOT EXISTS task_test_cases (
    task_id         UUID NOT NULL,
    test_case_id    UUID NOT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (task_id, test_case_id)
);

-- Test Cases can be associated with multiple experiments in a many-to-many
-- relationship. This table is also used to associate generations with experiments and
-- the input (the test case) that generated the output.
CREATE TABLE IF NOT EXISTS experiment_test_cases (
    experiment_id           UUID NOT NULL,
    test_case_version_id    UUID NOT NULL,
    generation_id           UUID DEFAULT NULL,
    radish_id               BIGINT DEFAULT NULL,
    status                  enumify DEFAULT 'pending'::enumify,
    created                 TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (experiment_id, test_case_version_id)
);

-- Media is a table that stores metadata of files such as images, videos, audio, PDFs,
-- etc. that are associated with generations, test cases, or other entities. The files
-- themselves are stored in a separate blob storage system.
CREATE TABLE IF NOT EXISTS media (
    id              UUID PRIMARY KEY,
    name            VARCHAR(256) NOT NULL,
    description     TEXT DEFAULT NULL,
    uri             VARCHAR(2000) NOT NULL,
    content_type    VARCHAR(256) NOT NULL,
    file_size       BIGINT NOT NULL,
    checksum        BYTEA NOT NULL,
    created_by      UUID DEFAULT NULL,
    converted_from  UUID DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

 -- Users are an Endeavor-specific profile table that is used to store user-specific
 -- settings and reviewer information. Users are not used for authentication, but are
 -- cached and updated with authentication information from Quarterdeck, particularly
 -- with the user's ID, name, and email address.
CREATE TABLE IF NOT EXISTS users (
    id              UUID PRIMARY KEY,
    name            VARCHAR(256) NOT NULL,
    email           VARCHAR(256) UNIQUE NOT NULL,
    avatar          VARCHAR(256) DEFAULT NULL,
    cached          TIMESTAMPTZ DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Reviews are requests for feedback from a specific user. Reviews do not necessarily
-- contain feedback, but are used to track the status of a review request. Note that
-- percent complete and next case are calculated from the scores and experiment test
-- cases tables and do not need to be stored in the reviews table.
CREATE TABLE IF NOT EXISTS reviews (
    id              UUID PRIMARY KEY,
    experiment_id   UUID NOT NULL,
    user_id         UUID NOT NULL,
    status          enumify,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(experiment_id, user_id)
);

/*
 * Add Foreign Key Relationships
 * Added after table creation to avoid circular dependency issues.
 */

-- Usage is a cached computation and when it is recomputed it is deleted and set to null.
ALTER TABLE providers
    ADD CONSTRAINT fk_providers_usage FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL;

-- Provider deletions cascade to all associated provider credentials.
ALTER TABLE provider_credentials
    ADD CONSTRAINT fk_provider_credentials_provider FOREIGN KEY (provider_id) REFERENCES providers(id) ON DELETE CASCADE;

ALTER TABLE model_governance_policies
    ADD CONSTRAINT fk_model_governance_policies_provider FOREIGN KEY (provider_id) REFERENCES providers(id) ON DELETE SET NULL;

-- NOTE: if a provider is deleted we cannot delete any models that are associated with
-- a task or experiment. This means that any unassociated provider models must be
-- deleted manually; deleting a provider means the model provider will be set to null
-- and the model will no longer be associated with the provider (or usable).
-- Licenses are nullable, so when a license is deleted it is set to null on the model.
-- Usage is a cached computation and when it is recomputed it is deleted and set to null.
ALTER TABLE models
    ADD CONSTRAINT fk_models_provider FOREIGN KEY (provider_id) REFERENCES providers(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_models_license FOREIGN KEY (license_id) REFERENCES model_licenses(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_models_usage FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL;

-- When either a model is deleted or a governance policy is deleted, all of the restrictions
-- associated with that model or policy are also deleted (cascade).
ALTER TABLE model_restrictions
    ADD CONSTRAINT fk_model_restrictions_model FOREIGN KEY (model_id) REFERENCES models(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_model_restrictions_policy FOREIGN KEY (policy_id) REFERENCES model_governance_policies(id) ON DELETE CASCADE;

-- BAOs are nullable, so when a BAO is deleted it is set to null on the agent.
-- Usage is a cached computation and when it is recomputed it is deleted and set to null.
ALTER TABLE agents
    ADD CONSTRAINT fk_agents_bao FOREIGN KEY (bao_id) REFERENCES business_aligned_objectives(id) ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE,
    ADD CONSTRAINT fk_agents_usage FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL;

-- The environment provider is the default provider. If an environment_task does not
-- specify a provider, it will use the default provider and error if the default
-- provider does not provide the required model.
-- If an environment has a default provider, the provider cannot be deleted (restrict).
ALTER TABLE environments
    ADD CONSTRAINT fk_environments_provider FOREIGN KEY (provider_id) REFERENCES providers(id) ON DELETE RESTRICT;

-- BAO Foreign Key Relationships (excluding workflows, which will be handled in the
-- migration that the workflow feature is added to Endeavor). BAOs have cyclical
-- relationships to different other models and tables so their constraints must be
-- defferable to ensure no constraints are violated on update or insert.
-- A BAO can only be associated with either an Agent, a Task, or a Workflow but not both.
ALTER TABLE business_aligned_objectives
    ADD CONSTRAINT fk_bao_agent FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE,
    ADD CONSTRAINT fk_bao_task FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

-- Agents cannot be deleted if they have tasks associated with them (restrict) so to
-- delete an agent, all of its tasks must be deleted first.
-- BAOs are nullable, so when a BAO is deleted it is set to null on the agent.
-- Usage is a cached computation and when it is recomputed it is deleted and set to null.
ALTER TABLE tasks
    ADD CONSTRAINT fk_tasks_agent FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE RESTRICT,
    ADD CONSTRAINT fk_tasks_bao FOREIGN KEY (bao_id) REFERENCES business_aligned_objectives(id) ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE,
    ADD CONSTRAINT fk_tasks_usage FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL;

-- If a task is deleted, all of its task versions are also deleted (cascade).
-- Experiments are nullable, so when an experiment is deleted it is set to null on the task version.
-- Usage is a cached computation and when it is recomputed it is deleted and set to null.
ALTER TABLE task_versions
    ADD CONSTRAINT fk_task_versions_task FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_task_versions_experiment FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_task_versions_usage FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL;

-- Deployed tasks are a many-to-many association between task versions and environments.
-- The provider on the deployed task overrides the default provider for the environment.
-- If the provider is deleted, the deployed task provider will be set to null so that
-- the default provider for the environment can be used.
ALTER TABLE deployed_tasks
    ADD CONSTRAINT fk_deployed_tasks_task_version FOREIGN KEY (task_version_id) REFERENCES task_versions(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_deployed_tasks_environment FOREIGN KEY (environment_id) REFERENCES environments(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_deployed_tasks_provider FOREIGN KEY (provider_id) REFERENCES providers(id) ON DELETE SET NULL;

-- Generations can only be associated with a task version or an experiment, but not both.
-- Task versions and experiments cannot be deleted so long as they have generations because
-- then we will lose the information about how the generations were created (restrict).
ALTER TABLE generations
    ADD CONSTRAINT fk_generations_task_version FOREIGN KEY (task_version_id) REFERENCES task_versions(id) ON DELETE RESTRICT,
    ADD CONSTRAINT fk_generations_experiment FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE RESTRICT,
    ADD CONSTRAINT ck_generations_task_version_xor_experiment CHECK (
        (task_version_id IS NOT NULL AND experiment_id IS NULL) OR
        (task_version_id IS NULL AND experiment_id IS NOT NULL)
    );

-- If a generation is deleted, all of the media associated with that generation are also deleted (cascade).
-- However, the media itself cannot be deleted (restrict) if it is associated with a generation.
ALTER TABLE generation_media
    ADD CONSTRAINT fk_generation_media_generation FOREIGN KEY (generation_id) REFERENCES generations(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_generation_media_media FOREIGN KEY (media_id) REFERENCES media(id) ON DELETE RESTRICT;

-- If a task is deleted, all of its experiments are also deleted (cascade).
-- Usage is a cached computation and when it is recomputed it is deleted and set to null.
-- If a model is associated with an experiment, it cannot be deleted (restrict)
-- If a schema is associated with an experiment, it cannot be deleted (restrict)
ALTER TABLE experiments
    ADD CONSTRAINT fk_experiments_task FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_experiments_usage FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_experiments_model FOREIGN KEY (model_id) REFERENCES models(id) ON DELETE RESTRICT,
    ADD CONSTRAINT fk_experiments_input_schema FOREIGN KEY (input_schema_id) REFERENCES schemas(id) ON DELETE RESTRICT,
    ADD CONSTRAINT fk_experiments_output_schema FOREIGN KEY (output_schema_id) REFERENCES schemas(id) ON DELETE RESTRICT;

-- If a task is deleted, all of its metrics are also deleted (cascade).
ALTER TABLE metrics
    ADD CONSTRAINT fk_metrics_task FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE;

-- Scores Foreign Key Relationships and Index
CREATE INDEX IF NOT EXISTS idx_scores_reviewer ON scores(reviewer_id);

-- When a review is deleted, all of the scores for that review are also deleted.
-- This mechanism can be used to "reset" a review and start over, or to eliminate a
-- reviewer who's reviews were incorrect, incomplete, or otherwise skewed analysis.
ALTER TABLE scores
    ADD CONSTRAINT fk_scores_generation FOREIGN KEY (generation_id) REFERENCES generations(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_scores_metric FOREIGN KEY (metric_id) REFERENCES metrics(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_scores_review FOREIGN KEY (review_id) REFERENCES reviews(id) ON DELETE CASCADE;

-- Golden examples are nullable, so when a golden example is deleted it is set to null on the test case.
ALTER TABLE test_cases
    ADD CONSTRAINT fk_test_cases_golden_example FOREIGN KEY (golden_example) REFERENCES generations(id) ON DELETE SET NULL;

-- If a test case is deleted, all of its test case versions are also deleted (cascade).
-- If the test case was associated with a generation that was deleted, the test case is not deleted.
ALTER TABLE test_case_versions
    ADD CONSTRAINT fk_test_case_versions_test_case FOREIGN KEY (test_case_id) REFERENCES test_cases(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_test_case_versions_generation FOREIGN KEY (generation_id) REFERENCES generations(id) ON DELETE SET NULL;

-- If a test case version is deleted, all of its test case attachments are also deleted (cascade).
-- Media associated with a test case cannot be deleted (restrict).
ALTER TABLE test_case_attachments
    ADD CONSTRAINT fk_test_case_attachments_test_case_version FOREIGN KEY (test_case_version_id) REFERENCES test_case_versions(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_test_case_attachments_media FOREIGN KEY (media_id) REFERENCES media(id) ON DELETE RESTRICT;

-- If a task is deleted, all of its test case associations are also deleted (cascade).
-- If a test case is deleted, all of its task associations are also deleted (cascade).
-- This does not delete either the task or the test case themselves, just the associations.
ALTER TABLE task_test_cases
    ADD CONSTRAINT fk_task_test_cases_task FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_task_test_cases_test_case FOREIGN KEY (test_case_id) REFERENCES test_cases(id) ON DELETE CASCADE;

-- If an experiment is deleted, all of its test case associations are also deleted (cascade).
-- A test case version cannot be deleted (restrict) if it is associated with an experiment.
-- If a generation is deleted, it is set to null (and can be regenerated if needed).
ALTER TABLE experiment_test_cases
    ADD CONSTRAINT fk_experiment_test_cases_experiment FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_experiment_test_cases_test_case_version FOREIGN KEY (test_case_version_id) REFERENCES test_case_versions(id) ON DELETE RESTRICT,
    ADD CONSTRAINT fk_experiment_test_cases_generation FOREIGN KEY (generation_id) REFERENCES generations(id) ON DELETE SET NULL;

-- Reviews are associated with an experiment and a user.
-- If an experiment is deleted, all of its reviews are also deleted (cascade).
-- If a user is deleted, all of their reviews are also deleted (cascade).
ALTER TABLE reviews
    ADD CONSTRAINT fk_reviews_experiment FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_reviews_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

-- Media is associated with a user who created it and a media that it was converted from.
-- If a user is deleted, the media created by them is set to null (anonymous author).
-- If a media is deleted, the media it was converted from is set to null.
ALTER TABLE media
    ADD CONSTRAINT fk_media_created_by FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_media_converted_from FOREIGN KEY (converted_from) REFERENCES media(id) ON DELETE SET NULL;

-- Indexes to filter by content type.
CREATE INDEX IF NOT EXISTS idx_media_content_type ON media(content_type);
CREATE INDEX IF NOT EXISTS idx_media_checksum ON media(checksum);
