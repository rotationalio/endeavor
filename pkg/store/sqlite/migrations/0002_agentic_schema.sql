-- Primary schema for Endeavor's relational data storage of AI agents and operations.

/*
 * Table Definitions and Entities
 * Fresh databases have no rows, so foreign keys are disabled for CREATE TABLE
 * ordering flexibility, then re-enabled before the migration finishes.
 */

-- Usage is a statistical summary of the usage information for a task (aggregated
-- across all task versions) or a specific task version. See the go.rtnl.ai/x/stats
-- package for more information on how these summaries are stored in a database.
CREATE TABLE IF NOT EXISTS usage (
    id              BLOB PRIMARY KEY,
    invocations     INTEGER NOT NULL DEFAULT 0,
    errors          INTEGER NOT NULL DEFAULT 0,
    latency         BLOB NOT NULL,
    input_tokens    BLOB NOT NULL,
    output_tokens   BLOB NOT NULL,
    total_tokens    BLOB NOT NULL,
    api_cost        BLOB NOT NULL,
    energy_cost     BLOB NOT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

-- Licenses are the legal agreements that models are subject to.
CREATE TABLE IF NOT EXISTS model_licenses (
    id              BLOB PRIMARY KEY,
    name            TEXT NOT NULL,
    slug            TEXT UNIQUE NOT NULL,
    license         TEXT DEFAULT NULL,
    category        TEXT,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

-- Model Governance Policies are used to enforce restrictions on what models can be
-- used in the Endeavor system. These fields should be able to match against model
-- catalog responses and models in the database.
CREATE TABLE IF NOT EXISTS model_governance_policies (
    id              BLOB PRIMARY KEY,
    provider_id     BLOB DEFAULT NULL,
    name            TEXT NOT NULL,
    description     TEXT DEFAULT NULL,
    policy_type     TEXT,
    constraints     BLOB NOT NULL,
    active          BOOLEAN NOT NULL DEFAULT TRUE,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),

    FOREIGN KEY (provider_id) REFERENCES providers(id) ON DELETE SET NULL
);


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
    provider_type   TEXT,
    endpoint        TEXT NOT NULL,
    api_type        TEXT,
    catalog_url     TEXT NOT NULL,
    catalog_cached  DATETIME DEFAULT NULL,
    extra           TEXT DEFAULT NULL,
    usage_id        BLOB DEFAULT NULL,
    status          TEXT NOT NULL DEFAULT 'unknown',
    is_default      BOOLEAN NOT NULL DEFAULT FALSE,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),

    -- Usage is a cached computation and when it is recomputed it is deleted and set to null.
    FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL
);

-- Provider credentials junction table with full credential linkage and metadata
CREATE TABLE IF NOT EXISTS provider_credentials (
    provider_id     BLOB NOT NULL,
    secret_id       BLOB NOT NULL,
    name            TEXT NOT NULL,
    auth_type       TEXT NOT NULL DEFAULT 'unknown',
    is_default      BOOLEAN NOT NULL DEFAULT FALSE,
    self_hosted     BOOLEAN NOT NULL DEFAULT FALSE,
    last_used       DATETIME DEFAULT NULL,
    status          TEXT NOT NULL DEFAULT 'unknown',
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY (provider_id, secret_id),

    -- Provider deletions cascade to all associated provider credentials.
    -- Secret deletions are restricted to prevent orphaned credentials.
    FOREIGN KEY (provider_id) REFERENCES providers(id) ON DELETE CASCADE,
    FOREIGN KEY (secret_id) REFERENCES coffer_secrets(id) ON DELETE RESTRICT
);

-- Models are the specific instances of LLMs, VLMs, and other AI services that providers
-- offer. Models are used by tasks to perform inferences and AI generations.
CREATE TABLE IF NOT EXISTS models (
    id              BLOB PRIMARY KEY,
    provider_id     BLOB DEFAULT NULL,
    name            TEXT NOT NULL,
    slug            TEXT NOT NULL,
    description     TEXT DEFAULT NULL,
    links           BLOB DEFAULT NULL,
    author          TEXT DEFAULT NULL,
    published       DATETIME DEFAULT NULL,
    license_id      BLOB DEFAULT NULL,
    input_modality  SMALLINT DEFAULT NULL,
    output_modality SMALLINT DEFAULT NULL,
    architecture    BLOB DEFAULT NULL,
    size            TEXT DEFAULT NULL,
    context_size    INTEGER DEFAULT NULL,
    parameters      BLOB DEFAULT NULL,
    pricing         BLOB DEFAULT NULL,
    input_cost      REAL DEFAULT NULL, -- USD per input token
    output_cost     REAL DEFAULT NULL, -- USD per output token
    tpm_limit       INTEGER DEFAULT NULL,
    rpm_limit       INTEGER DEFAULT NULL,
    limits          BLOB DEFAULT NULL,
    is_moderated    BOOLEAN DEFAULT NULL,
    energy_usage    BLOB DEFAULT NULL,
    api_type        TEXT,
    endpoint        TEXT DEFAULT NULL,
    auth_type       TEXT,
    credentials     BLOB DEFAULT NULL,
    usage_id        BLOB DEFAULT NULL,
    restricted      BOOLEAN DEFAULT FALSE,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),

    UNIQUE (provider_id, slug),

    -- NOTE: if a provider is deleted we cannot delete any models that are associated with
    -- a task or experiment. This means that any unassociated provider models must be
    -- deleted manually; deleting a provider means the model provider will be set to null
    -- and the model will no longer be associated with the provider (or usable).
    -- Licenses are nullable, so when a license is deleted it is set to null on the model.
    -- Usage is a cached computation and when it is recomputed it is deleted and set to null.
    -- Credentials are restricted from deletion when a model is associated with them.
    FOREIGN KEY (provider_id) REFERENCES providers(id) ON DELETE SET NULL,
    FOREIGN KEY (license_id) REFERENCES model_licenses(id) ON DELETE SET NULL,
    FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL,
    FOREIGN KEY (credentials) REFERENCES coffer_secrets(id) ON DELETE RESTRICT
);

-- Associates governance policies with models that causes them to be restricted.
-- A model becomes unrestricted when all of the policies that restrict it are removed.
CREATE TABLE IF NOT EXISTS model_restrictions (
    model_id        BLOB NOT NULL,
    policy_id       BLOB NOT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY (model_id, policy_id),

    -- If a model is deleted, all of its restrictions are also deleted (cascade).
    -- If a policy is deleted, all of the models that are restricted by it are also unrestricted (cascade).
    FOREIGN KEY (model_id) REFERENCES models(id) ON DELETE CASCADE,
    FOREIGN KEY (policy_id) REFERENCES model_governance_policies(id) ON DELETE CASCADE
);

-- Schema objects or references that define the data representation of model input and
-- outputs. These are generally JSON schemas and are passed directly to the models.
CREATE TABLE IF NOT EXISTS schemas (
    id              BLOB PRIMARY KEY,
    name            TEXT NOT NULL,
    slug            TEXT UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    strict          BOOLEAN DEFAULT NULL,
    mime_type       TEXT NOT NULL,
    version         TEXT NOT NULL,
    uri             TEXT DEFAULT NULL,
    data            TEXT DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

-- Business Aligned Objectives (BAOs) are used to align the agent with non-technical
-- goals and metrics.
CREATE TABLE IF NOT EXISTS business_aligned_objectives (
    id              BLOB PRIMARY KEY,
    agent_id        BLOB DEFAULT NULL,
    task_id         BLOB DEFAULT NULL,
    workflow_id     BLOB DEFAULT NULL,
    objectives      TEXT NOT NULL,
    kpis            BLOB DEFAULT NULL,
    end_users       BLOB DEFAULT NULL,
    sponsor         BLOB DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),

    -- BAO can only be associated with exactly one agent, task, or workflow (3 way XOR).
    CHECK ((agent_id IS NOT NULL) + (task_id IS NOT NULL) + (workflow_id IS NOT NULL) = 1),

    -- BAO Foreign Key Relationships (excluding workflows, which will be handled in the
    -- migration that the workflow feature is added to Endeavor). BAOs have cyclical
    -- relationships to different other models and tables so their constraints are
    -- deferrable to ensure no constraints are violated on update or insert.
    -- A BAO can only be associated with either an Agent, a Task, or a Workflow but not both.
    FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE,
    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE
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
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),

    -- BAOs are nullable, so when a BAO is deleted it is set to null on the agent.
    -- Usage is a cached computation and when it is recomputed it is deleted and set to null.
    FOREIGN KEY (bao_id) REFERENCES business_aligned_objectives(id) ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE,
    FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL
);

-- Environments are used to group deployed task versions according to a specific
-- execution pattern (e.g. staging vs. production), a specific provider, a different
-- region, or a different version set of the available tasks.
CREATE TABLE IF NOT EXISTS environments (
    id              BLOB PRIMARY KEY,
    name            TEXT NOT NULL,
    slug            TEXT UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    version         TEXT DEFAULT NULL,
    region          INTEGER DEFAULT NULL,
    provider_id     BLOB DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),

    -- The environment provider is the default provider. If an environment_task does not
    -- specify a provider, it will use the default provider and error if the default
    -- provider does not provide the required model.
    -- If an environment has a default provider, the provider cannot be deleted (restrict).
    FOREIGN KEY (provider_id) REFERENCES providers(id) ON DELETE RESTRICT
);

-- Tasks are the core unit of work in Endeavor and represent a specific goal or problem
-- to be solved using AI.
CREATE TABLE IF NOT EXISTS tasks (
    id              BLOB PRIMARY KEY,
    agent_id        BLOB NOT NULL,
    bao_id          BLOB DEFAULT NULL,
    usage_id        BLOB DEFAULT NULL,
    name            TEXT NOT NULL,
    slug            TEXT UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    status          TEXT DEFAULT 'draft',
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),

    -- Agents cannot be deleted if they have tasks associated with them (restrict) so to
    -- delete an agent, all of its tasks must be deleted first.
    -- BAOs are nullable, so when a BAO is deleted it is set to null on the agent.
    -- Usage is a cached computation and when it is recomputed it is deleted and set to null.
    FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE RESTRICT,
    FOREIGN KEY (bao_id) REFERENCES business_aligned_objectives(id) ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE,
    FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL
);

-- Metrics are used to evaluate the performance of specific tasks.
CREATE TABLE IF NOT EXISTS metrics (
    id              BLOB PRIMARY KEY,
    task_id         BLOB NOT NULL,
    name            TEXT NOT NULL,
    slug            TEXT UNIQUE NOT NULL,
    description     TEXT DEFAULT NULL,
    icon            TEXT DEFAULT NULL,
    scoring         TEXT,
    widget          TEXT,
    options         BLOB DEFAULT NULL,
    max_score       REAL DEFAULT NULL,
    min_score       REAL DEFAULT NULL,
    step            REAL DEFAULT NULL,
    is_system       BOOLEAN DEFAULT FALSE,
    system_id       INTEGER DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),

    -- If a task is deleted, all of its metrics are also deleted (cascade).
    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
);

-- An experiment is a fixed configuration of a task that is used to evaluate its
-- performance.
CREATE TABLE IF NOT EXISTS experiments (
    id                  BLOB PRIMARY KEY,
    name                TEXT NOT NULL,
    slug                TEXT UNIQUE NOT NULL,
    description         TEXT DEFAULT NULL,
    status              TEXT,
    task_id             BLOB NOT NULL,
    usage_id            BLOB DEFAULT NULL,
    model_id            BLOB NOT NULL,
    context_type        TEXT NOT NULL,
    input_types         BLOB DEFAULT NULL,
    input_modality      SMALLINT NOT NULL,
    input_schema_id     BLOB DEFAULT NULL,
    output_types        BLOB DEFAULT NULL,
    output_modality     SMALLINT NOT NULL,
    output_schema_id    BLOB DEFAULT NULL,
    renderer            TEXT DEFAULT 'go',
    prompts             BLOB DEFAULT '[]',
    parameters          BLOB DEFAULT '{}',
    created             DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified            DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),

    -- If a task is deleted, all of its experiments are also deleted (cascade).
    -- Usage is a cached computation and when it is recomputed it is deleted and set to null.
    -- If a model is associated with an experiment, it cannot be deleted (restrict)
    -- If a schema is associated with an experiment, it cannot be deleted (restrict)
    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
    FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL,
    FOREIGN KEY (model_id) REFERENCES models(id) ON DELETE RESTRICT,
    FOREIGN KEY (input_schema_id) REFERENCES schemas(id) ON DELETE RESTRICT,
    FOREIGN KEY (output_schema_id) REFERENCES schemas(id) ON DELETE RESTRICT
);

-- Task Versions are deployed versions of tasks that can be used via an API or a
-- workflow to execute generations.
CREATE TABLE IF NOT EXISTS task_versions (
    id              BLOB PRIMARY KEY,
    task_id         BLOB NOT NULL,
    experiment_id   BLOB DEFAULT NULL,
    usage_id        BLOB DEFAULT NULL,
    version         TEXT NOT NULL,
    horizon         BLOB NOT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),

    UNIQUE(task_id, version), -- ensures that a task can only have one version with a given version number.

    -- If a task is deleted, all of its task versions are also deleted (cascade).
    -- Experiments are nullable, so when an experiment is deleted it is set to null on the task version.
    -- Usage is a cached computation and when it is recomputed it is deleted and set to null.
    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
    FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE SET NULL,
    FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL
);

-- Deployed Tasks are a many-to-many association between task versions and environments.
CREATE TABLE IF NOT EXISTS deployed_tasks (
    task_version_id BLOB NOT NULL,
    environment_id  BLOB NOT NULL,
    provider_id     BLOB DEFAULT NULL,
    is_deprecated   BOOLEAN DEFAULT FALSE,
    deployed_on     DATETIME DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY (task_version_id, environment_id),

    -- The provider on the task_environment overrides the default provider for the environment.
    -- If the provider is deleted, the task_environment provider will be set to null so that
    -- the default provider for the environment can be used.
    FOREIGN KEY (task_version_id) REFERENCES task_versions(id) ON DELETE CASCADE,
    FOREIGN KEY (environment_id) REFERENCES environments(id) ON DELETE CASCADE,
    FOREIGN KEY (provider_id) REFERENCES providers(id) ON DELETE SET NULL
);

-- Users are an Endeavor-specific profile table that is used to store user-specific
-- settings and reviewer information.
CREATE TABLE IF NOT EXISTS users (
    id              BLOB PRIMARY KEY,
    name            TEXT NOT NULL,
    email           TEXT UNIQUE NOT NULL,
    avatar          TEXT DEFAULT NULL,
    cached          DATETIME DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

-- Media is a table that stores metadata of files such as images, videos, audio, PDFs,
-- etc. that are associated with generations, test cases, or other entities.
CREATE TABLE IF NOT EXISTS media (
    id              BLOB PRIMARY KEY,
    name            TEXT NOT NULL,
    description     TEXT DEFAULT NULL,
    uri             TEXT NOT NULL,
    content_type    TEXT NOT NULL,
    file_size       BIGINT NOT NULL,
    checksum        BLOB NOT NULL,
    created_by      BLOB DEFAULT NULL,
    converted_from  BLOB DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),

    -- Media is associated with a user who created it and a media that it was converted from.
    -- If a user is deleted, the media created by them is set to null (anonymous author).
    -- If a media is deleted, the media it was converted from is set to null.
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (converted_from) REFERENCES media(id) ON DELETE SET NULL
);

-- A generation is the output produced by an LLM or VLM.
CREATE TABLE IF NOT EXISTS generations (
    id              BLOB PRIMARY KEY,
    task_version_id BLOB DEFAULT NULL,
    experiment_id   BLOB DEFAULT NULL,
    title           TEXT DEFAULT NULL,
    error           TEXT DEFAULT NULL,
    context         BLOB DEFAULT NULL,
    prompt          BLOB DEFAULT NULL,
    model           BLOB DEFAULT NULL,
    input_modality  SMALLINT DEFAULT NULL,
    output_modality SMALLINT DEFAULT NULL,
    output_text     TEXT DEFAULT NULL,
    started         DATETIME DEFAULT NULL,
    latency         BIGINT DEFAULT NULL,
    input_tokens    BIGINT DEFAULT NULL,
    output_tokens   BIGINT DEFAULT NULL,
    total_tokens    BIGINT DEFAULT NULL,
    token_usage     BLOB DEFAULT NULL,
    api_cost        REAL DEFAULT NULL,
    energy_cost     REAL DEFAULT NULL,
    energy_usage    BLOB DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),

    -- Generations must belong to exactly one task version or experiment.
    -- Task versions and experiments cannot be deleted so long as they have generations because
    -- then we will lose the information about how the generations were created (restrict).
    FOREIGN KEY (task_version_id) REFERENCES task_versions(id) ON DELETE RESTRICT,
    FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE RESTRICT,
    CHECK (
        (task_version_id IS NOT NULL AND experiment_id IS NULL) OR
        (task_version_id IS NULL AND experiment_id IS NOT NULL)
    )
);

-- Many-to-many association between generations and media files.
CREATE TABLE IF NOT EXISTS generation_media (
    generation_id   BLOB NOT NULL,
    media_id        BLOB NOT NULL,
    is_output       BOOLEAN NOT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY (generation_id, media_id),

    -- If a generation is deleted, all of the media associated with that generation are also deleted (cascade).
    -- However, the media itself cannot be deleted (restrict) if it is associated with a generation.
    FOREIGN KEY (generation_id) REFERENCES generations(id) ON DELETE CASCADE,
    FOREIGN KEY (media_id) REFERENCES media(id) ON DELETE RESTRICT
);

-- Test Cases are saved inputs that can be used to execute experiments against.
CREATE TABLE IF NOT EXISTS test_cases (
    id              BLOB PRIMARY KEY,
    title           TEXT NOT NULL,
    description     TEXT DEFAULT NULL,
    golden_example  BLOB DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),

    -- Golden examples are nullable, so when a golden example is deleted it is set to null on the test case.
    FOREIGN KEY (golden_example) REFERENCES generations(id) ON DELETE SET NULL
);

-- Test Case versions track changes across test cases.
CREATE TABLE IF NOT EXISTS test_case_versions (
    id              BLOB PRIMARY KEY,
    version         INTEGER DEFAULT 1 NOT NULL,
    test_case_id    BLOB NOT NULL,
    context         BLOB DEFAULT NULL,
    context_type    TEXT NOT NULL,
    generation_id   BLOB DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    UNIQUE(test_case_id, version),

    -- If a test case is deleted, all of its test case versions are also deleted (cascade).
    -- If the test case was associated with a generation that was deleted, the test case is not deleted.
    FOREIGN KEY (test_case_id) REFERENCES test_cases(id) ON DELETE CASCADE,
    FOREIGN KEY (generation_id) REFERENCES generations(id) ON DELETE SET NULL
);

-- Test Case Attachments are files that are associated with a test case.
CREATE TABLE IF NOT EXISTS test_case_attachments (
    test_case_version_id BLOB NOT NULL,
    media_id             BLOB NOT NULL,
    created              DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY (test_case_version_id, media_id),

    -- If a test case version is deleted, all of its test case attachments are also deleted (cascade).
    -- Media associated with a test case cannot be deleted (restrict).
    FOREIGN KEY (test_case_version_id) REFERENCES test_case_versions(id) ON DELETE CASCADE,
    FOREIGN KEY (media_id) REFERENCES media(id) ON DELETE RESTRICT
);

-- Test Cases can be associated with multiple tasks in a many-to-many relationship.
CREATE TABLE IF NOT EXISTS task_test_cases (
    task_id         BLOB NOT NULL,
    test_case_id    BLOB NOT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY (task_id, test_case_id),

    -- If a task is deleted, all of its test case associations are also deleted (cascade).
    -- If a test case is deleted, all of its task associations are also deleted (cascade).
    -- This does not delete either the task or the test case themselves, just the associations.
    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
    FOREIGN KEY (test_case_id) REFERENCES test_cases(id) ON DELETE CASCADE
);

-- Test Cases can be associated with multiple experiments in a many-to-many relationship.
CREATE TABLE IF NOT EXISTS experiment_test_cases (
    experiment_id           BLOB NOT NULL,
    test_case_version_id    BLOB NOT NULL,
    generation_id           BLOB DEFAULT NULL,
    radish_id               INTEGER DEFAULT NULL,
    status                  TEXT DEFAULT 'pending',
    created                 DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified                DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY (experiment_id, test_case_version_id),

    -- If an experiment is deleted, all of its test case associations are also deleted (cascade).
    -- A test case version cannot be deleted (restrict) if it is associated with an experiment.
    -- If a generation is deleted, it is set to null (and can be regenerated if needed).
    FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE CASCADE,
    FOREIGN KEY (test_case_version_id) REFERENCES test_case_versions(id) ON DELETE RESTRICT,
    FOREIGN KEY (generation_id) REFERENCES generations(id) ON DELETE SET NULL
);

-- Reviews are requests for feedback from a specific user.
CREATE TABLE IF NOT EXISTS reviews (
    id              BLOB PRIMARY KEY,
    experiment_id   BLOB NOT NULL,
    user_id         BLOB NOT NULL,
    status          TEXT DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    UNIQUE(experiment_id, user_id),

    -- Reviews are associated with an experiment and a user.
    -- If an experiment is deleted, all of its reviews are also deleted (cascade).
    -- If a user is deleted, all of their reviews are also deleted (cascade).
    FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Scores are a mapping of metric ID to the score value provided by the user.
CREATE TABLE IF NOT EXISTS scores (
    reviewer_id     BLOB NOT NULL,
    generation_id   BLOB NOT NULL,
    metric_id       BLOB NOT NULL,
    review_id       BLOB DEFAULT NULL,
    score           REAL NOT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY (reviewer_id, generation_id, metric_id),

    -- When a review is deleted, all of the scores for that review are also deleted.
    -- This mechanism can be used to "reset" a review and start over, or to eliminate a
    -- reviewer who's reviews were incorrect, incomplete, or otherwise skewed analysis.
    FOREIGN KEY (generation_id) REFERENCES generations(id) ON DELETE CASCADE,
    FOREIGN KEY (metric_id) REFERENCES metrics(id) ON DELETE CASCADE,
    FOREIGN KEY (review_id) REFERENCES reviews(id) ON DELETE CASCADE
);

/*
 * Indexes
 */

CREATE INDEX IF NOT EXISTS idx_scores_reviewer ON scores(reviewer_id);
CREATE INDEX IF NOT EXISTS idx_media_content_type ON media(content_type);
CREATE INDEX IF NOT EXISTS idx_media_checksum ON media(checksum);

-- At most one default credential per provider.
CREATE UNIQUE INDEX IF NOT EXISTS idx_provider_credentials_default_by_provider
    ON provider_credentials(provider_id)
    WHERE is_default = TRUE;

-- At most one default provider globally.
CREATE UNIQUE INDEX IF NOT EXISTS idx_providers_default
    ON providers(is_default)
    WHERE is_default = TRUE;
