package protected_resources_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"testing"

	ids2 "github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	clientCreateForPR "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/create_for_pr"
	prCreate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/application/create"
	scopeProvision "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/create_scopes_for_pr_client"
	prHandlers "github.com/isaac-olle/gas-backoffice/internal/server/backoffice/handlers/protected_resources"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/handlerstest"
	commandmocks "github.com/isaac-olle/gas-backoffice/internal/shared/buses/command/mocks"
)

func TestCreateProtectedResourceWithCredentials(t *testing.T) {
	t.Parallel()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	publicDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	require.NoError(t, err)
	publicPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicDER})
	clientID := ids2.NewClientId()
	keyID := ids2.NewClientAssertionKeyId()
	secretID := ids2.NewClientSecretId()
	body, err := json.Marshal(map[string]any{
		"name": "My PR",
		"client": map[string]any{
			"client_id": clientID.String(),
			"client_assertion_key": map[string]string{
				"client_assertion_key_id": keyID.String(),
				"public_key":              string(publicPEM),
			},
			"client_secret":    "test-client-secret",
			"client_secret_id": secretID.String(),
		},
	})
	require.NoError(t, err)

	executor := commandmocks.NewMockCommandExecutor(t)
	executor.On("MultipleExecution", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil).Once()
	handler := prHandlers.NewCreateProtectedResourceHandler(executor, handlerstest.ValidPrIdExtractor(), handlerstest.ValidSubscriptionIdExtractor())
	w, c := handlerstest.NewCtx(http.MethodPut, bytes.NewReader(body))
	result, err := handler.Execute(c)
	require.NoError(t, err)
	require.NoError(t, handler.Success(c, result))
	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	assert.NotContains(t, response, "client_id")
	assert.Equal(t, keyID.String(), response["client_assertion_key_id"])
	assert.Equal(t, secretID.String(), response["client_secret_id"])
	assert.NotContains(t, w.Body.String(), "test-client-secret")
}

func TestCreateProtectedResourceHandler(t *testing.T) {
	t.Parallel()
	const clientID = "c1b2c3d4-e5f6-4789-abcd-ef1234567890"
	const validBody = `{"name":"My PR","client":{"client_id":"` + clientID + `"}}`
	tests := []struct {
		name             string
		body             io.Reader
		prIdFn           func(context.Context) (ids2.ProtectedResourceId, bool)
		subscriptionIdFn func(context.Context) (ids2.SubscriptionId, bool)
		busErr           error
		wantErr          bool
		wantStatus       int
	}{
		{
			name:             "missing_pr_id_returns_error",
			body:             handlerstest.JsonBody(map[string]string{"name": "My PR"}),
			prIdFn:           handlerstest.MissingPrIdExtractor(),
			subscriptionIdFn: handlerstest.ValidSubscriptionIdExtractor(),
			wantErr:          true,
		},
		{
			name:             "missing_subscription_id_returns_error",
			body:             handlerstest.JsonBody(map[string]string{"name": "My PR"}),
			prIdFn:           handlerstest.ValidPrIdExtractor(),
			subscriptionIdFn: handlerstest.MissingSubscriptionIdExtractor(),
			wantErr:          true,
		},
		{
			name:             "invalid_body_returns_error",
			body:             bytes.NewBufferString(`{}`),
			prIdFn:           handlerstest.ValidPrIdExtractor(),
			subscriptionIdFn: handlerstest.ValidSubscriptionIdExtractor(),
			wantErr:          true,
		},
		{
			name:             "client_id_is_required",
			body:             bytes.NewBufferString(`{"name":"My PR","client":{}}`),
			prIdFn:           handlerstest.ValidPrIdExtractor(),
			subscriptionIdFn: handlerstest.ValidSubscriptionIdExtractor(),
			wantErr:          true,
		},
		{
			name:             "assertion_key_requires_id",
			body:             bytes.NewBufferString(`{"name":"My PR","client":{"client_id":"` + clientID + `","client_assertion_key":{"public_key":"example"}}}`),
			prIdFn:           handlerstest.ValidPrIdExtractor(),
			subscriptionIdFn: handlerstest.ValidSubscriptionIdExtractor(),
			wantErr:          true,
		},
		{
			name:             "client_secret_requires_id",
			body:             bytes.NewBufferString(`{"name":"My PR","client":{"client_id":"` + clientID + `","client_secret":"example"}}`),
			prIdFn:           handlerstest.ValidPrIdExtractor(),
			subscriptionIdFn: handlerstest.ValidSubscriptionIdExtractor(),
			wantErr:          true,
		},
		{
			name:             "bus_error_returns_error",
			body:             bytes.NewBufferString(validBody),
			prIdFn:           handlerstest.ValidPrIdExtractor(),
			subscriptionIdFn: handlerstest.ValidSubscriptionIdExtractor(),
			busErr:           errors.New("bus error"),
			wantErr:          true,
		},
		{
			name:             "success_returns_201",
			body:             bytes.NewBufferString(validBody),
			prIdFn:           handlerstest.ValidPrIdExtractor(),
			subscriptionIdFn: handlerstest.ValidSubscriptionIdExtractor(),
			wantErr:          false,
			wantStatus:       http.StatusCreated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bus := handlerstest.NewCommandExecutor(tt.busErr)
			h := prHandlers.NewCreateProtectedResourceHandler(bus, tt.prIdFn, tt.subscriptionIdFn)

			w, c := handlerstest.NewCtx(http.MethodPut, tt.body)
			result, err := h.Execute(c)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.NoError(t, h.Success(c, result))
			assert.Equal(t, tt.wantStatus, c.Writer.Status())
			require.Len(t, bus.Calls, 1)
			assert.Equal(t, "MultipleExecution", bus.Calls[0].Method)
			assert.IsType(t, &prCreate.Command{}, bus.Calls[0].Arguments.Get(1))
			assert.IsType(t, &clientCreateForPR.Command{}, bus.Calls[0].Arguments.Get(2))
			assert.IsType(t, &scopeProvision.Command{}, bus.Calls[0].Arguments.Get(3))
			assert.JSONEq(t, `{}`, w.Body.String())
		})
	}
}

func TestCreateProtectedResourceHandler_Default(t *testing.T) {
	t.Parallel()
	bus := handlerstest.NewCommandExecutor(nil)
	h := prHandlers.NewCreateProtectedResourceHandler(bus, handlerstest.ValidPrIdExtractor(), handlerstest.ValidSubscriptionIdExtractor())
	_, c := handlerstest.NewCtx(http.MethodPost, nil)
	h.Default(c)
	assert.Equal(t, http.StatusInternalServerError, c.Writer.Status())
}
