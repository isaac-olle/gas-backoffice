ALTER TABLE backoffice.sessions
    ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS memberships JSONB NOT NULL DEFAULT '[]'::JSONB,
    ADD COLUMN IF NOT EXISTS picture TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS refresh_token_expires_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS access_token_id UUID,
    ADD COLUMN IF NOT EXISTS access_token_expires_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS occ_version INTEGER NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS scopes TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[];

UPDATE backoffice.sessions
SET expires_at = created_at + INTERVAL '8 hours'
WHERE expires_at IS NULL;

UPDATE backoffice.sessions
SET refresh_token_expires_at = expires_at
WHERE refresh_token_expires_at IS NULL;

ALTER TABLE backoffice.sessions
    ALTER COLUMN expires_at SET NOT NULL,
    ALTER COLUMN refresh_token_expires_at SET NOT NULL;
