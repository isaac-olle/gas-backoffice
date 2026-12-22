package clients_test

import (
	"errors"
	"net/http"
	"testing"

	aggregate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	"github.com/isaac-olle/gas-backoffice/internal/server/backoffice/handlers/clients"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/handlerstest"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/helpers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListClientsHandler(t *testing.T) {
	t.Parallel()
	item, err := aggregate.FromPrimitives(aggregate.ClientPrimitives{Id: handlerstest.ClientID, Name: "My App", SubscriptionId: handlerstest.SubscriptionID})
	require.NoError(t, err)

	tests := []struct {
		name      string
		hasOwner  bool
		busResult any
		busErr    error
		wantErr   bool
		wantLen   int
	}{
		{name: "missing subscription owner returns unauthorized", wantErr: true},
		{name: "bus_error_returns_error", hasOwner: true, busErr: errors.New("db"), wantErr: true},
		{name: "empty_list_returns_200", hasOwner: true, busResult: criteria.Page[*aggregate.Client]{}, wantLen: 0},
		{name: "success_returns_200", hasOwner: true, busResult: criteria.Page[*aggregate.Client]{Items: []*aggregate.Client{item}, Total: 9}, wantLen: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			bus := handlerstest.NewQueryBus(tt.busResult, tt.busErr)
			h := clients.NewListClientsHandler(bus)

			_, c := handlerstest.NewCtx(http.MethodGet, nil)
			if tt.hasOwner {
				owner, _ := ids.NewSubscriptionIdFromString(handlerstest.SubscriptionID)
				c.Request = c.Request.WithContext(vo.WithSubscriptionOwner(c.Request.Context(), owner))
			}
			result, err := h.Execute(c)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			primitives, ok := result.(helpers.ListPage[aggregate.ClientPrimitives])
			require.True(t, ok)
			assert.Len(t, primitives.Items, tt.wantLen)
			assert.NotNil(t, primitives.Items)
			assert.Equal(t, tt.busResult.(criteria.Page[*aggregate.Client]).Total, primitives.Pagination.Total)
			require.NoError(t, h.Success(c, result))
			assert.Equal(t, http.StatusOK, c.Writer.Status())
		})
	}
}

func TestListClientsHandler_Default(t *testing.T) {
	t.Parallel()
	h := clients.NewListClientsHandler(handlerstest.NewQueryBus(nil, nil))
	_, c := handlerstest.NewCtx(http.MethodGet, nil)
	h.Default(c)
	assert.Equal(t, http.StatusInternalServerError, c.Writer.Status())
}

func TestListClientsHandler_MissingOwner(t *testing.T) {
	t.Parallel()
	h := clients.NewListClientsHandler(handlerstest.NewQueryBus(nil, nil))
	_, c := handlerstest.NewCtx(http.MethodGet, nil)
	_, err := h.Execute(c)
	assert.Error(t, err)
}
