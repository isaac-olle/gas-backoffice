CREATE TABLE public.seed (
    is_seed boolean DEFAULT false NOT NULL
);

INSERT INTO public.seed (is_seed) VALUES (false);

-- Infrastructure provisions the database and both roles.
GRANT ALL PRIVILEGES ON DATABASE gas_backoffice TO gas_admin;
GRANT CONNECT ON DATABASE gas_backoffice TO "gas-backoffice-user";

GRANT ALL PRIVILEGES ON SCHEMA public TO gas_admin;
GRANT USAGE ON SCHEMA public TO "gas-backoffice-user";

GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO "gas-backoffice-user";
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO "gas-backoffice-user";

ALTER DEFAULT PRIVILEGES FOR ROLE gas_admin IN SCHEMA public
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO "gas-backoffice-user";
ALTER DEFAULT PRIVILEGES FOR ROLE gas_admin IN SCHEMA public
    GRANT USAGE ON SEQUENCES TO "gas-backoffice-user";
