CREATE TABLE events.failed_events (
    event_id         UUID        PRIMARY KEY,
    event_name       TEXT        NOT NULL,
    aggregate_id     TEXT        NOT NULL,
    payload          JSONB       NOT NULL,
    author_id        TEXT,
    author_role      TEXT,
    occurred_at      TIMESTAMPTZ NOT NULL,
    error_message    TEXT        NOT NULL,
    failed_at        TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

CREATE INDEX idx__failed_events__failed_at
    ON events.failed_events (failed_at DESC);
