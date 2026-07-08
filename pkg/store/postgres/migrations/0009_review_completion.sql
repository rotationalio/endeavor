-- Track review progress (completed and total feedback items) for each review.
BEGIN;

ALTER TABLE reviews
    ADD COLUMN completed INT DEFAULT 0 NOT NULL,
    ADD COLUMN total INT DEFAULT 0 NOT NULL;

COMMIT;