-- Add computed metrics
BEGIN;

-- Computed metrics are computed by the system rather than provided by the users. These
-- metrics are stored with fixed ULIDs here so they can be retrieved by reference in
-- code.
CREATE TABLE IF NOT EXISTS computed_metrics (
    id              BYTEA PRIMARY KEY,
    name            VARCHAR(255) NOT NULL,
    description     TEXT DEFAULT '',
    type            VARCHAR(16) NOT NULL UNIQUE,
    widget          VARCHAR(16) NOT NULL,
    options         JSONB DEFAULT NULL,
    max_score       NUMERIC(20,10) DEFAULT NULL,
    min_score       NUMERIC(20,10) DEFAULT NULL,
    step            NUMERIC(20,10) DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Insert default computed metrics
INSERT INTO computed_metrics (id, name, description, type, widget) VALUES
    (decode('0199c0025425930fa4fdc5cf07feb582', 'hex'), 'Flesch-Kincaid Grade Level', 'The Flesch-Kincaid Grade Level is a readability score that corresponds to the U.S. grade level required to understand the text. A lower score indicates easier readability, while a higher score indicates difficult to understand text.', 'grade-level', '0'),
    (decode('0199c00292a6b6f3f4a9574c85480585', 'hex'), 'Flesch-Kincaid Reading Ease', 'The Flesch-Kincaid Reading Ease is a readability score that indicates how easy or difficult a text is to read. The score ranges from 0 to 100, with higher scores indicating easier readability.', 'reading-ease', '0');

CREATE UNIQUE INDEX IF NOT EXISTS idx_computed_metrics_type ON computed_metrics (type);

COMMIT;