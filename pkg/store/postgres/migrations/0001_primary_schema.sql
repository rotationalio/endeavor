-- Primary schema for Endeavor's relational data storage.
BEGIN;

/*
 * Entities and Relationships
 */

-- LLMs are high-level API configurations that can be used by the inference system to
-- execute AI generations and requests. LLMs do not contain prompts or parameter
-- information, just the configuration for accessing the model.
CREATE TABLE IF NOT EXISTS llms (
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
    vocab           VARCHAR(255) DEFAULT NULL,
    input_cost      NUMERIC(20,10) DEFAULT NULL,
    output_cost     NUMERIC(20,10) DEFAULT NULL,
    tokens_rate     INTEGER DEFAULT NULL,
    requests_rate   INTEGER DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Agents are the primary container for most Endeavor objects and can be thought of as
-- a project or namespace for tasks, workflows, environments, etc.
CREATE TABLE IF NOT EXISTS agents (
    id              BYTEA PRIMARY KEY,
    name            VARCHAR(255) NOT NULL,
    slug            VARCHAR(255) UNIQUE NOT NULL,
    description     TEXT DEFAULT '',
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Tasks are the core unit of work in Endeavor and represent a specific goal or problem
-- to be solved using AI. Tasks can have multiple experiments associated with them to
-- evaluate different approaches or configurations.
CREATE TABLE IF NOT EXISTS tasks (
    id              BYTEA PRIMARY KEY,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Metrics are used to evaluate the performance of specific tasks and experiments use
-- metrics to define how to score and evaluate results.
CREATE TABLE IF NOT EXISTS metrics (
    id              BYTEA PRIMARY KEY,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Test cases are a specialized type of input to a task that are predefined to ensure
-- consistent evaluation and comparison of different experiments and configurations.
CREATE TABLE IF NOT EXISTS testcases (
    id              BYTEA PRIMARY KEY,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- An experiment is a fixed configuration of a task that is used to evaluate its
-- performance. Experiments belong to tasks and have associated runs.
CREATE TABLE IF NOT EXISTS experiments (
    id              BYTEA PRIMARY KEY,
    name            VARCHAR(255) NOT NULL,
    slug            VARCHAR(255) NOT NULL,
    status          VARCHAR(16)  NOT NULL,
    task_id         BYTEA NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    prompts         JSONB DEFAULT '[]'::JSONB,
    model_params    JSONB DEFAULT '{}'::JSONB,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- A run is a single execution of an experiment with respect to a defined set of
-- test cases and their versions. Runs belong to experiments and although an experiment
-- can have multiple runs, generally only the last run is used by the experiment.
CREATE TABLE IF NOT EXISTS experiment_runs (
    id              BYTEA PRIMARY KEY,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
)

-- A generation is the output produced by an LLM. It can be text or an image, or
-- any other type of content that an LLM can generate. Generations are created from
-- test cases during the experimental process and are also produced via the API when
-- tasks are promoted to production.
CREATE TABLE IF NOT EXISTS generations (
    id              BYTEA PRIMARY KEY,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Reviews are requests for feedback from a specific user. Reviews do not necessarily
-- contain feedback, but are used to track the status of a review request.
CREATE TABLE IF NOT EXISTS reviews (
    id              BYTEA PRIMARY KEY,
    experiment_id   BYTEA NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    user_id         BYTEA NOT NULL,
    status          VARCHAR(16) NOT NULL,
    next_case       BYTEA DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Feedback is the core of the evaluation system in Endeavor and represents user scores
-- to specific metrics for a given generation. Feedback can be associated with a
-- generation in a stand alone fashion, or can be part of a review, experiment, or run.
CREATE TABLE IF NOT EXISTS feedback (
    id              BYTEA PRIMARY KEY,
    generation_id   BYTEA NOT NULL,
    user_id         BYTEA NOT NULL,
    experiment_id   BYTEA DEFAULT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    testcase_id     BYTEA DEFAULT NULL,
    review_id       BYTEA DEFAULT NULL REFERENCES reviews(id) ON DELETE CASCADE,
    run_id          BYTEA DEFAULT NULL REFERENCES experiment_runs(id) ON DELETE CASCADE,
    scores          JSONB DEFAULT '{}'::JSONB,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMIT;