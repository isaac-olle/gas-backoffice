CREATE SCHEMA backoffice;

CREATE FUNCTION backoffice.adjust_log_total() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path TO 'pg_catalog', 'backoffice'
    AS $$
BEGIN
    UPDATE backoffice.totals
    SET total = total + CASE WHEN TG_OP = 'INSERT' THEN 1 ELSE -1 END
    WHERE table_name = TG_TABLE_NAME AND group_type = 'global' AND group_id = '';
    IF NOT FOUND THEN
        RAISE EXCEPTION 'Missing global total for %', TG_TABLE_NAME;
    END IF;
    RETURN NULL;
END;
$$;

CREATE FUNCTION backoffice.update_updated_at() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$;

CREATE TABLE backoffice.identity_providers (
    id text NOT NULL,
    reference_name text NOT NULL,
    name text NOT NULL,
    issuer text NOT NULL,
    client_id text NOT NULL,
    client_secret text,
    authorization_endpoint text NOT NULL,
    token_endpoint text NOT NULL,
    userinfo_endpoint text,
    jwks_uri text NOT NULL,
    scopes text[] DEFAULT '{openid,email,profile}'::text[] NOT NULL,
    backoffice_redirect_uri text,
    enabled boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT identity_providers_issuer_unique UNIQUE (issuer),
    CONSTRAINT identity_providers_pkey PRIMARY KEY (id),
    CONSTRAINT identity_providers_reference_name_key UNIQUE (reference_name)
);

CREATE TRIGGER set_updated_at BEFORE UPDATE ON backoffice.identity_providers FOR EACH ROW EXECUTE FUNCTION backoffice.update_updated_at();

CREATE TABLE backoffice.protected_resources (
    id text NOT NULL,
    name text NOT NULL,
    subscription_id text NOT NULL,
    is_system boolean DEFAULT false NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    scope_ids text[] DEFAULT '{}'::text[] NOT NULL,
    version integer DEFAULT 1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    url text DEFAULT ''::text NOT NULL,
    CONSTRAINT protected_resources_pkey PRIMARY KEY (id)
);

CREATE UNIQUE INDEX protected_resources_subscription_name_unique ON backoffice.protected_resources USING btree (subscription_id, name) WHERE (deleted_at IS NULL);
CREATE INDEX protected_resources_page_idx ON backoffice.protected_resources USING btree (name, id) WHERE (deleted_at IS NULL);
CREATE TRIGGER set_updated_at BEFORE UPDATE ON backoffice.protected_resources FOR EACH ROW EXECUTE FUNCTION backoffice.update_updated_at();

CREATE TABLE backoffice.clients (
    id text NOT NULL,
    name text NOT NULL,
    subscription_id text NOT NULL,
    is_system boolean DEFAULT false NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    public boolean DEFAULT false NOT NULL,
    allowed_grant_types text[] DEFAULT '{}'::text[] NOT NULL,
    redirect_uris text[] DEFAULT '{}'::text[] NOT NULL,
    assertion_key_ids text[] DEFAULT '{}'::text[] NOT NULL,
    secret_ids text[] DEFAULT '{}'::text[] NOT NULL,
    allowed_scopes text[] DEFAULT '{}'::text[] NOT NULL,
    version integer DEFAULT 1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT clients_pkey PRIMARY KEY (id)
);

CREATE UNIQUE INDEX clients_subscription_name_unique ON backoffice.clients USING btree (subscription_id, name) WHERE (deleted_at IS NULL);
CREATE INDEX clients_page_idx ON backoffice.clients USING btree (name, id) WHERE (deleted_at IS NULL);
CREATE TRIGGER set_updated_at BEFORE UPDATE ON backoffice.clients FOR EACH ROW EXECUTE FUNCTION backoffice.update_updated_at();

CREATE TABLE backoffice.scopes (
    id text NOT NULL,
    name text NOT NULL,
    subscription_id text NOT NULL,
    is_system boolean DEFAULT false NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    protected_resource_id text NOT NULL,
    allowed_client_ids text[] DEFAULT '{}'::text[] NOT NULL,
    version integer DEFAULT 1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT scopes_pkey PRIMARY KEY (id)
);

CREATE UNIQUE INDEX scopes_name_protected_resource_id_unique ON backoffice.scopes USING btree (protected_resource_id, name) WHERE (deleted_at IS NULL);
CREATE TRIGGER set_updated_at BEFORE UPDATE ON backoffice.scopes FOR EACH ROW EXECUTE FUNCTION backoffice.update_updated_at();

CREATE TABLE backoffice.totals (
    table_name text NOT NULL,
    group_type text NOT NULL,
    group_id text NOT NULL,
    total bigint NOT NULL,
    CONSTRAINT totals_pkey PRIMARY KEY (table_name, group_type, group_id)
);

-- These triggers depend on both the user tables and the backoffice timestamp function.
CREATE TRIGGER set_updated_at BEFORE UPDATE ON user_manager.users FOR EACH ROW EXECUTE FUNCTION backoffice.update_updated_at();
CREATE TRIGGER set_updated_at BEFORE UPDATE ON user_manager.subscriptions FOR EACH ROW EXECUTE FUNCTION backoffice.update_updated_at();

INSERT INTO backoffice.totals (table_name, group_type, group_id, total) VALUES
    ('clients', 'global', '', 0),
    ('protected_resources', 'global', '', 0),
    ('subscriptions', 'global', '', 0),
    ('audit_events', 'global', '', 0),
    ('errors', 'global', '', 0);

GRANT USAGE, CREATE ON SCHEMA backoffice TO gas_admin;
GRANT USAGE ON SCHEMA backoffice TO "gas-backoffice-user";

GRANT EXECUTE ON FUNCTION backoffice.update_updated_at() TO "gas-backoffice-user";

GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA backoffice TO "gas-backoffice-user";
GRANT USAGE ON ALL SEQUENCES IN SCHEMA backoffice TO "gas-backoffice-user";

ALTER DEFAULT PRIVILEGES FOR ROLE gas_admin IN SCHEMA backoffice
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO "gas-backoffice-user";
ALTER DEFAULT PRIVILEGES FOR ROLE gas_admin IN SCHEMA backoffice
    GRANT USAGE ON SEQUENCES TO "gas-backoffice-user";
