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

func TestDecrementUserTotalOnUserDeleted(t *testing.T) {
	t.Parallel()

	t.Run("decrements the author carried by the event", func(t *testing.T) {
		t.Parallel()
		spy := &totalsSpy{}

		err := handlers.NewDecrementUserTotalOnUserDeleted(spy).Handle(t.Context(), userManagerEvents.UserDeleted{AuthorID: "author-2"})

		require.NoError(t, err)
		assert.Equal(t, []adjustment{{"decrement", totals.TableUsers, totals.GroupAuthor, "author-2"}}, spy.got)
	})

	t.Run("returns the counter failure", func(t *testing.T) {
		t.Parallel()
		counterErr := errors.New("total update failed")
		spy := &totalsSpy{failGroup: totals.GroupAuthor, err: counterErr}

		err := handlers.NewDecrementUserTotalOnUserDeleted(spy).Handle(t.Context(), userManagerEvents.UserDeleted{AuthorID: "author-2"})

		require.ErrorIs(t, err, counterErr)
	})
}
