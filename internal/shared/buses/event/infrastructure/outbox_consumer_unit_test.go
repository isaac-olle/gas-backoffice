package infrastructure_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/logger"
	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

type deliveryRepository struct {
	pending    []event.Primitives
	rawPayload json.RawMessage
	delivered  []string
}

func (*deliveryRepository) Save(context.Context, []event.Event) error { return nil }

func (r *deliveryRepository) ConsumeNext(ctx context.Context, consume func(context.Context, event.Primitives, json.RawMessage) error) (bool, error) {
	if len(r.pending) == 0 {
		return false, nil
	}
	metadata := r.pending[0]
	payload := r.rawPayload
	if payload == nil {
		var err error
		payload, err = json.Marshal(metadata)
		if err != nil {
			return false, err
		}
	}
	if err := consume(pg.ContextWithTx(ctx, savepointTx{}), metadata, payload); err != nil {
		return false, err
	}
	r.pending = r.pending[1:]
	r.delivered = append(r.delivered, metadata.ID)
	return true, nil
}

type savepointTx struct{ pgx.Tx }

func (savepointTx) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

type recordedFailure struct {
	metadata event.Primitives
	payload  json.RawMessage
	cause    error
}

type failedEventsRepository struct {
	err      error
	recorded []recordedFailure
}

func (r *failedEventsRepository) RecordFailure(_ context.Context, metadata event.Primitives, payload json.RawMessage, cause error) error {
	if r.err != nil {
		return r.err
	}
	r.recorded = append(r.recorded, recordedFailure{metadata: metadata, payload: payload, cause: cause})
	return nil
}

func membershipRemovedPrimitives() event.Primitives {
	return *backoffice.NewSubscriptionMemberRemoved(ids.NewSubscriptionId().String(), ids.NewUserId().String()).Primitives()
}

func TestOutboxConsumerReportsSubscriberFailureAndContinuesPolling(t *testing.T) {
	t.Parallel()
	first, second := membershipRemovedPrimitives(), membershipRemovedPrimitives()
	userID, role := ids.NewUserId().String(), vo.SystemAdministratorRole.String()
	second.AuthorId, second.AuthorRole = userID, role
	repo := &deliveryRepository{pending: []event.Primitives{first, second}}
	registry := event.NewBuilderRegistry()
	registry.Register(backoffice.SubscriptionMemberRemovedType, backoffice.NewSubscriptionMemberRemovedBuilder())
	bus := infrastructure.NewInMemoryEventBus(make(map[event.Type][]event.Subscriber))
	handlerErr := errors.New("temporary subscriber failure")
	bus.Register(event.NewInMemorySubscriber(func(ctx context.Context, e backoffice.SubscriptionMemberRemoved) error {
		if e.Primitives().ID == first.ID {
			return handlerErr
		}
		author, ok := vo.AuthorFromContext(ctx)
		require.True(t, ok)
		require.Equal(t, userID, author.ToPrimitives().Id)
		return nil
	}))
	failed := &failedEventsRepository{err: errors.New("cannot record failure")}
	consumer := infrastructure.NewOutboxConsumer(repo, failed, bus, registry, time.Second, logger.DummyLogger{})

	consumer.Poll(context.Background())
	require.Len(t, repo.pending, 2)
	require.Empty(t, repo.delivered)

	failed.err = nil
	consumer.Poll(context.Background())
	require.Equal(t, []string{first.ID, second.ID}, repo.delivered)
	require.Empty(t, repo.pending)
	require.Len(t, failed.recorded, 1)
	require.Equal(t, first, failed.recorded[0].metadata)
	require.ErrorIs(t, failed.recorded[0].cause, handlerErr)
}

func TestOutboxConsumerRecordsPanicsAndPreservesOriginalPayload(t *testing.T) {
	t.Parallel()
	metadata := membershipRemovedPrimitives()
	payload := json.RawMessage(`{"data":{"user_id":"example"},"extra_field":"preserved"}`)
	repo := &deliveryRepository{pending: []event.Primitives{metadata}, rawPayload: payload}
	failed := &failedEventsRepository{}
	registry := event.NewBuilderRegistry()
	registry.Register(backoffice.SubscriptionMemberRemovedType, backoffice.NewSubscriptionMemberRemovedBuilder())
	bus := infrastructure.NewInMemoryEventBus(make(map[event.Type][]event.Subscriber))
	bus.Register(event.NewInMemorySubscriber(func(context.Context, backoffice.SubscriptionMemberRemoved) error {
		panic("subscriber failure")
	}))
	consumer := infrastructure.NewOutboxConsumer(repo, failed, bus, registry, time.Second, logger.DummyLogger{})

	consumer.Poll(context.Background())
	require.Empty(t, repo.pending)
	require.Len(t, failed.recorded, 1)
	require.Equal(t, metadata, failed.recorded[0].metadata)
	require.Equal(t, payload, failed.recorded[0].payload)
	require.ErrorContains(t, failed.recorded[0].cause, "subscriber failure")
}

func TestOutboxConsumerStoresPayloadWhenDecodingFails(t *testing.T) {
	t.Parallel()
	metadata := membershipRemovedPrimitives()
	payload := json.RawMessage(`{"data":[]}`)
	repo := &deliveryRepository{pending: []event.Primitives{metadata}, rawPayload: payload}
	failed := &failedEventsRepository{}
	bus := infrastructure.NewInMemoryEventBus(nil)
	consumer := infrastructure.NewOutboxConsumer(repo, failed, bus, event.NewBuilderRegistry(), time.Second, logger.DummyLogger{})

	consumer.Poll(context.Background())
	require.Empty(t, repo.pending)
	require.Len(t, failed.recorded, 1)
	require.Equal(t, payload, failed.recorded[0].payload)
	require.ErrorContains(t, failed.recorded[0].cause, "decode event")
}
