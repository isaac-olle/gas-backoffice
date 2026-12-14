DROP TRIGGER update_error_total ON public.errors;
DROP TRIGGER update_audit_total ON events.audit_events;
DROP FUNCTION backoffice.adjust_log_total();
DROP TABLE backoffice.totals_processed_events, backoffice.totals_members, backoffice.totals;
