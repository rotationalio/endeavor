-- Primary schema for Endeavor's relational data storage of AI agents and operations.

/*
 * Table Definitions and Entities
 * Tables are defined in a logical order of data dependencies.
 */

-- Providers are the external services that Endeavor uses to access LLMs, VLMs, and
-- other AI services including statistical model execution. The Provider defines the
-- access credentials, endpoint(s), and other configuration so that Endeavor can
-- successfully invoke the provider services.
CREATE TABLE IF NOT EXISTS providers (
    id              BLOB PRIMARY KEY,
    name            TEXT NOT NULL,
    slug            TEXT UNIQUE NOT NULL,
    link            TEXT DEFAULT NULL,
    description     TEXT DEFAULT NULL,
    client_type     TEXT,
    endpoint        TEXT NOT NULL,
    catalog_type    TEXT,
    catalog_url     TEXT NOT NULL,
    catalog_cached  DATETIME DEFAULT NULL,
    auth_type       TEXT,
    credentials     BLOB DEFAULT NULL,
    extra           TEXT DEFAULT NULL,
    usage_id        BLOB DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Models are the specific instances of LLMs, VLMs, and other AI services that providers
-- offer. Models are used by tasks to perform inferences and AI generations.
CREATE TABLE IF NOT EXISTS models (
    id              BLOB PRIMARY KEY,
    provider_id     BLOB DEFAULT NULL,
    name            TEXT NOT NULL,
    slug            TEXT UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    links           BLOB DEFAULT NULL,
    author          TEXT DEFAULT NULL,
    published       DATE DEFAULT NULL,
    license_id      BLOB DEFAULT NULL,
    input_modality  SMALLINT DEFAULT NULL,
    output_modality SMALLINT DEFAULT NULL,
    architecture    BLOB DEFAULT NULL,
    size            TEXT DEFAULT NULL,
    context_size    INTEGER DEFAULT NULL,
    parameters      BLOB DEFAULT NULL,
    pricing         BLOB DEFAULT NULL,
    input_cost      REAL DEFAULT NULL, -- used to estimate the cost of generation
    output_cost     REAL DEFAULT NULL, -- used to estimate the cost of generation
    tpm_limit       INTEGER DEFAULT NULL,       -- used to slow down generation requests
    rpm_limit       INTEGER DEFAULT NULL,       -- used to slow down generation requests
    limits          BLOB DEFAULT NULL,
    is_moderated    BOOLEAN DEFAULT NULL,
    energy_usage    BLOB DEFAULT NULL,
    client_type     TEXT,
    endpoint        TEXT DEFAULT NULL,
    auth_type       TEXT,
    credentials     BLOB DEFAULT NULL,
    usage_id        BLOB DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Licenses are the legal agreements that models are subject to.
CREATE TABLE IF NOT EXISTS licenses (
    id              BLOB PRIMARY KEY,
    name            TEXT NOT NULL,
    slug            TEXT UNIQUE NOT NULL,
    license         TEXT DEFAULT NULL,
    category        TEXT,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Agents are the primary container for most Endeavor objects and can be thought of as
-- a project or namespace for tasks, workflows, environments, etc.
CREATE TABLE IF NOT EXISTS agents (
    id              BLOB PRIMARY KEY,
    name            TEXT NOT NULL,
    slug            TEXT UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    bao_id          BLOB DEFAULT NULL,
    usage_id        BLOB DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Environments are used to group deployed task versions according to a specific
-- execution pattern (e.g. staging vs. production), a specific provider, a different
-- region, or a different version set of the available tasks. By default, all tasks are
-- deployed into a global "production" environment. The environment specifies a single
-- "default" provider that is used to execute tasks that themselves do not specify a
-- provider in that environment. Environments can be associated with multiple providers
-- via the task_environments table.
CREATE TABLE IF NOT EXISTS environments (
    id              BLOB PRIMARY KEY,
    name            TEXT NOT NULL,
    slug            TEXT UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    version         TEXT DEFAULT NULL,
    region          INTEGER DEFAULT NULL,
    provider_id     BLOB NOT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Business Aligned Objectives (BAOs) are used to align the agent with non-technical
-- goals and metrics. BAOs are used by users to determine if the agent is delivering
-- value and also used to help Compass make better suggestions and generations. BAOs
-- can also be associated with tasks and workflows to help guide development and
-- Compass for detailed business value analysis.
CREATE TABLE IF NOT EXISTS business_aligned_objectives (
    id              BLOB PRIMARY KEY,
    agent_id        BLOB DEFAULT NULL,
    task_id         BLOB DEFAULT NULL,
    workflow_id     BLOB DEFAULT NULL,
    objectives      TEXT NOT NULL,
    kpis            BLOB DEFAULT NULL,
    end_users       BLOB DEFAULT NULL,
    sponsor         BLOB DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Tasks are the core unit of work in Endeavor and represent a specific goal or problem
-- to be solved using AI. Tasks are associated with a single agent and can be part of
-- an agentic workflow. Tasks are evaluated independently using experiments and have
-- deployed versions that can be used in production.
CREATE TABLE IF NOT EXISTS tasks (
    id              BLOB PRIMARY KEY,
    agent_id        BLOB NOT NULL,
    bao_id          BLOB DEFAULT NULL,
    usage_id        BLOB DEFAULT NULL,
    name            TEXT NOT NULL,
    slug            TEXT UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    status          TEXT DEFAULT 'draft',
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Task Versions are deployed versions of tasks that can be used via an API or a
-- workflow to execute generations. Task Versions are immutable and can only be
-- replaced by a new version.
CREATE TABLE IF NOT EXISTS task_versions (
    id              BLOB PRIMARY KEY,
    task_id         BLOB NOT NULL,
    experiment_id   BLOB DEFAULT NULL,
    usage_id        BLOB DEFAULT NULL,
    version         TEXT NOT NULL,
    horizon         BLOB NOT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Usage is a statistical summary of the usage information for a task (aggregated
-- across all task versions) or a specific task version. See the go.rtnl.ai/x/stats
-- package for more information on how these summaries are stored in a database.
CREATE TABLE IF NOT EXISTS usage (
    id              BLOB PRIMARY KEY,
    invocations     BLOB NOT NULL,
    latency         BLOB NOT NULL,
    input_tokens    BLOB NOT NULL,
    output_tokens   BLOB NOT NULL,
    total_tokens    BLOB NOT NULL,
    api_cost        BLOB NOT NULL,
    energy_cost     BLOB NOT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Task Environments are a many-to-many association between tasks and environments.
-- Tasks are generally provider agnostic, but task environments can be configured with
-- specific providers or credentials
CREATE TABLE IF NOT EXISTS task_environments (
    task_version_id BLOB NOT NULL,
    environment_id  BLOB NOT NULL,
    provider_id     BLOB DEFAULT NULL,
    is_deprecated   BOOLEAN DEFAULT FALSE,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (task_version_id, environment_id)
);

-- A generation is the output produced by an LLM or VLM. Generations can be text,
-- images, or other media types that an LLM can generate. A generation contains the
-- full record of the generation process for auditing, explanation, and evaluation.
CREATE TABLE IF NOT EXISTS generations (
    id              BLOB PRIMARY KEY,
    task_version_id BLOB DEFAULT NULL,
    experiment_id   BLOB DEFAULT NULL,
    title           TEXT DEFAULT NULL,
    error           TEXT DEFAULT NULL,
    context         BLOB DEFAULT NULL,
    prompt          TEXT DEFAULT NULL,
    input_modality  SMALLINT DEFAULT NULL,
    output_modality SMALLINT DEFAULT NULL,
    output_text     TEXT DEFAULT NULL,
    started         DATETIME DEFAULT NULL,
    latency         BIGINT DEFAULT NULL,  -- latency of the generation in nanoseconds
    input_tokens    BIGINT DEFAULT NULL,
    output_tokens   BIGINT DEFAULT NULL,
    total_tokens    BIGINT DEFAULT NULL,
    token_usage     BLOB DEFAULT NULL,
    api_cost        REAL DEFAULT NULL,
    energy_cost     REAL DEFAULT NULL,
    energy_usage    BLOB DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Many-to-many association between generations and media files. This represents any
-- non-text input (attachments) to the generation or any non-text generated output.
-- Generally speaking, a single piece of media will be associated with a single
-- generation, except in the case of input attachments which many be associated with
-- multiple generations.
CREATE TABLE IF NOT EXISTS generation_media (
    generation_id   BLOB NOT NULL,
    media_id        BLOB NOT NULL,
    is_output       BOOLEAN NOT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (generation_id, media_id)
);

-- An experiment is a fixed configuration of a task that is used to evaluate its
-- performance. Experiments are associated with a single task and represent a single
-- horizon configuration to execute AI model generations. Experiments can be "promoted"
-- into a production state by creating a task version record associated with the
-- experiment.
CREATE TABLE IF NOT EXISTS experiments (
    id                  BLOB PRIMARY KEY,
    name                TEXT NOT NULL,
    slug                TEXT UNIQUE NOT NULL,
    status              TEXT,
    task_id             BLOB NOT NULL,
    usage_id            BLOB DEFAULT NULL,
    model_id            BLOB NOT NULL,
    input_type          TEXT NOT NULL,
    input_modality      SMALLINT NOT NULL,
    input_schema_id     BLOB DEFAULT NULL,
    output_type         TEXT NOT NULL,
    output_modality     SMALLINT NOT NULL,
    output_schema_id    BLOB DEFAULT NULL,
    renderer            TEXT DEFAULT 'go',
    prompts             BLOB DEFAULT '[]',
    parameters          BLOB DEFAULT '{}',
    created             DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified            DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Schema objects or references that define the data representation of model input and
-- outputs. These are generally JSON schemas and are passed directly to the models.
CREATE TABLE IF NOT EXISTS schemas (
    id              BLOB PRIMARY KEY,
    name            TEXT NOT NULL,
    slug            TEXT UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    strict          BOOLEAN DEFAULT NULL,
    mimetype        TEXT NOT NULL,
    version         TEXT NOT NULL,
    uri             TEXT DEFAULT NULL,
    data            TEXT DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Metrics are used to evaluate the performance of specific tasks. Each metric is
-- unique to a task and is evaluated independently of other metrics. Every generation
-- associated with the task can have feedback scores with the associated metric.
CREATE TABLE IF NOT EXISTS metrics (
    id              BLOB PRIMARY KEY,
    task_id         BLOB NOT NULL,
    name            TEXT NOT NULL,
    slug            TEXT UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    type            TEXT,
    widget          TEXT,
    options         BLOB DEFAULT NULL,
    max_score       REAL DEFAULT NULL,
    min_score       REAL DEFAULT NULL,
    step            REAL DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Scores are a mapping of metric ID to the score value provided by the user. A
-- Generation can have multiple scores for a single metric from multiple reviewers,
-- and a single reviewer can only provide one score per metric per generation.
CREATE TABLE IF NOT EXISTS scores (
    reviewer_id     BLOB NOT NULL, -- no fk relationship, could be user, API key, or external ID (is indexed)
    generation_id   BLOB NOT NULL,
    metric_id       BLOB NOT NULL,
    review_id       BLOB DEFAULT NULL,
    score           REAL NOT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (reviewer_id, generation_id, metric_id)
);

-- Test Cases are saved inputs that can be used to execute experiments against. They
-- are generally independent of tasks and experiments but are associated with them
-- when an experiment is conducted that utilizes the test case.
CREATE TABLE IF NOT EXISTS test_cases (
    id              BLOB PRIMARY KEY,
    title           TEXT NOT NULL,
    description     TEXT DEFAULT NULL,
    golden_example  BLOB DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Test Case versions track changes across test cases. This ensures that tests cases
-- are immutable with respect to the input data and attachments, so we can identify
-- the exact input that went into an experimental generation.
CREATE TABLE IF NOT EXISTS test_case_versions (
    id              BLOB PRIMARY KEY,
    version         INTEGER DEFAULT 1 NOT NULL,
    test_case_id    BLOB NOT NULL,
    input_data      BLOB DEFAULT NULL,
    input_type      TEXT NOT NULL,
    generation_id   BLOB DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(test_case_id, version)
);

-- Test Case Attachments are files that are associated with a test case. This is a
-- many-to-many association because a test case can have multiple attachments and an
-- attachment can be associated with multiple test cases.
CREATE TABLE IF NOT EXISTS test_case_attachments (
    test_case_version_id BLOB NOT NULL,
    media_id             BLOB NOT NULL,
    created              DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (test_case_version_id, media_id)
);

-- Test Cases can be associated with multiple tasks in a many-to-many relationship.
CREATE TABLE IF NOT EXISTS task_test_cases (
    task_id         BLOB NOT NULL,
    test_case_id    BLOB NOT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (task_id, test_case_id)
);

-- Test Cases can be associated with multiple experiments in a many-to-many
-- relationship. This table is also used to associate generations with experiments and
-- the input (the test case) that generated the output.
CREATE TABLE IF NOT EXISTS experiment_test_cases (
    experiment_id           BLOB NOT NULL,
    test_case_version_id    BLOB NOT NULL,
    generation_id           BLOB DEFAULT NULL,
    created                 DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (experiment_id, test_case_version_id)
);

-- Media is a table that stores metadata of files such as images, videos, audio, PDFs,
-- etc. that are associated with generations, test cases, or other entities. The files
-- themselves are stored in a separate blob storage system.
CREATE TABLE IF NOT EXISTS media (
    id              BLOB PRIMARY KEY,
    name            TEXT NOT NULL,
    description     TEXT DEFAULT NULL,
    uri             TEXT NOT NULL,
    content_type    TEXT NOT NULL,
    file_size       BIGINT NOT NULL,
    checksum        BLOB UNIQUE NULLS NOT DISTINCT,
    created_by      BLOB DEFAULT NULL,
    converted_from  BLOB DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

 -- Users are an Endeavor-specific profile table that is used to store user-specific
 -- settings and reviewer information. Users are not used for authentication, but are
 -- cached and updated with authentication information from Quarterdeck, particularly
 -- with the user's ID, name, and email address.
CREATE TABLE IF NOT EXISTS users (
    id              BLOB PRIMARY KEY,
    name            TEXT NOT NULL,
    email           TEXT UNIQUE NOT NULL,
    avatar          TEXT DEFAULT NULL,
    cached          DATETIME DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Reviews are requests for feedback from a specific user. Reviews do not necessarily
-- contain feedback, but are used to track the status of a review request. Note that
-- percent complete and next case are calculated from the scores and experiment test
-- cases tables and do not need to be stored in the reviews table.
CREATE TABLE IF NOT EXISTS reviews (
    id              BLOB PRIMARY KEY,
    experiment_id   BLOB NOT NULL,
    user_id         BLOB NOT NULL,
    status          TEXT DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(experiment_id, user_id)
);

/*
 * Add Foreign Key Relationships
 * Added after table creation to avoid circular dependency issues.
 */

-- Usage is a cached computation and when it is recomputed it is deleted and set to null.
ALTER TABLE providers
    ADD CONSTRAINT fk_providers_usage FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL;

-- NOTE: if a provider is deleted we cannot delete any models that are associated with
-- a task or experiment. This means that any unassociated provider models must be
-- deleted manually; deleting a provider means the model provider will be set to null
-- and the model will no longer be associated with the provider (or usable).
-- Licenses are nullable, so when a license is deleted it is set to null on the model.
-- Usage is a cached computation and when it is recomputed it is deleted and set to null.
ALTER TABLE models
    ADD CONSTRAINT fk_models_provider FOREIGN KEY (provider_id) REFERENCES providers(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_models_license FOREIGN KEY (license_id) REFERENCES licenses(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_models_usage FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL;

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
    ADD CONSTRAINT fk_task_versions_usage FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE CASCADE;

-- Task environments are a many-to-many association between task versions and environments.
-- The provider on the task_environment overrides the default provider for the environment.
-- If the provider is deleted, the task_environment provider will be set to null so that
-- the default provider for the environment can be used.
ALTER TABLE task_environments
    ADD CONSTRAINT fk_task_environments_task_version FOREIGN KEY (task_version_id) REFERENCES task_versions(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_task_environments_environment FOREIGN KEY (environment_id) REFERENCES environments(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_task_environments_provider FOREIGN KEY (provider_id) REFERENCES providers(id) ON DELETE SET NULL;

-- Generations can only be associated with a task version or an experiment, but not both.
-- Task versions and experiments cannot be deleted so long as they have generations because
-- then we will lose the information about how the generations were created (restrict).
ALTER TABLE generations
    ADD CONSTRAINT fk_generations_task_version FOREIGN KEY (task_version_id) REFERENCES task_versions(id) ON DELETE RESTRICT,
    ADD CONSTRAINT fk_generations_experiment FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE RESTRICT,
    ADD CONSTRAINT ck_generations_task_version_or_experiment CHECK (task_version_id IS NULL OR experiment_id IS NULL);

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

