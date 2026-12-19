package list_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/error_logs"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/error_logs/application/list"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubRepository struct {
	result  []error_logs.ErrorLog
	err     error
	gotPage criteria.PageRequest
}

func (s *stubRepository) Save(_ context.Context, _ error_logs.ErrorLog) (bool, error) {
	return true, nil
}

func (s *stubRepository) List(_ context.Context, page criteria.PageRequest) (criteria.Page[error_logs.ErrorLog], error) {
	s.gotPage = page
	return criteria.Page[error_logs.ErrorLog]{Items: s.result, Total: 42}, s.err
}

func TestList(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		repoResult []error_logs.ErrorLog
		repoErr    error
		wantErr    bool
	}{
		{
			name:       "returns the latest errors capped at the limit",
			repoResult: []error_logs.ErrorLog{{ErrorId: "e1", Code: "X"}},
		},
		{
			name:    "returns error when repo errors",
			repoErr: fmt.Errorf("db error"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &stubRepository{result: tt.repoResult, err: tt.repoErr}

			page := criteria.PageRequest{Limit: 30, After: &criteria.PageKey{ID: "previous"}}
			result, err := list.NewService(repo).List(context.Background(), list.NewQuery(page))

			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, criteria.Page[error_logs.ErrorLog]{Items: repo.result, Total: 42}, result)
			assert.Equal(t, page, repo.gotPage)
		})
	}
}
