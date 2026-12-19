ALTER TABLE events.failed_events ADD COLUMN pending_subscriber_ids TEXT[];

UPDATE events.failed_events AS target
SET pending_subscriber_ids = grouped.subscriber_ids,
    error_message = grouped.error_message
FROM (
    SELECT event_id,
           array_agg(subscriber_id ORDER BY subscriber_id) AS subscriber_ids,
           string_agg(error_message, E'\n' ORDER BY subscriber_id) AS error_message
    FROM events.failed_events
    GROUP BY event_id
) AS grouped
WHERE target.event_id = grouped.event_id
  AND target.subscriber_id = (
      SELECT min(source.subscriber_id)
      FROM events.failed_events AS source
      WHERE source.event_id = target.event_id
  );

DELETE FROM events.failed_events AS target
WHERE target.subscriber_id <> (
    SELECT min(source.subscriber_id)
    FROM events.failed_events AS source
    WHERE source.event_id = target.event_id
);

ALTER TABLE events.failed_events
    DROP CONSTRAINT failed_events_pkey,
    DROP COLUMN subscriber_id,
    ADD CONSTRAINT failed_events_pkey PRIMARY KEY (event_id);
