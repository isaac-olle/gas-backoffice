package workers_test

import (
	"context"
	"testing"
	"testing/synctest"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/workers"
	"github.com/stretchr/testify/require"
)

func TestQueuedTaskKeepsItsOwnAuthor(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		pool := workers.NewPool(1)
		first := &vo.UserAuthor{Id: ids.NewUserId(), Role: vo.SystemAdministratorRole}
		second := &vo.UserAuthor{Id: ids.NewUserId(), Role: vo.SystemAdministratorRole}
		release := make(chan struct{})
		received := make(chan ids.UserId, 2)
		recordAuthor := func(ctx context.Context) {
			author, ok := vo.AuthorFromContext(ctx)
			if !ok {
				t.Error("task context has no author")
				received <- ids.UserId{}
				return
			}
			received <- author.Id
		}

		pool.Process(vo.WithAuthor(t.Context(), first), func(ctx context.Context) {
			recordAuthor(ctx)
			<-release
		})
		pool.Process(vo.WithAuthor(t.Context(), second), recordAuthor)
		close(release)
		require.Equal(t, first.Id, <-received)
		require.Equal(t, second.Id, <-received)
	})
}
