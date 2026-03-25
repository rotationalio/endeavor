-- Notification table for user notifications.
BEGIN;

CREATE TABLE IF NOT EXISTS notifications (
    id              BYTEA PRIMARY KEY,
    sender_id       BYTEA NOT NULL,
    recipient_id    BYTEA NOT NULL,
    title           VARCHAR(255) NOT NULL,
    message         TEXT NOT NULL,
    subject         VARCHAR(255) NOT NULL,
    subject_id      BYTEA NOT NULL,
    type            VARCHAR(255) NOT NULL,
    is_read         BOOLEAN DEFAULT FALSE NOT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- index the subject id column for faster lookups
CREATE INDEX IF NOT EXISTS idx_notifications_subject_id ON notifications(subject_id);

COMMIT;