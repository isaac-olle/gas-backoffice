ALTER TABLE events.failed_events
    ADD COLUMN subscriber_id TEXT NOT NULL DEFAULT '',
    DROP CONSTRAINT failed_events_pkey,
    ADD CONSTRAINT failed_events_pkey PRIMARY KEY (event_id, subscriber_id),
    DROP COLUMN pending_subscriber_ids;

ALTER TABLE events.failed_events
    ALTER COLUMN subscriber_id DROP DEFAULT;
