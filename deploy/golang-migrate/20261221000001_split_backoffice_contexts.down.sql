BEGIN;

DROP VIEW backoffice.users, backoffice.subscriptions, backoffice.subscription_members, backoffice.sessions,
    events.audit_events, public.errors;

ALTER TABLE user_manager.sessions SET SCHEMA backoffice;
ALTER TABLE user_manager.subscription_members SET SCHEMA backoffice;
ALTER TABLE user_manager.subscriptions SET SCHEMA backoffice;
ALTER TABLE user_manager.users SET SCHEMA backoffice;

ALTER TABLE audit.errors SET SCHEMA public;
ALTER TABLE audit.audit_events SET SCHEMA events;

ALTER DEFAULT PRIVILEGES FOR ROLE gas_admin IN SCHEMA user_manager, audit
    REVOKE SELECT, INSERT, UPDATE, DELETE ON TABLES FROM "gas-backoffice-user";
ALTER DEFAULT PRIVILEGES FOR ROLE gas_admin IN SCHEMA user_manager, audit
    REVOKE USAGE ON SEQUENCES FROM "gas-backoffice-user";

DROP SCHEMA audit;
DROP SCHEMA user_manager;

COMMIT;
