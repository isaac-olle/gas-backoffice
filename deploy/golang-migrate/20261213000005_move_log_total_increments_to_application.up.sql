LOCK TABLE events.audit_events, public.errors IN SHARE ROW EXCLUSIVE MODE;

DROP TRIGGER update_audit_total ON events.audit_events;
DROP TRIGGER update_error_total ON public.errors;

CREATE TRIGGER update_audit_total AFTER DELETE ON events.audit_events
    FOR EACH ROW EXECUTE FUNCTION backoffice.adjust_log_total();

CREATE TRIGGER update_error_total AFTER DELETE ON public.errors
    FOR EACH ROW EXECUTE FUNCTION backoffice.adjust_log_total();
