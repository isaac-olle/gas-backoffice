package initiate_login

import (
	"context"
	"crypto/rand"
	"crypto/sha256"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/vos"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
)

type Result struct {
	AuthorizationURL string
	LoginBinding     string
}

type Service struct {
	idpConfigRepo auth.IdpConfigRepository
	connector     auth.IdpConnector
}

func NewService(
	idpConfigRepo auth.IdpConfigRepository,
	connector auth.IdpConnector,
) *Service {
	return &Service{
		idpConfigRepo: idpConfigRepo,
		connector:     connector,
	}
}

func (s *Service) Initiate(ctx context.Context, qry *Query) (any, error) {
	idpName, err := vos.NewFromString(qry.idpReferenceName)
	if err != nil {
		return nil, app_errors.BadRequestError(auth.ErrInvalidIdpReferenceName).
			WithDescription("invalid idp reference name").WithCause(err, false).
			WithDetails(map[string]interface{}{
				"idpReferenceName": qry.idpReferenceName,
			})
	}
	idp, err := s.idpConfigRepo.FindByReferenceName(ctx, idpName)
	if err != nil {
		return nil, app_errors.InternalError(auth.ErrInitiateLoginFailed).
			WithDescription("idp not found").WithCause(err, false)
	}

	if idp == nil {
		return nil, app_errors.NotFoundError(auth.ErrIdentityProviderNotFound).
			WithDescription("identity provider not found or disabled")
	}

	loginBinding := rand.Text()
	authURL, err := s.connector.Connect(ctx, idp, sha256.Sum256([]byte(loginBinding)))
	if err != nil {
		return nil, app_errors.InternalError(auth.ErrInitiateLoginFailed).
			WithDescription("failed to initiate login").WithCause(err, false)
	}

	return Result{AuthorizationURL: authURL, LoginBinding: loginBinding}, nil
}
