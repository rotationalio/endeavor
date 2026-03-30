-- Notification table for user notifications.
BEGIN;

CREATE TABLE IF NOT EXISTS notifications (
    id              BYTEA PRIMARY KEY,
    sender_id       BYTEA DEFAULT NULL,
    recipient_id    BYTEA NOT NULL,
    type            VARCHAR(32) NOT NULL,
    title           VARCHAR(255) NOT NULL,
    message         TEXT NOT NULL,
    is_read         BOOLEAN DEFAULT FALSE NOT NULL,
    reference       VARCHAR(32) DEFAULT NULL,
    reference_id    BYTEA DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Create foreign key constraints to the users table for the sender and recipient columns
-- NOTE: this replaces the need for an index on the send and recipient ids
ALTER TABLE notifications
    ADD CONSTRAINT fk_notifications_sender FOREIGN KEY (sender_id) REFERENCES users(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_notifications_recipient FOREIGN KEY (recipient_id) REFERENCES users(id) ON DELETE CASCADE;

-- The reference_id column is a generic object reference to another table in the database.
-- The reference column specifies which table to perform the reference lookup on.
CREATE INDEX IF NOT EXISTS idx_notifications_reference ON notifications(reference, reference_id);

COMMIT;