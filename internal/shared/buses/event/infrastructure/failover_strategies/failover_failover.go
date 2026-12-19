package failover_strategies

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/logger"
)

// FinalFailover logs a delivery that no earlier strategy could handle.
type FinalFailover struct {
	log logger.Logger
}

func NewFinalFailover(log logger.Logger) *FinalFailover {
	return &FinalFailover{log: log}
}

func (f *FinalFailover) ManageEvent(_ context.Context, evt event.Event, subscriberID string, cause error) error {
	f.log.Error("event bus: failover could not handle subscriber delivery",
		logger.Field{Key: "event_id", Value: evt.Id()},
		logger.Field{Key: "subscriber_id", Value: subscriberID},
		logger.Field{Key: "error", Value: cause.Error()})
	return nil
}
