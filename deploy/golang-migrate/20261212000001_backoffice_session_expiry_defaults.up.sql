ALTER TABLE backoffice.sessions
    ALTER COLUMN expires_at SET DEFAULT (clock_timestamp() + INTERVAL '8 hours'),
    ALTER COLUMN refresh_token_expires_at SET DEFAULT (clock_timestamp() + INTERVAL '8 hours');
