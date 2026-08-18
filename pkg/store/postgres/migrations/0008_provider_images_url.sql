-- Image generation endpoint for providers (e.g. OpenRouter POST /api/v1/images).
ALTER TABLE providers ADD COLUMN images_url VARCHAR(2000) NOT NULL DEFAULT '';
UPDATE providers SET images_url = rtrim(endpoint, '/') || '/images/' WHERE images_url = '';
