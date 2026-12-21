package initiate_login_test

import (
	"context"
	"crypto/sha256"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/application/initiate_login"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/stretchr/testify/require"
)

func TestInitiate(t *testing.T) {
	tests := []struct {
		name          string
		referenceName string
		repoErr       error
		connectorErr  error
		wantURL       string
		wantCode      app_errors.ErrorCode
		missing       bool
	}{
		{name: "connects to the configured provider", referenceName: "google", wantURL: "https://idp.example/authorize"},
		{name: "connects to Microsoft", referenceName: "microsoft", wantURL: "https://idp.example/authorize"},
		{name: "connects to another configured provider", referenceName: "company-sso", wantURL: "https://idp.example/authorize"},
		{name: "rejects missing provider", referenceName: "missing", missing: true, wantCode: auth.ErrIdentityProviderNotFound},
		{name: "rejects an empty provider name", referenceName: "", wantCode: auth.ErrInvalidIdpReferenceName},
		{name: "rejects an invalid provider name", referenceName: "not valid", wantCode: auth.ErrInvalidIdpReferenceName},
		{name: "wraps provider lookup failures", referenceName: "google", repoErr: errInitiateLogin, wantCode: auth.ErrInitiateLoginFailed},
		{name: "wraps connector failures", referenceName: "google", connectorErr: errInitiateLogin, wantCode: auth.ErrInitiateLoginFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &idpConfigRepositoryStub{idp: validIdp(), err: tt.repoErr}
			repo.idp.IdpReferenceName = tt.referenceName
			if tt.missing {
				repo.idp = nil
			}
			connector := &idpConnectorStub{url: "https://idp.example/authorize", err: tt.connectorErr}
			got, err := initiate_login.NewService(repo, connector).Initiate(context.Background(), initiate_login.NewQuery(tt.referenceName))
			if tt.wantCode != "" {
				require.Error(t, err)
				var appErr *app_errors.AppError
				require.ErrorAs(t, err, &appErr)
				require.Equal(t, tt.wantCode, appErr.Code)
				if tt.missing {
					require.Nil(t, connector.got)
				}
				return
			}
			require.NoError(t, err)
			result, ok := got.(initiate_login.Result)
			require.True(t, ok)
			require.Equal(t, tt.wantURL, result.AuthorizationURL)
			require.NotEmpty(t, result.LoginBinding)
			require.Equal(t, auth.LoginBindingHash(sha256.Sum256([]byte(result.LoginBinding))), connector.gotBindingHash)
			require.Same(t, repo.idp, connector.got)
			require.Equal(t, tt.referenceName, repo.gotName.String())
		})
	}
}
