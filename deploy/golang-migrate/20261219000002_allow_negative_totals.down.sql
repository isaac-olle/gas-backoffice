-- Reconcile any negative totals before rolling back this migration.
ALTER TABLE backoffice.totals ADD CONSTRAINT totals_total_check CHECK (total >= 0);
