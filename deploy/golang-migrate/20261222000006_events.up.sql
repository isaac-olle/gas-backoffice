CREATE SCHEMA events;

CREATE TABLE events.outbox_event_bus (
    event_id uuid NOT NULL,
    event_name text NOT NULL,
    aggregate_id text NOT NULL,
    payload jsonb NOT NULL,
    author_id text,
    author_role text,
    occurred_at timestamp with time zone NOT NULL,
    inserted_at timestamp with time zone DEFAULT now() NOT NULL,
    claim_token uuid,
    claim_until timestamp with time zone,
    target_subscriber_ids text[],
    completed_subscriber_ids text[] DEFAULT '{}'::text[] NOT NULL,
    CONSTRAINT outbox_claim_pair CHECK (((claim_token IS NULL) = (claim_until IS NULL))),
    CONSTRAINT outbox_event_bus_pkey PRIMARY KEY (event_id)
);

CREATE INDEX idx__outbox_event_bus__inserted_at ON events.outbox_event_bus USING btree (inserted_at);

CREATE TABLE events.failed_events (
    event_id uuid NOT NULL,
    event_name text NOT NULL,
    aggregate_id text NOT NULL,
    payload jsonb NOT NULL,
    author_id text,
    author_role text,
    occurred_at timestamp with time zone NOT NULL,
    error_message text NOT NULL,
    failed_at timestamp with time zone DEFAULT clock_timestamp() NOT NULL,
    subscriber_id text NOT NULL,
    CONSTRAINT failed_events_pkey PRIMARY KEY (event_id, subscriber_id)
);

CREATE INDEX idx__failed_events__failed_at ON events.failed_events USING btree (failed_at DESC);

CREATE TABLE events.subscriber_errors (
    id bigint GENERATED ALWAYS AS IDENTITY,
    event_id uuid NOT NULL,
    subscriber_id text NOT NULL,
    attempt integer NOT NULL,
    cause text NOT NULL,
    occurred_at timestamp with time zone DEFAULT clock_timestamp() NOT NULL,
    CONSTRAINT subscriber_errors_attempt_check CHECK ((attempt >= 0)),
    CONSTRAINT subscriber_errors_pkey PRIMARY KEY (id)
);

CREATE INDEX idx__subscriber_errors__event_subscriber_attempt ON events.subscriber_errors USING btree (event_id, subscriber_id, attempt);

GRANT USAGE, CREATE ON SCHEMA events TO gas_admin;
GRANT USAGE ON SCHEMA events TO "gas-backoffice-user";

GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA events TO "gas-backoffice-user";
GRANT USAGE ON ALL SEQUENCES IN SCHEMA events TO "gas-backoffice-user";

ALTER DEFAULT PRIVILEGES FOR ROLE gas_admin IN SCHEMA events
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO "gas-backoffice-user";
ALTER DEFAULT PRIVILEGES FOR ROLE gas_admin IN SCHEMA events
    GRANT USAGE ON SEQUENCES TO "gas-backoffice-user";
