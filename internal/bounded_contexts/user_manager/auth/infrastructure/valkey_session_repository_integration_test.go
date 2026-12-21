//go:build integration

package infrastructure_test

import (
	"context"
	"encoding/base64"
	"os"
	"testing"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	persistence "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/stretchr/testify/require"
	"github.com/valkey-io/valkey-go"
)

func TestIntegrationValkeySessionRepository(t *testing.T) {
	t.Parallel()
	options, err := valkey.ParseURL(os.Getenv("TEST_VALKEY_URL"))
	require.NoError(t, err, "set TEST_VALKEY_URL to a disposable Valkey server")
	client, err := valkey.NewClient(options)
	require.NoError(t, err)
	t.Cleanup(client.Close)
	otherClient, err := valkey.NewClient(options)
	require.NoError(t, err)
	t.Cleanup(otherClient.Close)

	encrypter, err := persistence.NewAESEncrypter(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	require.NoError(t, err)
	repo := infrastructure.NewValkeySessionRepository(client, encrypter)
	otherRepo := infrastructure.NewValkeySessionRepository(otherClient, encrypter)
	mapped := persistence.NewValkeyRepository[*auth.SessionPrimitives](client)
	checkSessionRepository(t, repo, otherRepo,
		func(ctx context.Context, id ids.SessionId) (string, error) {
			p, _, err := mapped.Find(ctx, "gas:backoffice:session:"+id.String())
			if err != nil || p == nil {
				return "", err
			}
			return p.CSRFToken, nil
		},
		func(ctx context.Context, id ids.SessionId) error {
			return client.Do(ctx, client.B().Pexpireat().Key("gas:backoffice:session:"+id.String()).MillisecondsTimestamp(0).Build()).Error()
		})
}

type sessionCSRFToken string

func (token sessionCSRFToken) GenerateCSRFToken() string { return string(token) }

func checkSessionRepository(
	t *testing.T, repo, otherRepo auth.SessionRepository,
	storedCSRF func(context.Context, ids.SessionId) (string, error),
	expire func(context.Context, ids.SessionId) error,
) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	userID := ids.NewUserId().String()
	session, err := auth.NewSession(userID, vo.SubscriptionUserRole.String())
	require.NoError(t, err)
	id := session.Id()
	t.Cleanup(func() {
		cleanupCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		require.NoError(t, repo.HardDelete(cleanupCtx, id))
	})

	require.NoError(t, repo.Insert(ctx, session))
	require.ErrorIs(t, otherRepo.Insert(ctx, session), persistance.ErrAlreadyExists)
	read := func(store auth.SessionRepository) *auth.Session {
		loaded, err := store.SearchById(ctx, id)
		require.NoError(t, err)
		require.NotNil(t, loaded)
		return loaded
	}
	first, second := read(repo), read(otherRepo)
	require.Empty(t, first.PullDomainEvents())
	require.WithinDuration(t, session.ToPrimitives().ExpiresAt, first.ToPrimitives().ExpiresAt, time.Millisecond)
	token, changed := first.InitializeCSRFToken(sessionCSRFToken("first-csrf"))
	require.True(t, changed)
	require.Equal(t, "first-csrf", token)
	require.NoError(t, repo.Save(ctx, first))
	second.InitializeCSRFToken(sessionCSRFToken("racing-csrf"))
	require.ErrorIs(t, otherRepo.Save(ctx, second), persistance.ErrConcurrentModification)
	encrypted, err := storedCSRF(ctx, id)
	require.NoError(t, err)
	require.NotEmpty(t, encrypted)
	require.NotEqual(t, "first-csrf", encrypted)
	require.NoError(t, read(otherRepo).VerifyCSRFToken("first-csrf"))

	matches, err := repo.Matching(ctx, criteria.Criteria{Filters: []criteria.Filter{
		{Field: "id", Operator: criteria.AnyOf, Value: []string{id.String()}},
		{Field: "user_id", Operator: criteria.Equals, Value: userID},
	}})
	require.NoError(t, err)
	require.Len(t, matches, 1)
	require.Equal(t, id, matches[0].Id())

	first, second = read(repo), read(otherRepo)
	initialTokens := first.ToPrimitives()
	previousAccess, err := ids.NewTokenIdFromString(initialTokens.AccessToken.JTI)
	require.NoError(t, err)
	previousRefresh, err := ids.NewTokenIdFromString(initialTokens.RefreshToken.JTI)
	require.NoError(t, err)
	for _, candidate := range []*auth.Session{first, second} {
		require.NoError(t, candidate.RotateRefreshToken(vo.SubscriptionUserRole, nil))
	}
	results := make(chan error, 2)
	go func() { results <- repo.Save(ctx, first) }()
	go func() { results <- otherRepo.Save(ctx, second) }()
	firstErr, secondErr := <-results, <-results
	if firstErr == nil {
		require.ErrorIs(t, secondErr, persistance.ErrConcurrentModification)
	} else {
		require.ErrorIs(t, firstErr, persistance.ErrConcurrentModification)
		require.NoError(t, secondErr)
	}
	saved := read(repo)
	require.Equal(t, 3, saved.ToPrimitives().Version)
	require.Error(t, saved.EnsureCurrentRefreshToken(previousRefresh))
	require.Error(t, saved.EnsureTokenActive(previousAccess, auth.AccessTokenType))
	currentTokens := saved.ToPrimitives()
	currentAccess, err := ids.NewTokenIdFromString(currentTokens.AccessToken.JTI)
	require.NoError(t, err)
	currentRefresh, err := ids.NewTokenIdFromString(currentTokens.RefreshToken.JTI)
	require.NoError(t, err)
	require.NoError(t, saved.EnsureTokenActive(currentAccess, auth.AccessTokenType))
	require.NoError(t, saved.EnsureCurrentRefreshToken(currentRefresh))
	require.Error(t, saved.EnsureTokenActive(previousRefresh, auth.RefreshTokenType))
	require.WithinDuration(t, session.ToPrimitives().ExpiresAt, saved.ToPrimitives().ExpiresAt, time.Millisecond)
	require.NoError(t, saved.VerifyCSRFToken("first-csrf"))

	require.NoError(t, repo.SoftDelete(ctx, id))
	require.ErrorIs(t, repo.SoftDelete(ctx, id), persistance.ErrAlreadyDeleted)
	require.ErrorIs(t, otherRepo.Save(ctx, saved), persistance.ErrConcurrentModification)
	require.ErrorIs(t, otherRepo.Insert(ctx, session), persistance.ErrAlreadyExists)
	missing, err := repo.SearchById(ctx, id)
	require.NoError(t, err)
	require.Nil(t, missing)

	require.NoError(t, repo.HardDelete(ctx, id))
	require.NoError(t, repo.Insert(ctx, session))
	snapshot := read(repo)
	require.NoError(t, expire(ctx, id))
	missing, err = otherRepo.SearchById(ctx, id)
	require.NoError(t, err)
	require.Nil(t, missing)
	require.ErrorIs(t, otherRepo.Save(ctx, snapshot), persistance.ErrConcurrentModification)
}
