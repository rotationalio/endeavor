-- Primary schema for Endeavor's relational data storage of AI agents and operations.

/*
 * Table Definitions and Entities
 * Fresh databases have no rows, so foreign keys are disabled for CREATE TABLE
 * ordering flexibility, then re-enabled before the migration finishes.
 */

PRAGMA foreign_keys=OFF;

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
    auth_type       TEXT,
    credentials     BLOB DEFAULT NULL,
    extra           TEXT DEFAULT NULL,
    usage_id        BLOB DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL,
    FOREIGN KEY (credentials) REFERENCES coffer_secrets(id) ON DELETE CASCADE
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
    input_cost      REAL DEFAULT NULL,
    output_cost     REAL DEFAULT NULL,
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
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (provider_id) REFERENCES providers(id) ON DELETE SET NULL,
    FOREIGN KEY (license_id) REFERENCES licenses(id) ON DELETE SET NULL,
    FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL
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
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE,
    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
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
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (bao_id) REFERENCES business_aligned_objectives(id) ON DELETE SET NULL,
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
    provider_id     BLOB NOT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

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
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE RESTRICT,
    FOREIGN KEY (bao_id) REFERENCES business_aligned_objectives(id) ON DELETE SET NULL,
    FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL
);

-- Metrics are used to evaluate the performance of specific tasks.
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
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
);

-- An experiment is a fixed configuration of a task that is used to evaluate its
-- performance.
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
    modified            DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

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
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
    FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE SET NULL,
    FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE CASCADE
);

-- Task Environments are a many-to-many association between task versions and environments.
CREATE TABLE IF NOT EXISTS task_environments (
    task_version_id BLOB NOT NULL,
    environment_id  BLOB NOT NULL,
    provider_id     BLOB DEFAULT NULL,
    is_deprecated   BOOLEAN DEFAULT FALSE,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (task_version_id, environment_id),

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
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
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
    checksum        BLOB NOT NULL UNIQUE,
    created_by      BLOB DEFAULT NULL,
    converted_from  BLOB DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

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
    prompt          TEXT DEFAULT NULL,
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
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (task_version_id) REFERENCES task_versions(id) ON DELETE RESTRICT,
    FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE RESTRICT,
    CHECK (task_version_id IS NULL OR experiment_id IS NULL)
);

-- Many-to-many association between generations and media files.
CREATE TABLE IF NOT EXISTS generation_media (
    generation_id   BLOB NOT NULL,
    media_id        BLOB NOT NULL,
    is_output       BOOLEAN NOT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (generation_id, media_id),

    FOREIGN KEY (generation_id) REFERENCES generations(id) ON DELETE CASCADE,
    FOREIGN KEY (media_id) REFERENCES media(id) ON DELETE RESTRICT
);

-- Test Cases are saved inputs that can be used to execute experiments against.
CREATE TABLE IF NOT EXISTS test_cases (
    id              BLOB PRIMARY KEY,
    title           TEXT NOT NULL,
    description     TEXT DEFAULT NULL,
    golden_example  BLOB DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (golden_example) REFERENCES generations(id) ON DELETE SET NULL
);

-- Test Case versions track changes across test cases.
CREATE TABLE IF NOT EXISTS test_case_versions (
    id              BLOB PRIMARY KEY,
    version         INTEGER DEFAULT 1 NOT NULL,
    test_case_id    BLOB NOT NULL,
    input_data      BLOB DEFAULT NULL,
    input_type      TEXT NOT NULL,
    generation_id   BLOB DEFAULT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(test_case_id, version),

    FOREIGN KEY (test_case_id) REFERENCES test_cases(id) ON DELETE CASCADE,
    FOREIGN KEY (generation_id) REFERENCES generations(id) ON DELETE SET NULL
);

-- Test Case Attachments are files that are associated with a test case.
CREATE TABLE IF NOT EXISTS test_case_attachments (
    test_case_version_id BLOB NOT NULL,
    media_id             BLOB NOT NULL,
    created              DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (test_case_version_id, media_id),

    FOREIGN KEY (test_case_version_id) REFERENCES test_case_versions(id) ON DELETE CASCADE,
    FOREIGN KEY (media_id) REFERENCES media(id) ON DELETE RESTRICT
);

-- Test Cases can be associated with multiple tasks in a many-to-many relationship.
CREATE TABLE IF NOT EXISTS task_test_cases (
    task_id         BLOB NOT NULL,
    test_case_id    BLOB NOT NULL,
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (task_id, test_case_id),

    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
    FOREIGN KEY (test_case_id) REFERENCES test_cases(id) ON DELETE CASCADE
);

-- Test Cases can be associated with multiple experiments in a many-to-many relationship.
CREATE TABLE IF NOT EXISTS experiment_test_cases (
    experiment_id           BLOB NOT NULL,
    test_case_version_id    BLOB NOT NULL,
    generation_id           BLOB DEFAULT NULL,
    created                 DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (experiment_id, test_case_version_id),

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
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(experiment_id, user_id),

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
    created         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (reviewer_id, generation_id, metric_id),

    FOREIGN KEY (generation_id) REFERENCES generations(id) ON DELETE CASCADE,
    FOREIGN KEY (metric_id) REFERENCES metrics(id) ON DELETE CASCADE,
    FOREIGN KEY (review_id) REFERENCES reviews(id) ON DELETE CASCADE
);

PRAGMA foreign_keys=ON;

/*
 * Indexes
 */

CREATE INDEX IF NOT EXISTS idx_scores_reviewer ON scores(reviewer_id);
CREATE INDEX IF NOT EXISTS idx_media_content_type ON media(content_type);
