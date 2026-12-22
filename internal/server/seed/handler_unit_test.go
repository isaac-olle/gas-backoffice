package seed

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	clientCreateCmd "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/create"
	idpCreateCmd "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/identity_providers/application/create"
	prCreateCmd "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/application/create"
	scopeAddAllowedClientCmd "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/add_allowed_client"
	scopeCreateCmd "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/create"
	clientSecretCreateCmd "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/client_secrets/application/create"
	subscriptionCreateCmd "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/application/create"
	createAdminCmd "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users/application/create_user"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/handlerstest"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type seedRepoStub struct {
	seeded     bool
	checkErr   error
	markErr    error
	checkCalls int
	markCalls  int
}

func (r *seedRepoStub) IsSeeded(context.Context) (bool, error) {
	r.checkCalls++
	return r.seeded, r.checkErr
}
func (r *seedRepoStub) MarkSeeded(context.Context) error {
	r.markCalls++
	return r.markErr
}

type seedExecutorStub struct {
	err      error
	ctx      context.Context
	commands []command.Command
}

func (*seedExecutorStub) SingleExecution(context.Context, command.Command) error { return nil }
func (e *seedExecutorStub) MultipleExecution(ctx context.Context, commands ...command.Command) error {
	e.ctx = ctx
	e.commands = commands
	return e.err
}

const (
	backofficeResourceID = "d1b2c3d4-e5f6-7890-abcd-ef1234567890"
	openidScopeID        = "e1b2c3d4-e5f6-7890-abcd-ef1234567890"
	clientID             = "c1b2c3d4-e5f6-7890-abcd-ef1234567890"
	idpID                = "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	subscriptionID       = "b1b2c3d4-e5f6-7890-abcd-ef1234567890"
	auditResourceID      = "f1b2c3d4-e5f6-7890-abcd-ef1234567890"
	auditErrorsID        = "f2b2c3d4-e5f6-7890-abcd-ef1234567890"
	auditEventsID        = "f3b2c3d4-e5f6-7890-abcd-ef1234567890"
	auditTotalsID        = "f4b2c3d4-e5f6-7890-abcd-ef1234567890"
)

// validSeedBody holds the first admin, the subscription, the Backoffice and Audit resources with
// their scopes, the User Manager client and one identity provider.
var validSeedBody = `{"admin":{"name":"Admin","email":"admin@example.com"},"subscription":{"id":"` + subscriptionID + `","name":"Main"},` +
	`"protected_resources":{` +
	`"backoffice":{"id":"` + backofficeResourceID + `","name":"API","url":"http://localhost:8080","scopes":[{"id":"` + openidScopeID + `","name":"openid"}]},` +
	`"audit":{"id":"` + auditResourceID + `","name":"Gas Audit","url":"http://localhost:8081","scopes":[` +
	`{"id":"` + auditErrorsID + `","name":"read:errors"},{"id":"` + auditEventsID + `","name":"read:events"},{"id":"` + auditTotalsID + `","name":"read:totals"}]}},` +
	`"client":{"id":"` + clientID + `","name":"Backoffice","redirect_uris":["https://app.example/callback"],"secret":"client-secret"},` +
	`"identity_providers":[{"id":"` + idpID + `","reference_name":"google","name":"Google","issuer":"https://issuer.example","client_id":"client-id","authorization_endpoint":"https://issuer.example/auth","token_endpoint":"https://issuer.example/token","jwks_uri":"https://issuer.example/jwks"}]}`

// seedCommandCount is the number of commands the valid body produces.
const seedCommandCount = 15

func TestHandler_Execute_CommandOrder(t *testing.T) {
	t.Parallel()

	executor := &seedExecutorStub{}
	_, c := handlerstest.NewCtx(http.MethodPost, strings.NewReader(validSeedBody))

	NewHandler(&seedRepoStub{}, executor).Execute(c)

	require.Equal(t, http.StatusCreated, c.Writer.Status())
	got := make([]command.Type, 0, len(executor.commands))
	for _, cmd := range executor.commands {
		got = append(got, cmd.Type())
	}
	assert.Equal(t, []command.Type{
		createAdminCmd.CommandType,
		subscriptionCreateCmd.CommandType,
		prCreateCmd.CommandType, scopeCreateCmd.CommandType, // Backoffice resource and its scope
		prCreateCmd.CommandType, scopeCreateCmd.CommandType, scopeCreateCmd.CommandType, scopeCreateCmd.CommandType, // Audit resource and its scopes
		clientCreateCmd.CommandType,
		clientSecretCreateCmd.CommandType,
		scopeAddAllowedClientCmd.CommandType,                                                                             // Backoffice scope
		scopeAddAllowedClientCmd.CommandType, scopeAddAllowedClientCmd.CommandType, scopeAddAllowedClientCmd.CommandType, // Audit scopes
		idpCreateCmd.CommandType,
	}, got)
}

func TestHandler_Execute_GrantsEveryScopeToTheClient(t *testing.T) {
	t.Parallel()
	body := strings.Replace(validSeedBody, `"name":"openid"}`, `"name":"openid"},{"id":"9dbc3329-0286-40da-a267-3ebe68781434","name":"clients:list"}`, 1)
	executor := &seedExecutorStub{}
	w, c := handlerstest.NewCtx(http.MethodPost, strings.NewReader(body))
	NewHandler(&seedRepoStub{}, executor).Execute(c)
	require.Equal(t, http.StatusCreated, w.Code)
	var created, granted int
	for _, cmd := range executor.commands {
		switch cmd.Type() {
		case scopeCreateCmd.CommandType:
			created++
		case scopeAddAllowedClientCmd.CommandType:
			granted++
		}
	}
	assert.Equal(t, 5, created)
	assert.Equal(t, 5, granted)
}

func TestHandler_Execute_RequiresBothProtectedResources(t *testing.T) {
	t.Parallel()

	for name, body := range map[string]string{
		"missing protected resources": strings.Replace(validSeedBody, `"protected_resources":`, `"unused":`, 1),
		"missing audit resource":      strings.Replace(validSeedBody, `"audit":`, `"unused":`, 1),
		"missing backoffice resource": strings.Replace(validSeedBody, `"backoffice":`, `"unused":`, 1),
		"audit resource without scopes": strings.Replace(validSeedBody,
			`"scopes":[{"id":"`+auditErrorsID+`","name":"read:errors"},{"id":"`+auditEventsID+`","name":"read:events"},{"id":"`+auditTotalsID+`","name":"read:totals"}]`,
			`"scopes":[]`, 1),
		"invalid audit resource id": strings.Replace(validSeedBody, auditResourceID, "invalid", 1),
		"invalid audit scope id":    strings.Replace(validSeedBody, auditTotalsID, "invalid", 1),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			executor := &seedExecutorStub{}
			_, c := handlerstest.NewCtx(http.MethodPost, strings.NewReader(body))

			NewHandler(&seedRepoStub{}, executor).Execute(c)

			assert.Equal(t, http.StatusBadRequest, c.Writer.Status())
			assert.Empty(t, executor.commands)
		})
	}
}

func TestHandler_Execute(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		body         string
		seeded       bool
		checkErr     error
		markErr      error
		executorErr  error
		wantStatus   int
		wantCommands int
		wantCheck    int
	}{
		{name: "invalid json", body: `{`, wantStatus: http.StatusBadRequest},
		{name: "already seeded", body: validSeedBody, seeded: true, wantStatus: http.StatusConflict, wantCheck: 1},
		{name: "seed state query failed", body: validSeedBody, checkErr: errors.New("query failed"), wantStatus: http.StatusInternalServerError, wantCheck: 1},
		{name: "invalid protected resource id", body: strings.Replace(validSeedBody, backofficeResourceID, "invalid", 1), wantStatus: http.StatusBadRequest, wantCheck: 1},
		{name: "invalid client id", body: strings.Replace(validSeedBody, clientID, "invalid", 1), wantStatus: http.StatusBadRequest, wantCheck: 1},
		{name: "invalid scope id", body: strings.Replace(validSeedBody, openidScopeID, "invalid", 1), wantStatus: http.StatusBadRequest, wantCheck: 1},
		{name: "invalid identity provider id", body: strings.Replace(validSeedBody, idpID, "invalid", 1), wantStatus: http.StatusBadRequest, wantCheck: 1},
		{name: "application command failed", body: validSeedBody, executorErr: app_errors.BadRequestError("SEED_REJECTED"), wantStatus: http.StatusUnprocessableEntity, wantCheck: 1, wantCommands: seedCommandCount},
		{name: "unexpected command failure", body: validSeedBody, executorErr: errors.New("command failed"), wantStatus: http.StatusInternalServerError, wantCheck: 1, wantCommands: seedCommandCount},
		{name: "marking seed failed", body: validSeedBody, markErr: errors.New("write failed"), wantStatus: http.StatusInternalServerError, wantCheck: 1, wantCommands: seedCommandCount},
		{name: "success", body: validSeedBody, wantStatus: http.StatusCreated, wantCheck: 1, wantCommands: seedCommandCount},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &seedRepoStub{seeded: tt.seeded, checkErr: tt.checkErr, markErr: tt.markErr}
			executor := &seedExecutorStub{err: tt.executorErr}
			h := NewHandler(repo, executor)
			w, c := handlerstest.NewCtx(http.MethodPost, strings.NewReader(tt.body))
			h.Execute(c)

			assert.Equal(t, tt.wantStatus, c.Writer.Status())
			assert.Equal(t, tt.wantCheck, repo.checkCalls)
			assert.Equal(t, tt.wantCommands, len(executor.commands))
			if tt.wantCommands == 0 {
				assert.Zero(t, repo.markCalls)
				return
			}
			if tt.executorErr != nil {
				assert.Zero(t, repo.markCalls)
				return
			}
			assert.Equal(t, 1, repo.markCalls)
			if tt.wantStatus == http.StatusCreated {
				var response struct {
					AdminId string `json:"admin_id"`
				}
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
				assert.NotEmpty(t, response.AdminId)
				author, ok := vo.AuthorFromContext(executor.ctx)
				assert.True(t, ok)
				if ok {
					assert.Equal(t, vo.SystemAdministratorRole, author.Role)
					subscriptionID, found := ids.SubscriptionIdFromContext(executor.ctx)
					assert.True(t, found)
					assert.NotEmpty(t, subscriptionID.String())
				}
			}
		})
	}
}
