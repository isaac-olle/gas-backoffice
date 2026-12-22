CREATE SCHEMA security;

CREATE TABLE security.key_pairs (
    id text NOT NULL,
    protected_resource_id text NOT NULL,
    algorithm text NOT NULL,
    public_key bytea NOT NULL,
    private_key bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT key_pairs_pkey PRIMARY KEY (id)
);

CREATE TRIGGER set_updated_at BEFORE UPDATE ON security.key_pairs FOR EACH ROW EXECUTE FUNCTION backoffice.update_updated_at();

CREATE TABLE security.client_assertion_keys (
    id text NOT NULL,
    client_id text NOT NULL,
    subscription_id text NOT NULL,
    algorithm text NOT NULL,
    public_key bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT client_assertion_keys_pkey PRIMARY KEY (id),
    CONSTRAINT client_assertion_keys_subscription_id_fkey FOREIGN KEY (subscription_id) REFERENCES user_manager.subscriptions(id)
);

CREATE INDEX client_assertion_keys_subscription_id_idx ON security.client_assertion_keys USING btree (subscription_id);
CREATE TRIGGER set_updated_at BEFORE UPDATE ON security.client_assertion_keys FOR EACH ROW EXECUTE FUNCTION backoffice.update_updated_at();

CREATE TABLE security.client_secrets (
    id text NOT NULL,
    client_id text NOT NULL,
    subscription_id text NOT NULL,
    secret_hash text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT client_secrets_pkey PRIMARY KEY (id),
    CONSTRAINT client_secrets_subscription_id_fkey FOREIGN KEY (subscription_id) REFERENCES user_manager.subscriptions(id)
);

CREATE INDEX client_secrets_subscription_id_idx ON security.client_secrets USING btree (subscription_id);
CREATE TRIGGER set_updated_at BEFORE UPDATE ON security.client_secrets FOR EACH ROW EXECUTE FUNCTION backoffice.update_updated_at();

GRANT USAGE, CREATE ON SCHEMA security TO gas_admin;
GRANT USAGE ON SCHEMA security TO "gas-backoffice-user";

GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA security TO "gas-backoffice-user";
GRANT USAGE ON ALL SEQUENCES IN SCHEMA security TO "gas-backoffice-user";

ALTER DEFAULT PRIVILEGES FOR ROLE gas_admin IN SCHEMA security
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO "gas-backoffice-user";
ALTER DEFAULT PRIVILEGES FOR ROLE gas_admin IN SCHEMA security
    GRANT USAGE ON SEQUENCES TO "gas-backoffice-user";
