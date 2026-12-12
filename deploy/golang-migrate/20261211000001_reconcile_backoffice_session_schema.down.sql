ALTER TABLE backoffice.sessions
    DROP COLUMN IF EXISTS scopes,
    DROP COLUMN IF EXISTS occ_version,
    DROP COLUMN IF EXISTS access_token_expires_at,
    DROP COLUMN IF EXISTS access_token_id,
    DROP COLUMN IF EXISTS refresh_token_expires_at,
    DROP COLUMN IF EXISTS picture,
    DROP COLUMN IF EXISTS memberships,
    DROP COLUMN IF EXISTS expires_at;
