CREATE INDEX clients_page_idx ON backoffice.clients (name, id) WHERE deleted_at IS NULL;
CREATE INDEX protected_resources_page_idx ON backoffice.protected_resources (name, id) WHERE deleted_at IS NULL;
CREATE INDEX users_author_page_idx ON backoffice.users (author_id, name, id) WHERE deleted_at IS NULL;
CREATE INDEX subscriptions_page_idx ON backoffice.subscriptions (name, id) WHERE deleted_at IS NULL;
CREATE INDEX audit_events_page_idx ON events.audit_events (occurred_at DESC, event_id DESC);
CREATE INDEX errors_page_idx ON public.errors (occurred_at DESC NULLS LAST, error_id DESC);
