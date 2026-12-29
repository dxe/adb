ALTER TABLE chapters
  ADD COLUMN slug VARCHAR(100) DEFAULT NULL AFTER name,
  ADD COLUMN ml_is_regularly_used TINYINT(1) NOT NULL DEFAULT '0' AFTER ml_id;

-- Slugify the names of existing chapters. "é" is the only accented letter in them.
UPDATE chapters
SET slug = TRIM(BOTH '-' FROM REGEXP_REPLACE(REPLACE(LOWER(name), 'é', 'e'), '[^a-z0-9]+', '-'));

ALTER TABLE chapters
  MODIFY COLUMN slug VARCHAR(100) NOT NULL,
  ADD UNIQUE KEY slug (slug);
