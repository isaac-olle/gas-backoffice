package vo

const (
	// users
	ScopeUsersRead    = "users:read"
	ScopeUsersReadAll = "users:read_all"
	ScopeUsersCreate  = "users:create"
	ScopeUsersRename  = "users:rename"
	ScopeUsersDelete  = "users:delete"

	// protected_resources
	ScopeProtectedResourcesList      = "protected_resources:list"
	ScopeProtectedResourcesCreate    = "protected_resources:create"
	ScopeProtectedResourcesRead      = "protected_resources:read"
	ScopeProtectedResourcesRename    = "protected_resources:rename"
	ScopeProtectedResourcesUpdateURL = "protected_resources:update_url"
	ScopeProtectedResourcesDelete    = "protected_resources:delete"

	// scopes
	ScopeScopesCreate              = "scopes:create"
	ScopeScopesRead                = "scopes:read"
	ScopeScopesDelete              = "scopes:delete"
	ScopeScopesAddAllowedClient    = "scopes:add_allowed_client"
	ScopeScopesRemoveAllowedClient = "scopes:remove_allowed_client"
	ScopeScopesEnable              = "scopes:enable"
	ScopeScopesDisable             = "scopes:disable"

	// sessions
	ScopeSessionsCreate = "sessions:create"
	ScopeSessionsRead   = "sessions:read"

	// clients
	ScopeClientsList           = "clients:list"
	ScopeClientsCreate         = "clients:create"
	ScopeClientsRead           = "clients:read"
	ScopeClientsDelete         = "clients:delete"
	ScopeClientsAddFlow        = "clients:add_flow"
	ScopeClientsRemoveFlow     = "clients:remove_flow"
	ScopeClientsAddRedirectUri = "clients:add_redirect_uri"

	// client credentials and identity providers
	ScopeClientAssertionKeysCreate = "client_assertion_keys:create"
	ScopeClientSecretsCreate       = "client_secrets:create"
	ScopeIdentityProvidersCreate   = "identity_providers:create"

	// audit
	ScopeAuditReadErrors = "read:errors"
	ScopeAuditReadEvents = "read:events"
	ScopeAuditReadTotals = "read:totals"
)
