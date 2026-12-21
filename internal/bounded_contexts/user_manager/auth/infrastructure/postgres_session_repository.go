package infrastructure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/infrastructure/helpers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	sharedInfrastructure "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresSessionRepository struct {
	postgres           *sharedInfrastructure.PostgresRepository[*auth.Session]
	sessionPersistence *helpers.SessionPersistence
}

// Sessions issued before access-token tracking require a fresh login.
const activeSessionCondition = `
	logged_out_at IS NULL AND expires_at > clock_timestamp()
	AND access_token_id IS NOT NULL AND access_token_expires_at IS NOT NULL
	AND refresh_token_id IS NOT NULL AND refresh_token_expires_at IS NOT NULL`

const selectActiveSessions = `
	SELECT id, user_id, user_role, expires_at,
		COALESCE(csrf_token, ''), COALESCE(scopes, ARRAY[]::TEXT[]),
		memberships, picture, refresh_token_id::text,
		refresh_token_expires_at, access_token_id::text, access_token_expires_at, occ_version
	FROM user_manager.sessions WHERE ` + activeSessionCondition

func NewPostgresSessionRepository(db *pgxpool.Pool, encrypter persistance.Encrypter) *PostgresSessionRepository {
	return &PostgresSessionRepository{
		postgres:           sharedInfrastructure.NewPostgresRepository[*auth.Session](db),
		sessionPersistence: helpers.NewSessionPersistence(encrypter),
	}
}

func (r *PostgresSessionRepository) Insert(ctx context.Context, session *auth.Session) error {
	p, err := r.sessionPersistence.Encode(session)
	if err != nil {
		return err
	}
	memberships, err := json.Marshal(p.Memberships)
	if err != nil {
		return fmt.Errorf("marshal backoffice session memberships: %w", err)
	}
	return r.postgres.Insert(ctx, `
		INSERT INTO user_manager.sessions (id, user_id, user_role, expires_at, csrf_token, scopes,
			memberships, picture, refresh_token_id, refresh_token_expires_at,
			access_token_id, access_token_expires_at, created_at, occ_version)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), COALESCE($6, ARRAY[]::TEXT[]), $7, $8,
			NULLIF($9::text, '')::uuid, $10, NULLIF($11::text, '')::uuid, $12, $13, $14)
		ON CONFLICT (id) DO NOTHING
	`, p.SessionId, p.UserId, p.Role, p.ExpiresAt, p.CSRFToken, p.Scopes,
		memberships, p.Picture, p.RefreshToken.JTI, p.RefreshToken.ExpiresAt,
		p.AccessToken.JTI, p.AccessToken.ExpiresAt, p.ExpiresAt.Add(-auth.SessionTTL), p.Version)
}

func (r *PostgresSessionRepository) Save(ctx context.Context, session *auth.Session) error {
	p, err := r.sessionPersistence.Encode(session)
	if err != nil {
		return err
	}
	memberships, err := json.Marshal(p.Memberships)
	if err != nil {
		return fmt.Errorf("marshal backoffice session memberships: %w", err)
	}
	tag, err := r.postgres.SaveWithResult(ctx, `
		UPDATE user_manager.sessions
		SET user_id = $2, user_role = $3, expires_at = $4,
		csrf_token = NULLIF($5, ''), scopes = COALESCE($6, ARRAY[]::TEXT[]), memberships = $7,
		picture = $8, refresh_token_id = NULLIF($9::text, '')::uuid, refresh_token_expires_at = $10,
		access_token_id = NULLIF($11::text, '')::uuid, access_token_expires_at = $12,
		occ_version = occ_version + 1
		WHERE id = $1 AND occ_version = $13 AND `+activeSessionCondition,
		p.SessionId, p.UserId, p.Role, p.ExpiresAt, p.CSRFToken, p.Scopes,
		memberships, p.Picture, p.RefreshToken.JTI, p.RefreshToken.ExpiresAt,
		p.AccessToken.JTI, p.AccessToken.ExpiresAt, p.Version)
	if err != nil {
		return fmt.Errorf("save backoffice session: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return persistance.ErrConcurrentModification
	}
	return nil
}

func (r *PostgresSessionRepository) SearchById(ctx context.Context, id ids.SessionId) (*auth.Session, error) {
	return r.postgres.Find(ctx, selectActiveSessions+" AND id = $1", r.fromRow, id.String())
}

func (r *PostgresSessionRepository) Matching(ctx context.Context, c criteria.Criteria) ([]*auth.Session, error) {
	if err := r.sessionPersistence.ValidateCriteria(c); err != nil {
		return nil, err
	}
	where, args, err := c.ToPostgresql(1)
	if err != nil {
		return nil, err
	}
	query := selectActiveSessions
	if where != "" {
		query += " AND " + where
	}
	return r.postgres.FindMany(ctx, query, r.fromRow, args...)
}

func (r *PostgresSessionRepository) SoftDelete(ctx context.Context, id ids.SessionId) error {
	return r.postgres.SoftDelete(ctx, `UPDATE user_manager.sessions SET logged_out_at = NOW()
		WHERE id = $1 AND `+activeSessionCondition, id.String())
}

func (r *PostgresSessionRepository) HardDelete(ctx context.Context, id ids.SessionId) error {
	return r.postgres.Delete(ctx, "DELETE FROM user_manager.sessions WHERE id = $1", id.String())
}

func (r *PostgresSessionRepository) fromRow(row pgx.Row) (*auth.Session, error) {
	var p auth.SessionPrimitives
	var memberships []byte
	err := row.Scan(&p.SessionId, &p.UserId, &p.Role, &p.ExpiresAt, &p.CSRFToken,
		&p.Scopes, &memberships, &p.Picture, &p.RefreshToken.JTI,
		&p.RefreshToken.ExpiresAt, &p.AccessToken.JTI, &p.AccessToken.ExpiresAt, &p.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read backoffice session: %w", err)
	}
	if err = json.Unmarshal(memberships, &p.Memberships); err != nil {
		return nil, fmt.Errorf("unmarshal backoffice session memberships: %w", err)
	}
	return r.sessionPersistence.Decode(&p)
}

var _ auth.SessionRepository = (*PostgresSessionRepository)(nil)
