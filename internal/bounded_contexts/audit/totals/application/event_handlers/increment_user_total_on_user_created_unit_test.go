package event_handlers_test

import (
	"errors"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals"
	handlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals/application/event_handlers"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIncrementUserTotalOnUserCreated(t *testing.T) {
	t.Parallel()

	t.Run("increments the counter of the user's author", func(t *testing.T) {
		t.Parallel()
		spy := &totalsSpy{}

		err := handlers.NewIncrementUserTotalOnUserCreated(spy, userAuthors{author: "author-1"}).
			Handle(t.Context(), userManagerEvents.UserCreated{})

		require.NoError(t, err)
		assert.Equal(t, []adjustment{{"increment", totals.TableUsers, totals.GroupAuthor, "author-1"}}, spy.got)
	})

	t.Run("returns the author lookup failure without adjusting", func(t *testing.T) {
		t.Parallel()
		lookupErr := errors.New("no author")
		spy := &totalsSpy{}

		err := handlers.NewIncrementUserTotalOnUserCreated(spy, userAuthors{err: lookupErr}).
			Handle(t.Context(), userManagerEvents.UserCreated{})

		require.ErrorIs(t, err, lookupErr)
		assert.Empty(t, spy.got)
	})

	t.Run("returns the counter failure", func(t *testing.T) {
		t.Parallel()
		counterErr := errors.New("total update failed")
		spy := &totalsSpy{failGroup: totals.GroupAuthor, err: counterErr}

		err := handlers.NewIncrementUserTotalOnUserCreated(spy, userAuthors{author: "author-1"}).
			Handle(t.Context(), userManagerEvents.UserCreated{})

		require.ErrorIs(t, err, counterErr)
	})
}
