ALTER TABLE backoffice.clients
    ADD COLUMN managed_resource_id TEXT REFERENCES backoffice.protected_resources(id) ON DELETE SET NULL,
    ADD CONSTRAINT managed_client_grant CHECK (
        managed_resource_id IS NULL OR (
            NOT public AND (
                allowed_grant_types = ARRAY['client_credentials']::TEXT[]
                OR (is_system AND allowed_grant_types = ARRAY['authorization_code']::TEXT[])
            )
        )
    );

CREATE UNIQUE INDEX clients_active_managed_resource_unique
    ON backoffice.clients (managed_resource_id)
    WHERE deleted_at IS NULL AND managed_resource_id IS NOT NULL;
