package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	sharedInfrastructure "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresSessionRepository struct {
	postgres  *sharedInfrastructure.PostgresRepository[*auth.Session]
	encrypter persistance.Encrypter
}

const activeSessionCondition = "logged_out_at IS NULL AND created_at + make_interval(secs => $2) > clock_timestamp()"

func NewPostgresSessionRepository(db *pgxpool.Pool, encrypter persistance.Encrypter) *PostgresSessionRepository {
	return &PostgresSessionRepository{
		postgres:  sharedInfrastructure.NewPostgresRepository[*auth.Session](db),
		encrypter: encrypter,
	}
}

func (r *PostgresSessionRepository) SaveSession(ctx context.Context, session *auth.Session) error {
	p := session.ToPrimitives()
	var encryptedCSRFToken *string
	if p.CSRFToken != "" {
		encrypted, err := r.encrypter.Encrypt(p.CSRFToken)
		if err != nil {
			return fmt.Errorf("encrypt backoffice session CSRF token: %w", err)
		}
		encryptedCSRFToken = &encrypted
	}
	_, err := r.postgres.Exec(ctx, `
		INSERT INTO backoffice.sessions (id, user_id, user_role, csrf_token, refresh_token_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, p.SessionId, p.UserId, p.Role, encryptedCSRFToken, session.RefreshTokenId().UUID, p.ExpiresAt.Add(-auth.SessionTTL))
	if err != nil {
		return fmt.Errorf("save backoffice session: %w", err)
	}
	return nil
}

func (r *PostgresSessionRepository) FindActiveCSRFToken(ctx context.Context, id ids.SessionId) (string, error) {
	var encrypted *string
	err := r.postgres.QueryRow(ctx, `
		SELECT csrf_token FROM backoffice.sessions
		WHERE id = $1 AND `+activeSessionCondition, id.String(), auth.SessionTTL.Seconds()).Scan(&encrypted)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read backoffice session CSRF token: %w", err)
	}
	if encrypted == nil {
		return "", nil
	}
	return r.encrypter.Decrypt(*encrypted)
}

func (r *PostgresSessionRepository) InitializeCSRFToken(ctx context.Context, id ids.SessionId, token string) (string, error) {
	encrypted, err := r.encrypter.Encrypt(token)
	if err != nil {
		return "", fmt.Errorf("encrypt backoffice session CSRF token: %w", err)
	}
	_, err = r.postgres.Exec(ctx, `
		UPDATE backoffice.sessions SET csrf_token = $3
		WHERE id = $1 AND csrf_token IS NULL AND `+activeSessionCondition, id.String(), auth.SessionTTL.Seconds(), encrypted)
	if err != nil {
		return "", fmt.Errorf("initialize backoffice session CSRF token: %w", err)
	}
	return r.FindActiveCSRFToken(ctx, id)
}

func (r *PostgresSessionRepository) IsActive(ctx context.Context, id ids.SessionId) (bool, error) {
	var active bool
	err := r.postgres.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM backoffice.sessions
			WHERE id = $1 AND `+activeSessionCondition+`
		)
	`, id.String(), auth.SessionTTL.Seconds()).Scan(&active)
	if err != nil {
		return false, fmt.Errorf("check backoffice session: %w", err)
	}
	return active, nil
}

func (r *PostgresSessionRepository) Logout(ctx context.Context, id ids.SessionId) error {
	_, err := r.postgres.Exec(ctx, `
		UPDATE backoffice.sessions
		SET logged_out_at = NOW()
		WHERE id = $1 AND logged_out_at IS NULL
	`, id.String())
	if err != nil {
		return fmt.Errorf("logout backoffice session: %w", err)
	}
	return nil
}

func (r *PostgresSessionRepository) FindCurrentRefreshTokenExpiry(ctx context.Context, sessionID ids.SessionId, tokenID ids.RefreshTokenId) (time.Time, error) {
	var expiresAt time.Time
	err := r.postgres.QueryRow(ctx, `
		SELECT created_at + make_interval(secs => $2) FROM backoffice.sessions
		WHERE id = $1 AND refresh_token_id = $3 AND `+activeSessionCondition, sessionID.String(), auth.SessionTTL.Seconds(), tokenID.UUID).Scan(&expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("read backoffice refresh token expiry: %w", err)
	}
	return expiresAt, nil
}

func (r *PostgresSessionRepository) RotateRefreshToken(ctx context.Context, sessionID ids.SessionId, current, replacement ids.RefreshTokenId) (bool, error) {
	tag, err := r.postgres.Exec(ctx, `
		UPDATE backoffice.sessions SET refresh_token_id = $4
		WHERE id = $1 AND refresh_token_id = $3 AND `+activeSessionCondition, sessionID.String(), auth.SessionTTL.Seconds(), current.UUID, replacement.UUID)
	if err != nil {
		return false, fmt.Errorf("rotate backoffice refresh token: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

var _ auth.SessionRepository = (*PostgresSessionRepository)(nil)
var _ auth.RefreshTokenRepository = (*PostgresSessionRepository)(nil)
