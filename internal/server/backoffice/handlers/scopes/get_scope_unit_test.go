package scopes_test

import (
	"context"
	"errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	scopesAggregate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes"
	scopeHandlers "github.com/isaac-olle/gas-backoffice/internal/server/backoffice/handlers/scopes"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/handlerstest"
)

func validOwnerExtractor() func(context.Context) (ids.SubscriptionId, bool) {
	return func(_ context.Context) (ids.SubscriptionId, bool) {
		id, _ := ids.NewSubscriptionIdFromString(handlerstest.SubscriptionID)
		return id, true
	}
}

func missingOwnerExtractor() func(context.Context) (ids.SubscriptionId, bool) {
	return func(_ context.Context) (ids.SubscriptionId, bool) { return ids.SubscriptionId{}, false }
}

func TestGetScopeHandler(t *testing.T) {
	t.Parallel()
	validScope, _ := scopesAggregate.FromPrimitives(scopesAggregate.ScopePrimitives{
		Id:                  handlerstest.ScopeID,
		Name:                "read",
		ProtectedResourceId: handlerstest.PrID,
		SubscriptionId:      handlerstest.SubscriptionID,
	})

	tests := []struct {
		name       string
		scopeIdFn  func(context.Context) (ids.ScopeId, bool)
		busResult  any
		busErr     error
		wantErr    bool
		wantStatus int
	}{
		{
			name:      "missing_scope_id_returns_error",
			scopeIdFn: handlerstest.MissingScopeIdExtractor(),
			wantErr:   true,
		},
		{
			name:      "bus_error_returns_error",
			scopeIdFn: handlerstest.ValidScopeIdExtractor(),
			busErr:    errors.New("not found"),
			wantErr:   true,
		},
		{
			name:       "success_returns_200",
			scopeIdFn:  handlerstest.ValidScopeIdExtractor(),
			busResult:  validScope,
			wantErr:    false,
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bus := handlerstest.NewQueryBus(tt.busResult, tt.busErr)
			h := scopeHandlers.NewGetScopeHandler(bus, tt.scopeIdFn, validOwnerExtractor())

			_, c := handlerstest.NewCtx(http.MethodGet, nil)
			result, err := h.Execute(c)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.NoError(t, h.Success(c, result))
			assert.Equal(t, tt.wantStatus, c.Writer.Status())
		})
	}
}

func TestGetScopeHandler_MissingOwner(t *testing.T) {
	t.Parallel()
	bus := handlerstest.NewQueryBus(nil, nil)
	h := scopeHandlers.NewGetScopeHandler(bus, handlerstest.ValidScopeIdExtractor(), missingOwnerExtractor())
	_, c := handlerstest.NewCtx(http.MethodGet, nil)
	_, err := h.Execute(c)
	assert.Error(t, err)
}

func TestGetScopeHandler_Default(t *testing.T) {
	t.Parallel()
	bus := handlerstest.NewQueryBus(nil, nil)
	h := scopeHandlers.NewGetScopeHandler(bus, handlerstest.ValidScopeIdExtractor(), validOwnerExtractor())
	_, c := handlerstest.NewCtx(http.MethodGet, nil)
	h.Default(c)
	assert.Equal(t, http.StatusInternalServerError, c.Writer.Status())
}
