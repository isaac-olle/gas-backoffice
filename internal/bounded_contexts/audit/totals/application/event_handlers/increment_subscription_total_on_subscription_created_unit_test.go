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

func TestIncrementSubscriptionTotalOnSubscriptionCreated(t *testing.T) {
	t.Parallel()

	t.Run("adjusts the global counter", func(t *testing.T) {
		t.Parallel()
		spy := &totalsSpy{}

		err := handlers.NewIncrementSubscriptionTotalOnSubscriptionCreated(spy).Handle(t.Context(), userManagerEvents.SubscriptionCreated{})

		require.NoError(t, err)
		assert.Equal(t, []adjustment{{"increment", totals.TableSubscriptions, totals.GroupGlobal, ""}}, spy.got)
	})

	t.Run("returns the counter failure", func(t *testing.T) {
		t.Parallel()
		counterErr := errors.New("total update failed")

		err := handlers.NewIncrementSubscriptionTotalOnSubscriptionCreated(&totalsSpy{failGroup: totals.GroupGlobal, err: counterErr}).Handle(t.Context(), userManagerEvents.SubscriptionCreated{})

		require.ErrorIs(t, err, counterErr)
	})
}
