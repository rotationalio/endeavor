-- Primary schema for Endeavor's relational data storage.
BEGIN;

/*
 * Entities and Relationships
 */

 -- Users are an Endeavor-specific profile table that is used to store user-specific
 -- settings and reviewer information. Users are not used for authentication, but are
 -- cached and updated with authentication information from Quarterdeck, particularly
 -- with the user's ID, name, and email address.
CREATE TABLE IF NOT EXISTS users_v1 (
    id              BYTEA PRIMARY KEY,
    name            VARCHAR(255) NOT NULL,
    email           VARCHAR(255) UNIQUE NOT NULL,
    avatar          VARCHAR(255) DEFAULT NULL,
    cached          TIMESTAMPTZ DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- LLMs are high-level API configurations that can be used by the inference system to
-- execute AI generations and requests. LLMs do not contain prompts or parameter
-- information, just the configuration for accessing the model.
CREATE TABLE IF NOT EXISTS llms_v1 (
    id              BYTEA PRIMARY KEY,
    name            VARCHAR(255) NOT NULL,
    slug            VARCHAR(255) UNIQUE NOT NULL,
    description     TEXT DEFAULT '',
    provider        VARCHAR(255) DEFAULT NULL,
    author          VARCHAR(255) DEFAULT NULL,
    published       DATE DEFAULT NULL,
    license         TEXT DEFAULT NULL,
    endpoint        VARCHAR(2000) NOT NULL,
    apikey_ref      VARCHAR(255) DEFAULT NULL,
    size            VARCHAR(255) DEFAULT NULL,
    vocab_size      VARCHAR(255) DEFAULT NULL,
    context_size    VARCHAR(255) DEFAULT NULL,
    input_cost      NUMERIC(15,4) DEFAULT NULL,
    output_cost     NUMERIC(15,4) DEFAULT NULL,
    tokens_rate     INTEGER DEFAULT NULL,
    requests_rate   INTEGER DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Agents are the primary container for most Endeavor objects and can be thought of as
-- a project or namespace for tasks, workflows, environments, etc.
CREATE TABLE IF NOT EXISTS agents_v1 (
    id              BYTEA PRIMARY KEY,
    name            VARCHAR(255) NOT NULL,
    slug            VARCHAR(255) UNIQUE NOT NULL,
    description     TEXT DEFAULT '',
    bao_id          BYTEA DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS business_aligned_objectives_v1 (
    id              BYTEA PRIMARY KEY,
    agent_id        BYTEA DEFAULT NULL,
    task_id         BYTEA DEFAULT NULL,
    objectives      VARCHAR(512) NOT NULL,
    status          VARCHAR(16) NOT NULL,
    kpis            JSONB DEFAULT NULL,
    end_users       TEXT[] DEFAULT NULL,
    sponsor         JSONB DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Tasks are the core unit of work in Endeavor and represent a specific goal or problem
-- to be solved using AI. Tasks can have multiple experiments associated with them to
-- evaluate different approaches or configurations.
CREATE TABLE IF NOT EXISTS tasks_v1 (
    id              BYTEA PRIMARY KEY,
    agent_id        BYTEA NOT NULL,
    name            VARCHAR(255) NOT NULL,
    slug            VARCHAR(255) UNIQUE NOT NULL,
    description     TEXT DEFAULT '',
    input_type      VARCHAR(16) NOT NULL,
    output_type     VARCHAR(16) NOT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Metrics are used to evaluate the performance of specific tasks and experiments use
-- metrics to define how to score and evaluate results.
CREATE TABLE IF NOT EXISTS metrics_v1 (
    id              BYTEA PRIMARY KEY,
    task_id         BYTEA NOT NULL,
    name            VARCHAR(255) NOT NULL,
    description     TEXT DEFAULT '',
    type            VARCHAR(16) NOT NULL,
    widget          VARCHAR(16) NOT NULL,
    options         JSONB DEFAULT NULL,
    max_score       NUMERIC(20,10) DEFAULT NULL,
    min_score       NUMERIC(20,10) DEFAULT NULL,
    step            NUMERIC(20,10) DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Test cases are a specialized type of input to a task that are predefined to ensure
-- consistent evaluation and comparison of different experiments and configurations.
CREATE TABLE IF NOT EXISTS testcases_v1 (
    id              BYTEA PRIMARY KEY,
    task_id         BYTEA NOT NULL,
    name            VARCHAR(255) NOT NULL,
    input_context   JSONB DEFAULT NULL,
    input_type      VARCHAR(16) NOT NULL,
    output_type     VARCHAR(16) NOT NULL,
    expected        TEXT DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- An experiment is a fixed configuration of a task that is used to evaluate its
-- performance. Experiments belong to tasks and have associated runs.
CREATE TABLE IF NOT EXISTS experiments_v1 (
    id              BYTEA PRIMARY KEY,
    name            VARCHAR(255) NOT NULL,
    slug            VARCHAR(255) UNIQUE NOT NULL,
    status          VARCHAR(16)  NOT NULL,
    task_id         BYTEA NOT NULL,
    llm_id          BYTEA NOT NULL,
    prompts         JSONB DEFAULT '[]'::JSONB,
    model_params    JSONB DEFAULT '{}'::JSONB,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- A run is a single execution of an experiment with respect to a defined set of
-- test cases and their versions. Runs belong to experiments and although an experiment
-- can have multiple runs, generally only the last run is used by the experiment.
CREATE TABLE IF NOT EXISTS experiment_runs_v1 (
    id                  BYTEA PRIMARY KEY,
    experiment_id       BYTEA NOT NULL,
    status              VARCHAR(16) NOT NULL,
    input_tokens        BIGINT DEFAULT NULL,
    output_tokens       BIGINT DEFAULT NULL,
    total_cost          NUMERIC(15,4) DEFAULT NULL,
    energy_cost         NUMERIC(15,4) DEFAULT NULL,
    inference_latency   BIGINT DEFAULT NULL,
    completed           INTEGER DEFAULT NULL,
    failed              INTEGER DEFAULT NULL,
    canceled            INTEGER DEFAULT NULL,
    scores              JSONB DEFAULT '{}'::JSONB,
    created             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- TestCases can be associated with multiple runs and runs can have multiple
-- test cases. This table captures that many-to-many relationship.
CREATE TABLE IF NOT EXISTS experiment_run_tasks_v1 (
    run_id          BYTEA NOT NULL,
    testcase_id     BYTEA NOT NULL,
    generation_id   BYTEA DEFAULT NULL,
    status          VARCHAR(16) NOT NULL,
    error           VARCHAR(512) DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (run_id, testcase_id)
);

-- A generation is the output produced by an LLM. It can be text or an image, or
-- any other type of content that an LLM can generate. Generations are created from
-- test cases during the experimental process and are also produced via the API when
-- tasks are promoted to production.
CREATE TABLE IF NOT EXISTS generations_v1 (
    id              BYTEA PRIMARY KEY,
    task_id         BYTEA NOT NULL,
    experiment_id   BYTEA DEFAULT NULL,
    name            VARCHAR(255) NOT NULL,
    llm_slug        VARCHAR(255) NOT NULL,
    model_params    JSONB DEFAULT '{}'::JSONB,
    rendered_prompt JSONB DEFAULT '[]'::JSONB,
    output          TEXT DEFAULT NULL,
    output_type     VARCHAR(16) NOT NULL,
    error           VARCHAR(512) DEFAULT NULL,
    input_tokens    BIGINT DEFAULT NULL,
    output_tokens   BIGINT DEFAULT NULL,
    total_tokens    BIGINT DEFAULT NULL,
    inference_start TIMESTAMPTZ DEFAULT NULL,
    latency         BIGINT DEFAULT NULL,
    api_cost        NUMERIC(15,4) DEFAULT NULL,
    energy_cost     NUMERIC(15,4) DEFAULT NULL,
    scores          JSONB DEFAULT '{}'::JSONB,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Generation comments are user provided notes and feedback on a specific generation.
CREATE TABLE IF NOT EXISTS generation_comments_v1 (
    id              BYTEA PRIMARY KEY,
    generation_id   BYTEA NOT NULL,
    user_id         BYTEA NOT NULL,
    content         TEXT NOT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Reviews are requests for feedback from a specific user. Reviews do not necessarily
-- contain feedback, but are used to track the status of a review request.
CREATE TABLE IF NOT EXISTS reviews_v1 (
    id              BYTEA PRIMARY KEY,
    experiment_id   BYTEA NOT NULL,
    user_id         BYTEA NOT NULL,
    status          VARCHAR(16) NOT NULL,
    next_case       BYTEA DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(experiment_id, user_id)
);

-- Feedback is the core of the evaluation system in Endeavor and represents user scores
-- to specific metrics for a given generation. Feedback can be associated with a
-- generation in a stand alone fashion, or can be part of a review, experiment, or run.
CREATE TABLE IF NOT EXISTS feedback_v1 (
    id              BYTEA PRIMARY KEY,
    generation_id   BYTEA NOT NULL,
    user_id         BYTEA NOT NULL,
    experiment_id   BYTEA DEFAULT NULL,
    testcase_id     BYTEA DEFAULT NULL,
    review_id       BYTEA DEFAULT NULL,
    run_id          BYTEA DEFAULT NULL,
    scores          JSONB DEFAULT '{}'::JSONB,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(generation_id, user_id)
);


/*
 * Add Foreign Key Relationships
 * Added after table creation to avoid circular dependency issues.
 */

ALTER TABLE agents_v1 ADD CONSTRAINT fk_agents_bao
    FOREIGN KEY (bao_id) REFERENCES business_aligned_objectives_v1(id) ON DELETE SET NULL;

ALTER TABLE business_aligned_objectives_v1
    ADD CONSTRAINT fk_bao_agent FOREIGN KEY (agent_id) REFERENCES agents_v1(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_bao_task FOREIGN KEY (task_id) REFERENCES tasks_v1(id) ON DELETE CASCADE;

ALTER TABLE tasks_v1 ADD CONSTRAINT fk_tasks_agent
    FOREIGN KEY (agent_id) REFERENCES agents_v1(id) ON DELETE CASCADE;

ALTER TABLE metrics_v1 ADD CONSTRAINT fk_metrics_task
    FOREIGN KEY (task_id) REFERENCES tasks_v1(id) ON DELETE CASCADE;

ALTER TABLE testcases_v1 ADD CONSTRAINT fk_testcases_task
    FOREIGN KEY (task_id) REFERENCES tasks_v1(id) ON DELETE CASCADE;

ALTER TABLE experiments_v1
    ADD CONSTRAINT fk_experiments_task FOREIGN KEY (task_id) REFERENCES tasks_v1(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_experiments_llm FOREIGN KEY (llm_id) REFERENCES llms_v1(id) ON DELETE RESTRICT;

ALTER TABLE experiment_runs_v1 ADD CONSTRAINT fk_experiment_runs_experiment
    FOREIGN KEY (experiment_id) REFERENCES experiments_v1(id) ON DELETE CASCADE;

ALTER TABLE experiment_run_tasks_v1
    ADD CONSTRAINT fk_experiment_run_tasks_run FOREIGN KEY (run_id) REFERENCES experiment_runs_v1(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_experiment_run_tasks_testcase FOREIGN KEY (testcase_id) REFERENCES testcases_v1(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_experiment_run_tasks_generation FOREIGN KEY (generation_id) REFERENCES generations_v1(id) ON DELETE SET NULL;

ALTER TABLE generations_v1
    ADD CONSTRAINT fk_generations_task FOREIGN KEY (task_id) REFERENCES tasks_v1(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_generations_experiment FOREIGN KEY (experiment_id) REFERENCES experiments_v1(id) ON DELETE CASCADE;

ALTER TABLE generation_comments_v1
    ADD CONSTRAINT fk_generation_comments_generation FOREIGN KEY (generation_id) REFERENCES generations_v1(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_generation_comments_user FOREIGN KEY (user_id) REFERENCES users_v1(id) ON DELETE RESTRICT;

ALTER TABLE reviews_v1
    ADD CONSTRAINT fk_reviews_experiment FOREIGN KEY (experiment_id) REFERENCES experiments_v1(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_reviews_user FOREIGN KEY (user_id) REFERENCES users_v1(id) ON DELETE CASCADE;

ALTER TABLE feedback_v1
    ADD CONSTRAINT fk_feedback_generation FOREIGN KEY (generation_id) REFERENCES generations_v1(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_feedback_user FOREIGN KEY (user_id) REFERENCES users_v1(id) ON DELETE RESTRICT,
    ADD CONSTRAINT fk_feedback_experiment FOREIGN KEY (experiment_id) REFERENCES experiments_v1(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_feedback_testcase FOREIGN KEY (testcase_id) REFERENCES testcases_v1(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_feedback_review FOREIGN KEY (review_id) REFERENCES reviews_v1(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_feedback_run FOREIGN KEY (run_id) REFERENCES experiment_runs_v1(id) ON DELETE SET NULL;

COMMIT;
