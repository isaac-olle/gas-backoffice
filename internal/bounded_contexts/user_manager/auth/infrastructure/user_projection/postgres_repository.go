package user_projection_infrastructure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserProjectionRepository struct {
	postgres *infrastructure.PostgresRepository[*auth.UserProjection]
}

const currentMemberships = `COALESCE((
	SELECT jsonb_agg(jsonb_build_object(
		'subscription_id', m.subscription_id, 'subscription_role', m.subscription_role
	) ORDER BY m.subscription_id)
	FROM user_manager.subscription_members m
	JOIN user_manager.subscriptions s ON s.id = m.subscription_id AND s.deleted_at IS NULL
	WHERE m.user_id = u.id
), '[]'::jsonb)`

func NewUserProjectionRepository(db *pgxpool.Pool) *UserProjectionRepository {
	return &UserProjectionRepository{
		postgres: infrastructure.NewPostgresRepository[*auth.UserProjection](db),
	}
}

func (r *UserProjectionRepository) FindByEmail(ctx context.Context, email string) (*auth.UserProjection, error) {
	query := `
		SELECT u.id, u.email, u.system_role,
			CASE WHEN u.system_role = 'system_administrator' THEN u.id ELSE u.author_id END AS admin_id, ` + currentMemberships + `
		FROM user_manager.users u
		WHERE u.email = $1 AND u.deleted_at IS NULL
	`
	return r.postgres.Find(ctx, query, r.fromRow, email)
}

func (r *UserProjectionRepository) FindUser(ctx context.Context, session *auth.Session) (*auth.CurrentAuthorization, error) {
	userID := session.ToPrimitives().UserId
	// TODO: Measure this query under load. Reading memberships on every token refresh could become a bottleneck.
	query := `
		SELECT u.id, CASE WHEN u.system_role = 'system_administrator' THEN u.id ELSE u.author_id END AS admin_id,
			u.system_role, ` + currentMemberships + `
		FROM user_manager.users u
		WHERE u.id = $1 AND u.deleted_at IS NULL
	`
	var rawUserId, rawAdminId, rawRole string
	var rawMemberships []byte
	err := r.postgres.QueryRow(ctx, query, userID).Scan(&rawUserId, &rawAdminId, &rawRole, &rawMemberships)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read current user authorization: %w", err)
	}
	role, err := vo.NewRole(rawRole)
	if err != nil {
		return nil, err
	}
	userId, err := ids.NewUserIdFromString(rawUserId)
	if err != nil {
		return nil, fmt.Errorf("read current user authorization: invalid user id: %w", err)
	}
	adminId, err := ids.NewUserIdFromString(rawAdminId)
	if err != nil {
		return nil, fmt.Errorf("read current user authorization: invalid admin id: %w", err)
	}
	var memberships []vo.SubscriptionMembership
	if err = json.Unmarshal(rawMemberships, &memberships); err != nil {
		return nil, fmt.Errorf("unmarshal current memberships: %w", err)
	}
	return &auth.CurrentAuthorization{UserId: userId, AdminId: adminId, Role: role, Memberships: memberships}, nil
}

func (r *UserProjectionRepository) fromRow(row pgx.Row) (*auth.UserProjection, error) {
	var p auth.UserProjection
	var memberships []byte
	err := row.Scan(&p.UserId, &p.Email, &p.SystemRole, &p.AdminId, &memberships)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("no user found for that email")
	}
	if err != nil {
		return nil, fmt.Errorf("error scanning user projection: %w", err)
	}
	if err = json.Unmarshal(memberships, &p.Memberships); err != nil {
		return nil, fmt.Errorf("unmarshal memberships: %w", err)
	}
	return &p, nil
}

var _ auth.UserProjectionRepository = (*UserProjectionRepository)(nil)
