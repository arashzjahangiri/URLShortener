-- add optional expiry to urls
ALTER TABLE urls ADD COLUMN IF NOT EXISTS expires_at TIMESTAMP NULL DEFAULT NULL;

-- index to speed up expired-row cleanup jobs
CREATE INDEX IF NOT EXISTS urls_expires_at_idx ON urls (expires_at) WHERE expires_at IS NOT NULL;
