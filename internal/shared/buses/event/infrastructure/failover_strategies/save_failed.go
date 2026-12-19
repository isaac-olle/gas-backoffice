package failover_strategies

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
)

// SaveFailed records a delivery after retry has exhausted its attempts.
type SaveFailed struct {
	failed event.FailedEventsRepository
}

func NewSaveFailed(failed event.FailedEventsRepository) *SaveFailed {
	return &SaveFailed{failed: failed}
}

func (s *SaveFailed) ManageEvent(ctx context.Context, evt event.Event, subscriberID string, cause error) error {
	if s.failed == nil {
		return cause
	}
	if recordErr := s.failed.RecordFailure(ctx, evt, subscriberID, cause); recordErr != nil {
		return recordErr
	}
	return nil
}
