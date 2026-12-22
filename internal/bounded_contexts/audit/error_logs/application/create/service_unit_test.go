package create_test

import (
	"context"
	"fmt"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"testing"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/error_logs"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/error_logs/application/create"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubRepository struct {
	err    error
	gotLog error_logs.ErrorLog
}

type stubTotals struct {
	error_logs.TotalsRepository
	increments int
	err        error
}

func (s *stubTotals) Increment(context.Context, string, string) error {
	s.increments++
	return s.err
}

// stubUnitOfWork runs the function and records that it ran inside the unit of work.
type stubUnitOfWork struct{ runs int }

func (u *stubUnitOfWork) Do(ctx context.Context, fn func(context.Context) error) error {
	u.runs++
	return fn(ctx)
}

func (s *stubRepository) Save(_ context.Context, errorLog error_logs.ErrorLog) (bool, error) {
	s.gotLog = errorLog
	return s.err == nil, s.err
}

func (s *stubRepository) List(context.Context, criteria.PageRequest) (criteria.Page[error_logs.ErrorLog], error) {
	return criteria.Page[error_logs.ErrorLog]{}, nil
}

func TestCreate(t *testing.T) {
	t.Parallel()

	occurredAt := time.Now()

	tests := []struct {
		name       string
		cmd        *create.Command
		repoErr    error
		wantErr    bool
		wantResult error_logs.ErrorLog
	}{
		{
			name: "saves the error log built from the command",
			cmd: create.NewCommand(
				"e1", "INTERNAL", "X", "boom",
				map[string]any{"k": "v"}, []string{"cause1"}, map[string]any{"trace": true},
				"req-1", &occurredAt,
			),
			wantResult: error_logs.ErrorLog{
				ErrorId:     "e1",
				Type:        "INTERNAL",
				Code:        "X",
				Description: "boom",
				Details:     map[string]any{"k": "v"},
				Cause:       []string{"cause1"},
				StackTrace:  map[string]any{"trace": true},
				RequestId:   "req-1",
				OccurredAt:  &occurredAt,
			},
		},
		{
			name:    "returns error when repo errors",
			cmd:     create.NewCommand("e1", "INTERNAL", "X", "boom", nil, nil, nil, "", nil),
			repoErr: fmt.Errorf("db error"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &stubRepository{err: tt.repoErr}

			totals := &stubTotals{}
			err := create.NewService(repo, totals, &stubUnitOfWork{}).Create(t.Context(), tt.cmd)

			if tt.wantErr {
				require.Zero(t, totals.increments)
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantResult, repo.gotLog)
			require.Equal(t, 1, totals.increments)
		})
	}
}

func TestCreateFailsWhenTheTotalCannotBeIncremented(t *testing.T) {
	t.Parallel()
	uow := &stubUnitOfWork{}
	totals := &stubTotals{err: fmt.Errorf("totals down")}
	err := create.NewService(&stubRepository{}, totals, uow).Create(t.Context(), create.NewCommand("e1", "INTERNAL", "X", "boom", nil, nil, nil, "", nil))
	require.Error(t, err)
	require.Equal(t, 1, uow.runs)
	require.Equal(t, 1, totals.increments)
}
