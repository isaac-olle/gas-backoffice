LOCK TABLE events.audit_events, public.errors IN SHARE ROW EXCLUSIVE MODE;

ALTER TABLE backoffice.totals RENAME COLUMN scope_type TO group_type;
ALTER TABLE backoffice.totals RENAME COLUMN scope_id TO group_id;
ALTER TABLE backoffice.totals_members RENAME COLUMN scope_id TO group_id;

CREATE OR REPLACE FUNCTION backoffice.adjust_log_total() RETURNS trigger LANGUAGE plpgsql
SET search_path = pg_catalog, backoffice AS $$
BEGIN
    UPDATE backoffice.totals
    SET total = total + CASE WHEN TG_OP = 'INSERT' THEN 1 ELSE -1 END
    WHERE table_name = TG_TABLE_NAME AND group_type = 'global' AND group_id = '';
    IF NOT FOUND THEN
        RAISE EXCEPTION 'Missing global total for %', TG_TABLE_NAME;
    END IF;
    RETURN NULL;
END;
$$;
