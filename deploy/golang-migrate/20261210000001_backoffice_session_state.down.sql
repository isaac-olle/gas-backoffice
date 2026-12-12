ALTER TABLE backoffice.sessions
    DROP COLUMN refresh_token_expires_at,
    DROP COLUMN picture,
    DROP COLUMN memberships,
    DROP COLUMN expires_at;
