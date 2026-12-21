BEGIN;

CREATE SCHEMA user_manager;
CREATE SCHEMA audit;

ALTER TABLE backoffice.users SET SCHEMA user_manager;
ALTER TABLE backoffice.subscriptions SET SCHEMA user_manager;
ALTER TABLE backoffice.subscription_members SET SCHEMA user_manager;
ALTER TABLE backoffice.sessions SET SCHEMA user_manager;

ALTER TABLE events.audit_events SET SCHEMA audit;
ALTER TABLE public.errors SET SCHEMA audit;

GRANT USAGE, CREATE ON SCHEMA user_manager, audit TO gas_admin;
GRANT USAGE ON SCHEMA user_manager, audit TO "gas-backoffice-user";

-- The deployment applies migrations before replacing the running API.
CREATE VIEW backoffice.users WITH (security_invoker = true) AS SELECT * FROM user_manager.users;
CREATE VIEW backoffice.subscriptions WITH (security_invoker = true) AS SELECT * FROM user_manager.subscriptions;
CREATE VIEW backoffice.subscription_members WITH (security_invoker = true) AS SELECT * FROM user_manager.subscription_members;
CREATE VIEW backoffice.sessions WITH (security_invoker = true) AS SELECT * FROM user_manager.sessions;
CREATE VIEW events.audit_events WITH (security_invoker = true) AS SELECT * FROM audit.audit_events;
CREATE VIEW public.errors WITH (security_invoker = true) AS SELECT * FROM audit.errors;

GRANT SELECT, INSERT, UPDATE, DELETE ON
    backoffice.users, backoffice.subscriptions, backoffice.subscription_members, backoffice.sessions,
    events.audit_events, public.errors TO "gas-backoffice-user";

ALTER DEFAULT PRIVILEGES FOR ROLE gas_admin IN SCHEMA user_manager, audit
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO "gas-backoffice-user";
ALTER DEFAULT PRIVILEGES FOR ROLE gas_admin IN SCHEMA user_manager, audit
    GRANT USAGE ON SEQUENCES TO "gas-backoffice-user";

COMMIT;
