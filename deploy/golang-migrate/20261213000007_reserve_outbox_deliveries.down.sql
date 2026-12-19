DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM events.outbox_event_bus WHERE target_subscriber_ids IS NOT NULL OR claim_token IS NOT NULL)
        OR EXISTS (SELECT 1 FROM events.failed_events WHERE pending_subscriber_ids IS NOT NULL) THEN
        RAISE EXCEPTION 'drain or reconcile tracked outbox deliveries before rolling back their schema';
    END IF;
END;
$$;

ALTER TABLE events.failed_events DROP COLUMN pending_subscriber_ids;

ALTER TABLE events.outbox_event_bus
    DROP CONSTRAINT outbox_claim_pair,
    DROP COLUMN completed_subscriber_ids,
    DROP COLUMN target_subscriber_ids,
    DROP COLUMN claim_until,
    DROP COLUMN claim_token;
