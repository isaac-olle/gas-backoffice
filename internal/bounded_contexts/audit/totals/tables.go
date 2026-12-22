package totals

// Counter table names stored in backoffice.totals.table_name by the lifecycle handlers.
const (
	TableClients            = "clients"
	TableProtectedResources = "protected_resources"
	TableUsers              = "users"
	TableSubscriptions      = "subscriptions"
)

// Group types of the lifecycle counters.
const (
	GroupGlobal       = "global"
	GroupSubscription = "subscription"
	GroupAuthor       = "author"
)
