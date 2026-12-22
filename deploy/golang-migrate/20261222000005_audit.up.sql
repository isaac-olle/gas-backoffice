CREATE SCHEMA audit;

CREATE TABLE audit.audit_events (
    event_id uuid NOT NULL,
    event_type text NOT NULL,
    aggregate_id text NOT NULL,
    aggregate_type text NOT NULL,
    author_id text,
    author_role text,
    payload jsonb NOT NULL,
    occurred_at timestamp with time zone NOT NULL,
    recorded_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT audit_events_pkey PRIMARY KEY (event_id)
);

CREATE INDEX audit_events_page_idx ON audit.audit_events USING btree (occurred_at DESC, event_id DESC);
CREATE INDEX idx__audit_events__aggregate_id ON audit.audit_events USING btree (aggregate_id);
CREATE INDEX idx__audit_events__event_type ON audit.audit_events USING btree (event_type);
CREATE INDEX idx__audit_events__occurred_at ON audit.audit_events USING btree (occurred_at);
CREATE TRIGGER update_audit_total AFTER DELETE ON audit.audit_events FOR EACH ROW EXECUTE FUNCTION backoffice.adjust_log_total();

CREATE TABLE audit.errors (
    error_id text NOT NULL,
    type text NOT NULL,
    code text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    details jsonb,
    cause text[] DEFAULT '{}'::text[] NOT NULL,
    stack_trace jsonb,
    request_id text,
    occurred_at timestamp with time zone,
    author_id text,
    author_role text,
    CONSTRAINT errors_pkey PRIMARY KEY (error_id)
);

CREATE INDEX errors_page_idx ON audit.errors USING btree (occurred_at DESC NULLS LAST, error_id DESC);
CREATE TRIGGER update_error_total AFTER DELETE ON audit.errors FOR EACH ROW EXECUTE FUNCTION backoffice.adjust_log_total();

GRANT USAGE, CREATE ON SCHEMA audit TO gas_admin;
GRANT USAGE ON SCHEMA audit TO "gas-backoffice-user";

GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA audit TO "gas-backoffice-user";
GRANT USAGE ON ALL SEQUENCES IN SCHEMA audit TO "gas-backoffice-user";

ALTER DEFAULT PRIVILEGES FOR ROLE gas_admin IN SCHEMA audit
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO "gas-backoffice-user";
ALTER DEFAULT PRIVILEGES FOR ROLE gas_admin IN SCHEMA audit
    GRANT USAGE ON SEQUENCES TO "gas-backoffice-user";
