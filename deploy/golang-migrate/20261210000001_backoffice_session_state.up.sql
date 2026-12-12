ALTER TABLE backoffice.sessions
    ADD COLUMN expires_at TIMESTAMPTZ,
    ADD COLUMN memberships JSONB NOT NULL DEFAULT '[]'::JSONB,
    ADD COLUMN picture TEXT NOT NULL DEFAULT '',
    ADD COLUMN refresh_token_expires_at TIMESTAMPTZ;

UPDATE backoffice.sessions
SET expires_at = created_at + INTERVAL '8 hours',
    refresh_token_expires_at = created_at + INTERVAL '8 hours';

ALTER TABLE backoffice.sessions
    ALTER COLUMN expires_at SET NOT NULL,
    ALTER COLUMN refresh_token_expires_at SET NOT NULL;
