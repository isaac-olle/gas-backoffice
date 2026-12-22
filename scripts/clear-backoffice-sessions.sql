-- Run against the intended database with backoffice session writers stopped.
-- All users with PostgreSQL-backed backoffice sessions will have to log in again.
DELETE FROM user_manager.sessions;
