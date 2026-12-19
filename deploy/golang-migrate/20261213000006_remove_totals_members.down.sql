CREATE TABLE backoffice.totals_members (
    table_name TEXT NOT NULL,
    aggregate_id TEXT NOT NULL,
    group_id TEXT NOT NULL,
    PRIMARY KEY (table_name, aggregate_id)
);

INSERT INTO backoffice.totals_members (table_name, aggregate_id, group_id)
SELECT 'clients', id, subscription_id FROM backoffice.clients WHERE deleted_at IS NULL
UNION ALL SELECT 'protected_resources', id, subscription_id FROM backoffice.protected_resources WHERE deleted_at IS NULL
UNION ALL SELECT 'users', id, author_id FROM backoffice.users WHERE deleted_at IS NULL
UNION ALL SELECT 'subscriptions', id, '' FROM backoffice.subscriptions WHERE deleted_at IS NULL;

GRANT SELECT, INSERT, UPDATE, DELETE ON backoffice.totals_members TO "gas-backoffice-user";
