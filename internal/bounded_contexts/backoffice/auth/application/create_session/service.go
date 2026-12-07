package create_session

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/domain/user_projection"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
)

type Result struct {
	AccessToken      string
	RefreshToken     string
	CSRFToken        string
	AccessExpiresAt  time.Time
	SessionExpiresAt time.Time
}

type Service struct {
	tokenClient           auth.TokenEndpointClient
	stateDecoder          auth.StateDecoder
	userProjection        user_projection.Repository
	tokenGenerator        auth.TokenGenerator
	refreshTokenGenerator auth.RefreshTokenGenerator
	csrfTokenGenerator    auth.CSRFTokenGenerator
	sessionRepository     auth.SessionRepository
	eventBus              event.Bus
}

func NewService(
	tokenClient auth.TokenEndpointClient,
	stateDecoder auth.StateDecoder,
	userProjection user_projection.Repository,
	tokenGenerator auth.TokenGenerator,
	refreshTokenGenerator auth.RefreshTokenGenerator,
	csrfTokenGenerator auth.CSRFTokenGenerator,
	sessionRepository auth.SessionRepository,
	eventBus event.Bus,
) *Service {
	return &Service{
		tokenClient:           tokenClient,
		stateDecoder:          stateDecoder,
		userProjection:        userProjection,
		tokenGenerator:        tokenGenerator,
		refreshTokenGenerator: refreshTokenGenerator,
		csrfTokenGenerator:    csrfTokenGenerator,
		sessionRepository:     sessionRepository,
		eventBus:              eventBus,
	}
}

func (s *Service) Exchange(ctx context.Context, qry *Query) (any, error) {
	//TODO aqui com apunta un redirect sha de mirar si el redirect conte error
	state, err := s.stateDecoder.DecodeState(qry.state)
	if err != nil {
		return nil, app_errors.BadRequestError(auth.ErrCannotExchangeToken).
			WithDescription("error while decoding token").WithCause(err, false)
	}
	bindingHash := sha256.Sum256([]byte(qry.loginBinding))
	if qry.loginBinding == "" || subtle.ConstantTimeCompare(bindingHash[:], state.LoginBindingHash[:]) != 1 {
		return nil, app_errors.BadRequestError(auth.ErrCannotExchangeToken).
			WithDescription("login state does not match this browser")
	}

	tokenResult, err := s.tokenClient.ExchangeCode(ctx, qry.code, state.CodeVerifier, state.IdpReferenceName)
	if err != nil {
		return nil, app_errors.InternalError(auth.ErrCannotExchangeToken).WithCause(err, false).WithDescription("error while exchanging code for token")
	}
	if !tokenResult.EmailVerified {
		return nil, app_errors.ForbiddenError(auth.ErrCannotExchangeToken).
			WithDescription("federated email address must be verified")
	}

	projection, err := s.userProjection.FindByEmail(ctx, tokenResult.Email)
	if err != nil {
		return nil, app_errors.ForbiddenError(auth.ErrCannotExchangeToken).
			WithDescription("user is not part of the system").WithCause(err, false)
	}

	session, err := auth.NewSessionWithMembershipsAndPicture(projection.UserId, projection.SystemRole, projection.AdminId, tokenResult.Picture, projection.Memberships, s.csrfTokenGenerator)
	if err != nil {
		return nil, app_errors.AddTrace(err)
	}
	if err = s.sessionRepository.SaveSession(ctx, session); err != nil {
		return nil, app_errors.InternalError(auth.ErrCannotCreateLoginSession).WithCause(err, false)
	}

	accessToken, err := s.tokenGenerator.Generate(ctx, session)
	if err != nil {
		return nil, app_errors.InternalError(auth.ErrCannotCreateLoginSession).WithCause(err, false)
	}
	refreshToken, err := s.refreshTokenGenerator.GenerateRefreshToken(ctx, session)
	if err != nil {
		return nil, app_errors.InternalError(auth.ErrCannotCreateLoginSession).WithCause(err, false)
	}

	s.eventBus.Publish(ctx, session.PullDomainEvents())

	return Result{
		AccessToken: accessToken, RefreshToken: refreshToken, CSRFToken: session.ToPrimitives().CSRFToken,
		AccessExpiresAt: session.AccessExpiresAt(), SessionExpiresAt: session.ExpiresAt(),
	}, nil
}
