CREATE SCHEMA protocol;

CREATE TABLE protocol.authorization_code_sessions (
    session_id text NOT NULL,
    client_id text NOT NULL,
    redirect_uri text NOT NULL,
    scope text NOT NULL,
    state text DEFAULT ''::text NOT NULL,
    response_types jsonb DEFAULT '[]'::jsonb NOT NULL,
    code text DEFAULT ''::text NOT NULL,
    pkce jsonb,
    session_state text DEFAULT ''::text NOT NULL,
    grant_type text DEFAULT ''::text NOT NULL,
    protected_resource_id text DEFAULT ''::text NOT NULL,
    idp_id text DEFAULT ''::text NOT NULL,
    id_token text DEFAULT ''::text NOT NULL,
    access_token text DEFAULT ''::text NOT NULL,
    refresh_token text,
    claims jsonb DEFAULT '{}'::jsonb NOT NULL,
    identity_expires_at timestamp with time zone,
    consumed boolean DEFAULT false NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    occ_version bigint DEFAULT 1 NOT NULL,
    CONSTRAINT authorization_code_sessions_pkey PRIMARY KEY (session_id),
    CONSTRAINT authorization_code_sessions_idp_id_fkey FOREIGN KEY (idp_id) REFERENCES backoffice.identity_providers(id)
);

CREATE TRIGGER set_updated_at BEFORE UPDATE ON protocol.authorization_code_sessions FOR EACH ROW EXECUTE FUNCTION backoffice.update_updated_at();

CREATE TABLE protocol.client_credentials_sessions (
    id text NOT NULL,
    client_id text NOT NULL,
    user_id text NOT NULL,
    scope text NOT NULL,
    issued_at timestamp with time zone NOT NULL,
    protected_resource_id text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT client_credentials_sessions_pkey PRIMARY KEY (id)
);

GRANT USAGE, CREATE ON SCHEMA protocol TO gas_admin;
GRANT USAGE ON SCHEMA protocol TO "gas-backoffice-user";

GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA protocol TO "gas-backoffice-user";
GRANT USAGE ON ALL SEQUENCES IN SCHEMA protocol TO "gas-backoffice-user";

ALTER DEFAULT PRIVILEGES FOR ROLE gas_admin IN SCHEMA protocol
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO "gas-backoffice-user";
ALTER DEFAULT PRIVILEGES FOR ROLE gas_admin IN SCHEMA protocol
    GRANT USAGE ON SEQUENCES TO "gas-backoffice-user";
