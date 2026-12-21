package vo

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type clientActorKey struct{}

func WithClientActor(ctx context.Context, id ids.ClientId) context.Context {
	return context.WithValue(ctx, clientActorKey{}, id)
}

func ClientActorFromContext(ctx context.Context) (ids.ClientId, bool) {
	id, ok := ctx.Value(clientActorKey{}).(ids.ClientId)
	return id, ok
}
