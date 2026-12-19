LOCK TABLE events.audit_events, public.errors IN SHARE ROW EXCLUSIVE MODE;

UPDATE backoffice.totals AS totals SET total = current_counts.total
FROM (
    SELECT 'audit_events' AS table_name, COUNT(*) AS total FROM events.audit_events
    UNION ALL SELECT 'errors', COUNT(*) FROM public.errors
) AS current_counts
WHERE totals.table_name = current_counts.table_name AND totals.group_type = 'global' AND totals.group_id = '';

DROP TRIGGER update_audit_total ON events.audit_events;
DROP TRIGGER update_error_total ON public.errors;

CREATE TRIGGER update_audit_total AFTER INSERT OR DELETE ON events.audit_events
    FOR EACH ROW EXECUTE FUNCTION backoffice.adjust_log_total();

CREATE TRIGGER update_error_total AFTER INSERT OR DELETE ON public.errors
    FOR EACH ROW EXECUTE FUNCTION backoffice.adjust_log_total();
