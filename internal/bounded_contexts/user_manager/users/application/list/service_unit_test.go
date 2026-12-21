package list_test

import (
	"context"
	"errors"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users/application/list"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/require"
)

type listUsersRepository struct {
	users.TotalsRepository
	countAuthor string
	result      []*users.User
	err         error
	query       criteria.Criteria
}

func (r *listUsersRepository) Insert(context.Context, *users.User) error {
	panic("unexpected Insert call")
}

func (r *listUsersRepository) Save(context.Context, *users.User) error { return nil }
func (r *listUsersRepository) SearchById(context.Context, ids.UserId) (*users.User, error) {
	return nil, nil
}
func (r *listUsersRepository) Matching(_ context.Context, query criteria.Criteria) ([]*users.User, error) {
	r.query = query
	return r.result, r.err
}
func (r *listUsersRepository) SoftDelete(context.Context, ids.UserId) error { return nil }
func (r *listUsersRepository) HardDelete(context.Context, ids.UserId) error { return nil }

func (r *listUsersRepository) Total(_ context.Context, _ string, id string) (int64, error) {
	r.countAuthor = id
	return 8, nil
}

func TestList(t *testing.T) {
	t.Parallel()
	author := ids.NewUserId()
	rows := []*users.User{}
	tests := []struct {
		name    string
		repoErr error
		wantErr bool
	}{
		{name: "returns matching users"},
		{name: "wraps repository errors", repoErr: errors.New("database unavailable"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &listUsersRepository{result: rows, err: tt.repoErr}
			got, err := list.NewService(repo, repo).List(context.Background(), list.NewQuery(author, criteria.PageRequest{Limit: 50}))
			require.Equal(t, tt.wantErr, err != nil)
			if tt.wantErr {
				return
			}
			require.Equal(t, criteria.Page[*users.User]{Items: rows, Total: 8}, got)
			require.Equal(t, author.String(), repo.countAuthor)
			require.Equal(t, "author_id", repo.query.Filters[0].Field)
			require.Equal(t, author.String(), repo.query.Filters[0].Value)
		})
	}
}
