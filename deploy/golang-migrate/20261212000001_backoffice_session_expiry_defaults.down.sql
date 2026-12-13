ALTER TABLE backoffice.sessions
    ALTER COLUMN expires_at DROP DEFAULT,
    ALTER COLUMN refresh_token_expires_at DROP DEFAULT;
