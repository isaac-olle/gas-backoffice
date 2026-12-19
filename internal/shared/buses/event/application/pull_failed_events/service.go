package pull_failed_events

import (
	"context"
	"errors"
	"fmt"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/logger"
)

type Service struct {
	repository event.FailedEventsRepository
	registry   event.SubscriberRegistry
	sender     event.SubscriberSender
	failover   event.FailoverStrategy
	logger     logger.Logger
}

func NewService(
	repository event.FailedEventsRepository,
	registry event.SubscriberRegistry,
	sender event.SubscriberSender,
	failover event.FailoverStrategy,
	log logger.Logger,
) *Service {
	return &Service{repository: repository, registry: registry, sender: sender, failover: failover, logger: log}
}

// Pull schedules the failed deliveries that were pending when this pass started.
func (s *Service) Pull(ctx context.Context) {
	cutoff, err := s.repository.ReplayCutoff(ctx)
	if err != nil {
		s.logger.Error("failed events: read replay cutoff failed", logger.Field{Key: "error", Value: err.Error()})
		return
	}

	for ctx.Err() == nil {
		failed, err := s.repository.Pull(ctx, cutoff)
		if err != nil {
			s.logger.Error("failed events: pull failed", logger.Field{Key: "error", Value: err.Error()})
			if errors.Is(err, event.ErrCorruptEvent) {
				continue
			}
			return
		}
		if failed == nil {
			return
		}
		s.schedule(context.WithoutCancel(ctx), failed)
	}
}

func (s *Service) schedule(deliveryCtx context.Context, failed *event.FailedEvent) {
	if failed.Author != nil {
		deliveryCtx = vo.WithAuthor(deliveryCtx, failed.Author)
	}
	subscriber, err := s.registry.FindByID(failed.Event.Type(), failed.SubscriberID)
	if err != nil {
		s.manageFailure(deliveryCtx, failed, err)
		return
	}
	if err = s.sender.SendToSubscriber(deliveryCtx, failed.Event, subscriber, func(attemptErr error) {
		if attemptErr != nil {
			s.manageFailure(deliveryCtx, failed, attemptErr)
		}
	}); err != nil {
		s.manageFailure(deliveryCtx, failed, fmt.Errorf("schedule delivery: %w", err))
	}
}

func (s *Service) manageFailure(ctx context.Context, failed *event.FailedEvent, cause error) {
	if err := s.failover.ManageEvent(ctx, failed.Event, failed.SubscriberID, cause); err != nil {
		s.logger.Error("failed events: failover could not manage delivery",
			logger.Field{Key: "event_id", Value: failed.Event.Id()},
			logger.Field{Key: "subscriber_id", Value: failed.SubscriberID},
			logger.Field{Key: "error", Value: err.Error()})
	}
}
