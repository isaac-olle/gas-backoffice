DROP INDEX backoffice.clients_active_managed_resource_unique;
ALTER TABLE backoffice.clients DROP CONSTRAINT managed_client_grant, DROP COLUMN managed_resource_id;
