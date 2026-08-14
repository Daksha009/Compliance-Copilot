-- Stable identity per regulator URL (title/text can change without new row).
ALTER TABLE regulations ADD COLUMN IF NOT EXISTS stable_key TEXT;
ALTER TABLE regulations ADD COLUMN IF NOT EXISTS content_hash TEXT NOT NULL DEFAULT '';

-- One row per logical circular (source + canonical URL).
CREATE UNIQUE INDEX IF NOT EXISTS idx_regulations_stable_key
  ON regulations (stable_key)
  WHERE stable_key IS NOT NULL AND stable_key <> '';
