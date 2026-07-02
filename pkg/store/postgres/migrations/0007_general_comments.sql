-- Make a general comments table that can be used for any object type and drop the
-- generation specific comments table.
BEGIN;

CREATE TABLE IF NOT EXISTS comments_v1 (
    id              BYTEA PRIMARY KEY,
    object_id       BYTEA NOT NULL,
    object_type     VARCHAR(16) NOT NULL,
    user_id         BYTEA NOT NULL,
    content         TEXT NOT NULL,
    reply_to        BYTEA DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- migrate the data from the generation comments table to the new comments table
INSERT INTO comments_v1 (id, object_id, object_type, user_id, content, created, modified)
SELECT id, generation_id, 'generation', user_id, content, created, modified
FROM generation_comments_v1;

-- drop the generation comments table
DROP TABLE IF EXISTS generation_comments_v1;

-- add foreign key constraints to the comments table
-- NOTE: automatically deleting the object will not automatically cascade to the comments
ALTER TABLE comments_v1
    ADD CONSTRAINT fk_comments_reply_to FOREIGN KEY (reply_to) REFERENCES comments_v1(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_comments_user FOREIGN KEY (user_id) REFERENCES users_v1(id) ON DELETE RESTRICT;

-- index the object id and type columns for faster lookups
CREATE INDEX IF NOT EXISTS idx_comments_object ON comments_v1(object_id, object_type);

COMMIT;