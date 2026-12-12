ALTER TABLE backoffice.sessions
    ADD COLUMN access_token_id UUID,
    ADD COLUMN access_token_expires_at TIMESTAMPTZ;
