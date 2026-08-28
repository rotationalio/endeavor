-- Store the input modality derived from each media content type.
ALTER TABLE media ADD COLUMN input_modality SMALLINT NOT NULL DEFAULT 0;

-- Backfill the modality for media created before the input_modality column existed.
-- The values correspond to the modality bitmasks defined in horizon/modality.
UPDATE media
SET input_modality = CASE
	WHEN content_type LIKE 'text/%' THEN 1
	WHEN content_type LIKE 'image/%' THEN 2
	WHEN content_type LIKE 'audio/%' THEN 4
	WHEN content_type LIKE 'video/%' THEN 8
	WHEN content_type LIKE 'application/%'
		OR content_type LIKE 'font/%'
		OR content_type LIKE 'model/%'
		OR content_type LIKE 'example/%'
		OR content_type LIKE 'haptics/%'
		OR content_type LIKE 'message/%'
		OR content_type LIKE 'multipart/%' THEN 16
	ELSE 0
END;
