CREATE TABLE events.subscriber_errors (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id      UUID        NOT NULL,
    subscriber_id TEXT        NOT NULL,
    attempt       INTEGER     NOT NULL CHECK (attempt >= 0),
    cause         TEXT        NOT NULL,
    occurred_at   TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

CREATE INDEX idx__subscriber_errors__event_subscriber_attempt
    ON events.subscriber_errors (event_id, subscriber_id, attempt);
