CREATE TABLE backoffice.totals_processed_events (
    event_id UUID PRIMARY KEY
);

GRANT SELECT, INSERT, UPDATE, DELETE ON backoffice.totals_processed_events TO "gas-backoffice-user";
