package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/infrastructure/helpers/oidc"
)

const authorizeTimeout = 10 * time.Second

var _ auth.IdpConnector = (*OidcAuthorizer)(nil)

// OidcAuthorizer parla amb el nostre propi authorization server per HTTP, encara
// que avui visqui al mateix procés. El backoffice és un client OIDC més del gas
// i el tracta com un servei extern: el dia que /v1/oauth2/* se'n vagi a gas-protocol,
// només canvia GAS_PROTOCOL_URL.
//
// /v1/oauth2/authorize respon 302 amb el Location cap a l'IdP federat. El client no
// segueix redireccions a propòsit — el que volem és aquesta capçalera, que
// retornem perquè el LoginHandler hi enviï el navegador de l'usuari.
type OidcAuthorizer struct {
	client            *http.Client
	requestBuilder    *oidc.RequestBuilder
	authorizeEndpoint string
	clientId          string
	redirectUri       string
}

func NewOidcAuthorizer(
	requestBuilder *oidc.RequestBuilder,
	authorizeEndpoint string,
	clientId string,
	redirectUri string,
) *OidcAuthorizer {
	return &OidcAuthorizer{
		client: &http.Client{
			Timeout: authorizeTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		requestBuilder:    requestBuilder,
		authorizeEndpoint: authorizeEndpoint,
		clientId:          clientId,
		redirectUri:       redirectUri,
	}
}

func (a *OidcAuthorizer) Connect(
	ctx context.Context,
	idp *auth.IdpConfig,
	bindingHash auth.LoginBindingHash,
) (string, error) {
	requestURL, err := a.requestBuilder.Build(a.redirectUri, a.clientId, idp.IdpReferenceName, a.authorizeEndpoint, bindingHash)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return "", fmt.Errorf("oidc: build authorize request: %w", err)
	}

	resp, err := a.client.Do(req)
	if err != nil {
		var requestErr *url.Error
		if errors.As(err, &requestErr) {
			// The outer error contains the authorization URL, including state.
			err = requestErr.Err
		}
		return "", fmt.Errorf("oidc: call authorize endpoint: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < http.StatusMultipleChoices || resp.StatusCode >= http.StatusBadRequest {
		return "", fmt.Errorf("oidc: authorize endpoint returned %d", resp.StatusCode)
	}

	location := resp.Header.Get("Location")
	if location == "" {
		return "", fmt.Errorf("oidc: authorize endpoint returned %d without a Location header", resp.StatusCode)
	}

	return location, nil
}
