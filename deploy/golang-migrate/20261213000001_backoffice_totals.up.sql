CREATE TABLE backoffice.totals (
    table_name TEXT NOT NULL,
    scope_type TEXT NOT NULL,
    scope_id TEXT NOT NULL,
    total BIGINT NOT NULL CHECK (total >= 0),
    PRIMARY KEY (table_name, scope_type, scope_id)
);

CREATE TABLE backoffice.totals_processed_events (
    event_id UUID PRIMARY KEY
);

CREATE TABLE backoffice.totals_members (
    table_name TEXT NOT NULL,
    aggregate_id TEXT NOT NULL,
    scope_id TEXT NOT NULL,
    PRIMARY KEY (table_name, aggregate_id)
);

LOCK TABLE backoffice.clients, backoffice.protected_resources, backoffice.users,
    backoffice.subscriptions, events.audit_events, public.errors IN SHARE ROW EXCLUSIVE MODE;

INSERT INTO backoffice.totals_members (table_name, aggregate_id, scope_id)
SELECT 'clients', id, subscription_id FROM backoffice.clients WHERE deleted_at IS NULL
UNION ALL SELECT 'protected_resources', id, subscription_id FROM backoffice.protected_resources WHERE deleted_at IS NULL
UNION ALL SELECT 'users', id, author_id FROM backoffice.users WHERE deleted_at IS NULL
UNION ALL SELECT 'subscriptions', id, '' FROM backoffice.subscriptions WHERE deleted_at IS NULL;

INSERT INTO backoffice.totals (table_name, scope_type, scope_id, total)
SELECT kind, 'global', '', COUNT(aggregate_id)
FROM (VALUES ('clients'), ('protected_resources'), ('subscriptions')) AS kinds(kind)
LEFT JOIN backoffice.totals_members AS members ON members.table_name = kinds.kind
GROUP BY kind
UNION ALL
SELECT table_name, CASE WHEN table_name = 'users' THEN 'author' ELSE 'subscription' END, scope_id, COUNT(*)
FROM backoffice.totals_members
WHERE table_name IN ('clients', 'protected_resources', 'users')
GROUP BY table_name, scope_id
UNION ALL SELECT 'audit_events', 'global', '', COUNT(*) FROM events.audit_events
UNION ALL SELECT 'errors', 'global', '', COUNT(*) FROM public.errors;

CREATE FUNCTION backoffice.adjust_log_total() RETURNS trigger LANGUAGE plpgsql
SET search_path = pg_catalog, backoffice AS $$
BEGIN
    UPDATE backoffice.totals
    SET total = total + CASE WHEN TG_OP = 'INSERT' THEN 1 ELSE -1 END
    WHERE table_name = TG_TABLE_NAME AND scope_type = 'global' AND scope_id = '';
    IF NOT FOUND THEN
        RAISE EXCEPTION 'Missing global total for %', TG_TABLE_NAME;
    END IF;
    RETURN NULL;
END;
$$;

CREATE TRIGGER update_audit_total AFTER INSERT OR DELETE ON events.audit_events
    FOR EACH ROW EXECUTE FUNCTION backoffice.adjust_log_total();

CREATE TRIGGER update_error_total AFTER INSERT OR DELETE ON public.errors
    FOR EACH ROW EXECUTE FUNCTION backoffice.adjust_log_total();

GRANT SELECT, INSERT, UPDATE, DELETE ON backoffice.totals, backoffice.totals_members,
    backoffice.totals_processed_events TO "gas-backoffice-user";
