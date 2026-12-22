package create

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/error_logs"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

// Service persists an error log. There is nothing to validate: the error
// manager is the only caller and it already built every field from an
// *app_errors.AppError, so no VOs are involved.
type Service struct {
	repository error_logs.Repository
	totals     error_logs.TotalsRepository
	uow        persistance.UnitOfWork
}

func NewService(repository error_logs.Repository, totals error_logs.TotalsRepository, uow persistance.UnitOfWork) *Service {
	return &Service{repository: repository, totals: totals, uow: uow}
}

func (s *Service) Create(ctx context.Context, cmd *Command) error {
	errorLog := error_logs.ErrorLog{
		AuthorId:    cmd.authorId,
		AuthorRole:  cmd.authorRole,
		ErrorId:     cmd.errorId,
		Type:        cmd.errorType,
		Code:        cmd.code,
		Description: cmd.description,
		Details:     cmd.details,
		Cause:       cmd.cause,
		StackTrace:  cmd.stackTrace,
		RequestId:   cmd.requestId,
		OccurredAt:  cmd.occurredAt,
	}

	// The row and its total commit together: a failed increment rolls the row back.
	err := s.uow.Do(ctx, func(txCtx context.Context) error {
		inserted, err := s.repository.Save(txCtx, errorLog)
		if err != nil {
			return err
		}
		if !inserted {
			return nil
		}
		return s.totals.Increment(txCtx, "global", "")
	})
	if err != nil {
		return app_errors.InternalError(error_logs.ErrErrorLogNotSaved).WithCause(err, false)
	}
	return nil
}
