ALTER TABLE backoffice.sessions
    ADD COLUMN scopes TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[];
