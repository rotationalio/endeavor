-- Track review progress (completed and total feedback items) for each review.
BEGIN;

ALTER TABLE reviews_v1
    ADD COLUMN completed INT DEFAULT 0 NOT NULL,
    ADD COLUMN total INT DEFAULT 0 NOT NULL;

COMMIT;