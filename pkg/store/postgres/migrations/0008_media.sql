-- Media table for user-uploaded files.
BEGIN;

CREATE TABLE IF NOT EXISTS media_v1 (
    id              BYTEA PRIMARY KEY,
    name            VARCHAR(255) NOT NULL,
    description     TEXT DEFAULT NULL,
    uri             VARCHAR(2000) NOT NULL,
    content_type    VARCHAR(255) NOT NULL,
    file_size       BIGINT NOT NULL,
    checksum        BYTEA UNIQUE NULLS NOT DISTINCT,
    created_by      BYTEA DEFAULT NULL,
    converted_from  BYTEA DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- if we delete a user or the original media, simply set these fields to null rather than deleting the media entry
ALTER TABLE media_v1
    ADD CONSTRAINT fk_media_created_by FOREIGN KEY (created_by) REFERENCES users_v1(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_media_converted_from FOREIGN KEY (converted_from) REFERENCES media_v1(id) ON DELETE SET NULL;

-- indexes to filter by user and content type
CREATE INDEX IF NOT EXISTS idx_media_created_by ON media_v1(created_by);
CREATE INDEX IF NOT EXISTS idx_media_content_type ON media_v1(content_type);

-- index the checksum column for faster lookups
CREATE UNIQUE INDEX IF NOT EXISTS idx_media_checksum ON media_v1(checksum) WHERE checksum IS NOT NULL;

COMMIT;
