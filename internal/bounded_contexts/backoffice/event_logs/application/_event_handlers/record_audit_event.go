package _event_handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/event_logs"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type RecordAuditEvent struct {
	repo   event_logs.Repository
	totals event_logs.TotalsRepository
	uow    persistance.UnitOfWork
}

func NewRecordAuditEvent(repo event_logs.Repository, totals event_logs.TotalsRepository, uow persistance.UnitOfWork) *RecordAuditEvent {
	return &RecordAuditEvent{repo: repo, totals: totals, uow: uow}
}

func (s *RecordAuditEvent) Handle(ctx context.Context, evt event.Event) error {
	p := evt.Primitives()

	payload, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("audit: marshal event payload: %w", err)
	}

	rec := event_logs.EventLog{
		EventId:       p.ID,
		EventType:     p.Type,
		AggregateId:   p.AggregateID,
		AggregateType: p.AggregateType,
		Payload:       payload,
		OccurredAt:    p.OccurredOn,
	}

	if author, ok := vo.AuthorFromContext(ctx); ok {
		prims := author.ToPrimitives()
		rec.AuthorId = &prims.Id
		rec.AuthorRole = &prims.Role
	}

	return s.uow.Do(ctx, func(txCtx context.Context) error {
		inserted, err := s.repo.Save(txCtx, rec)
		if err != nil {
			return err
		}
		if !inserted {
			return nil
		}
		if err := s.totals.Increment(txCtx, "global", ""); err != nil {
			return fmt.Errorf("increment audit total for event %s: %w", evt.Id(), err)
		}
		return nil
	})
}
