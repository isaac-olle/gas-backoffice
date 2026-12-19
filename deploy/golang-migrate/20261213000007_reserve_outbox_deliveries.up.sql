ALTER TABLE events.outbox_event_bus
    ADD COLUMN claim_token UUID,
    ADD COLUMN claim_until TIMESTAMPTZ,
    ADD COLUMN target_subscriber_ids TEXT[],
    ADD COLUMN completed_subscriber_ids TEXT[] NOT NULL DEFAULT '{}',
    ADD CONSTRAINT outbox_claim_pair CHECK ((claim_token IS NULL) = (claim_until IS NULL));

ALTER TABLE events.failed_events ADD COLUMN pending_subscriber_ids TEXT[];
