-- This schema defines user interface mechanisms for commenting on different objects
-- and sending notifications to users. These do not effect the agentic process or
-- integrations are an Endeavor-specific UX feature.

/*
 * Table Definitions and Entities
 * Tables are defined in a logical order of data dependencies.
 */

 -- Comments are stored in a single table but can be used for any object type. E.g.
 -- Comments can be associated with generations, experiments, tasks, etc.
 CREATE TABLE IF NOT EXISTS comments (
    id              BYTEA PRIMARY KEY,
    object_id       BYTEA NOT NULL,
    object_type     VARCHAR(16) NOT NULL,
    user_id         BYTEA NOT NULL,
    content         TEXT NOT NULL,
    reply_to        BYTEA DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (reply_to) REFERENCES comments(id) ON DELETE CASCADE
 );

-- Index the object id and type columns for faster lookups
CREATE INDEX IF NOT EXISTS idx_comments_object ON comments(object_type, object_id);


-- Notifications are used by the system to send specific messages to users.
CREATE TABLE IF NOT EXISTS notifications (
    id              BYTEA PRIMARY KEY,
    sender_id       BYTEA DEFAULT NULL,
    recipient_id    BYTEA NOT NULL,
    type            VARCHAR(32) NOT NULL,
    title           VARCHAR(255) NOT NULL,
    message         TEXT NOT NULL,
    is_read         BOOLEAN DEFAULT FALSE NOT NULL,
    reference_type  VARCHAR(32) DEFAULT NULL,
    reference_id    BYTEA DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (sender_id) REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (recipient_id) REFERENCES users(id) ON DELETE CASCADE
);

-- The reference_id and reference_type columns are used as a generic object reference
-- to another table in the database. The reference_type column specifies which table to
-- perform the reference lookup on.
CREATE INDEX IF NOT EXISTS idx_notifications_reference ON notifications(reference_type, reference_id);

