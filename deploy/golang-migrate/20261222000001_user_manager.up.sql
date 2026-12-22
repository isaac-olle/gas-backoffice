CREATE SCHEMA user_manager;

CREATE TABLE user_manager.users (
    id text NOT NULL,
    name text NOT NULL,
    email text,
    system_role text DEFAULT 'subscription_user'::text NOT NULL,
    is_system boolean DEFAULT false NOT NULL,
    subscription_ids text[] DEFAULT '{}'::text[] NOT NULL,
    memberships jsonb DEFAULT '[]'::jsonb NOT NULL,
    version integer DEFAULT 1 NOT NULL,
    author_id text DEFAULT ''::text NOT NULL,
    author_role text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT users_pkey PRIMARY KEY (id)
);

CREATE INDEX users_author_page_idx ON user_manager.users USING btree (author_id, name, id) WHERE (deleted_at IS NULL);

CREATE TABLE user_manager.subscriptions (
    id text NOT NULL,
    name text NOT NULL,
    owner_id text NOT NULL,
    is_system boolean DEFAULT false NOT NULL,
    version integer DEFAULT 1 NOT NULL,
    author_id text DEFAULT ''::text NOT NULL,
    author_role text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT subscriptions_pkey PRIMARY KEY (id),
    CONSTRAINT subscriptions_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES user_manager.users(id)
);

CREATE INDEX subscriptions_page_idx ON user_manager.subscriptions USING btree (name, id) WHERE (deleted_at IS NULL);

CREATE TABLE user_manager.subscription_members (
    subscription_id text NOT NULL,
    user_id text NOT NULL,
    subscription_role text DEFAULT 'user'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT subscription_members_subscription_role_check CHECK ((subscription_role = 'user'::text)),
    CONSTRAINT subscription_members_pkey PRIMARY KEY (subscription_id, user_id),
    CONSTRAINT subscription_members_subscription_id_fkey FOREIGN KEY (subscription_id) REFERENCES user_manager.subscriptions(id) ON DELETE CASCADE,
    CONSTRAINT subscription_members_user_id_fkey FOREIGN KEY (user_id) REFERENCES user_manager.users(id) ON DELETE CASCADE
);

CREATE INDEX subscription_members_user_id_idx ON user_manager.subscription_members USING btree (user_id);

CREATE TABLE user_manager.sessions (
    id text NOT NULL,
    user_id text NOT NULL,
    user_role text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    logged_out_at timestamp with time zone,
    csrf_token text,
    refresh_token_id uuid,
    occ_version integer DEFAULT 1 NOT NULL,
    access_token_id uuid,
    access_token_expires_at timestamp with time zone,
    scopes text[] DEFAULT ARRAY[]::text[] NOT NULL,
    expires_at timestamp with time zone DEFAULT (clock_timestamp() + '08:00:00'::interval) NOT NULL,
    memberships jsonb DEFAULT '[]'::jsonb NOT NULL,
    picture text DEFAULT ''::text NOT NULL,
    refresh_token_expires_at timestamp with time zone DEFAULT (clock_timestamp() + '08:00:00'::interval) NOT NULL,
    CONSTRAINT sessions_pkey PRIMARY KEY (id)
);

-- Read model of the resources each subscription owns, maintained by the subscription event handlers.
-- Backoffice and security rows carry their own subscription_id; this projection never guards a write.
CREATE TABLE user_manager.subscription_resources (
    subscription_id text PRIMARY KEY REFERENCES user_manager.subscriptions(id) ON DELETE CASCADE,
    clients jsonb NOT NULL DEFAULT '{}',
    scopes jsonb NOT NULL DEFAULT '{}',
    protected_resources jsonb NOT NULL DEFAULT '{}'
);

CREATE INDEX subscription_resources_scopes_idx ON user_manager.subscription_resources USING gin (scopes);
CREATE INDEX subscription_resources_clients_idx ON user_manager.subscription_resources USING gin (clients);
CREATE INDEX subscription_resources_pr_idx ON user_manager.subscription_resources USING gin (protected_resources);

CREATE FUNCTION user_manager.initialize_subscription_resources() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO user_manager.subscription_resources (subscription_id) VALUES (NEW.id);
    RETURN NEW;
END;
$$;

CREATE TRIGGER initialize_resources AFTER INSERT ON user_manager.subscriptions
    FOR EACH ROW EXECUTE FUNCTION user_manager.initialize_subscription_resources();

-- Preserve the ownership restriction on physically deleting a subscription.
CREATE FUNCTION user_manager.require_empty_subscription_resources() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.clients <> '{}'::jsonb OR OLD.protected_resources <> '{}'::jsonb OR OLD.scopes <> '{}'::jsonb THEN
        RAISE EXCEPTION 'Subscription still owns resources' USING ERRCODE = 'foreign_key_violation';
    END IF;
    RETURN OLD;
END;
$$;

CREATE TRIGGER require_empty_resources BEFORE DELETE ON user_manager.subscription_resources
    FOR EACH ROW EXECUTE FUNCTION user_manager.require_empty_subscription_resources();

GRANT USAGE, CREATE ON SCHEMA user_manager TO gas_admin;
GRANT USAGE ON SCHEMA user_manager TO "gas-backoffice-user";

GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA user_manager TO "gas-backoffice-user";
GRANT USAGE ON ALL SEQUENCES IN SCHEMA user_manager TO "gas-backoffice-user";

ALTER DEFAULT PRIVILEGES FOR ROLE gas_admin IN SCHEMA user_manager
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO "gas-backoffice-user";
ALTER DEFAULT PRIVILEGES FOR ROLE gas_admin IN SCHEMA user_manager
    GRANT USAGE ON SEQUENCES TO "gas-backoffice-user";
