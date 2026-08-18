-- Store the optional generator identifier for media produced by AI systems.
ALTER TABLE media ADD COLUMN generated_by VARCHAR(256) DEFAULT NULL;
