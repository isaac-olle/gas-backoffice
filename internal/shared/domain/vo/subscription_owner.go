package vo

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type subscriptionOwnerKey struct{}

// WithSubscriptionOwner records the subscription whose data the caller may operate on. Backoffice
// and security callers are trusted machine clients, so their only authorization is ownership of the
// resource: a use case compares it with the resource's own subscription.
func WithSubscriptionOwner(ctx context.Context, subscriptionId ids.SubscriptionId) context.Context {
	return context.WithValue(ctx, subscriptionOwnerKey{}, subscriptionId)
}

func SubscriptionOwnerFromContext(ctx context.Context) (ids.SubscriptionId, bool) {
	id, ok := ctx.Value(subscriptionOwnerKey{}).(ids.SubscriptionId)
	return id, ok
}
