package user_projection_infrastructure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/domain/user_projection"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserProjectionRepository struct {
	postgres *infrastructure.PostgresRepository[*user_projection.UserProjection]
}

const currentMemberships = `COALESCE((
	SELECT jsonb_agg(jsonb_build_object(
		'subscription_id', m.subscription_id, 'subscription_role', m.subscription_role
	) ORDER BY m.subscription_id)
	FROM backoffice.subscription_members m
	JOIN backoffice.subscriptions s ON s.id = m.subscription_id AND s.deleted_at IS NULL
	WHERE m.user_id = u.id
), '[]'::jsonb)`

func NewUserProjectionRepository(db *pgxpool.Pool) *UserProjectionRepository {
	return &UserProjectionRepository{
		postgres: infrastructure.NewPostgresRepository[*user_projection.UserProjection](db),
	}
}

func (r *UserProjectionRepository) FindByEmail(ctx context.Context, email string) (*user_projection.UserProjection, error) {
	query := `
		SELECT u.id, u.email, u.system_role,
			CASE WHEN u.system_role = 'system_administrator' THEN u.id ELSE u.author_id END AS admin_id, ` + currentMemberships + `
		FROM backoffice.users u
		WHERE u.email = $1 AND u.deleted_at IS NULL
	`
	return r.postgres.Find(ctx, query, r.fromRow, email)
}

func (r *UserProjectionRepository) FindCurrentAuthorization(ctx context.Context, userID ids.UserId) (vo.Role, []vo.SubscriptionMembership, error) {
	// TODO: Measure this query under load. Reading memberships on every token refresh could become a bottleneck.
	query := `
		SELECT u.system_role, ` + currentMemberships + `
		FROM backoffice.users u
		WHERE u.id = $1 AND u.deleted_at IS NULL
	`
	var rawRole string
	var rawMemberships []byte
	err := r.postgres.QueryRow(ctx, query, userID.String()).Scan(&rawRole, &rawMemberships)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, fmt.Errorf("read current user authorization: %w", err)
	}
	role, err := vo.NewRole(rawRole)
	if err != nil {
		return "", nil, err
	}
	var memberships []vo.SubscriptionMembership
	if err = json.Unmarshal(rawMemberships, &memberships); err != nil {
		return "", nil, fmt.Errorf("unmarshal current memberships: %w", err)
	}
	return role, memberships, nil
}

func (r *UserProjectionRepository) fromRow(row pgx.Row) (*user_projection.UserProjection, error) {
	var p user_projection.UserProjection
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
	p.SubscriptionIds = make([]string, 0, len(p.Memberships))
	for _, membership := range p.Memberships {
		p.SubscriptionIds = append(p.SubscriptionIds, membership.SubscriptionId.String())
	}
	return &p, nil
}

var _ user_projection.Repository = (*UserProjectionRepository)(nil)
var _ auth.RefreshAuthorizationRepository = (*UserProjectionRepository)(nil)
