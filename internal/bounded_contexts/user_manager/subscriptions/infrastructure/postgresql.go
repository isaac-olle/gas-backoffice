package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	pginfra "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	postgres *pginfra.PostgresRepository[*subscriptions.Subscription]
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{postgres: pginfra.NewPostgresRepository[*subscriptions.Subscription](db)}
}

func (r *PostgresRepository) Save(ctx context.Context, aggregate *subscriptions.Subscription) error {
	// Join the ambient transaction (set by the UnitOfWork around MultipleExecution)
	// when one exists, instead of always opening a new one: a brand-new
	// transaction can't see rows inserted but not yet committed by earlier
	// commands in the same batch (e.g. the admin row a subscription's
	// owner_id FK points at).
	if tx, ok := pginfra.TxFromContext(ctx); ok {
		return r.save(ctx, tx, aggregate)
	}

	return r.postgres.WithTx(ctx, func(tx pgx.Tx) error { return r.save(ctx, tx, aggregate) })
}

func (r *PostgresRepository) save(ctx context.Context, q pginfra.Querier, aggregate *subscriptions.Subscription) error {
	p := aggregate.ToPrimitives()
	authorId, authorRole := "", ""
	if author, ok := vo.AuthorFromContext(ctx); ok {
		a := author.ToPrimitives()
		authorId, authorRole = a.Id, a.Role
	}
	err := q.QueryRow(ctx, `INSERT INTO user_manager.subscriptions (id,name,owner_id,is_system,version,author_id,author_role)
		VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (id) DO UPDATE SET name=EXCLUDED.name, is_system=EXCLUDED.is_system, version=EXCLUDED.version+1
		WHERE user_manager.subscriptions.version=EXCLUDED.version AND user_manager.subscriptions.deleted_at IS NULL
		RETURNING version`, p.Id, p.Name, p.OwnerId, p.IsSystem, p.Version, authorId, authorRole).Scan(new(int))
	if errors.Is(err, pgx.ErrNoRows) {
		return persistance.ErrConcurrentModification
	}
	if err != nil {
		return fmt.Errorf("save subscription: %w", err)
	}
	if _, err = q.Exec(ctx, `DELETE FROM user_manager.subscription_members WHERE subscription_id=$1`, p.Id); err != nil {
		return fmt.Errorf("replace subscription members: %w", err)
	}
	for _, member := range p.Members {
		if _, err = q.Exec(ctx, `INSERT INTO user_manager.subscription_members (subscription_id, user_id, subscription_role)
			VALUES ($1, $2, $3)`, p.Id, member.UserId, member.SubscriptionRole); err != nil {
			return fmt.Errorf("save subscription member: %w", err)
		}
	}
	return nil
}

func (r *PostgresRepository) SearchById(ctx context.Context, id ids.SubscriptionId) (*subscriptions.Subscription, error) {
	var p subscriptions.SubscriptionPrimitives
	var memberIds, memberRoles []string
	err := r.postgres.QueryRow(ctx, `SELECT s.id,s.name,s.owner_id,s.is_system,
		COALESCE(array_agg(m.user_id) FILTER (WHERE m.user_id IS NOT NULL),'{}'),
		COALESCE(array_agg(m.subscription_role) FILTER (WHERE m.user_id IS NOT NULL),'{}'),s.version
		FROM user_manager.subscriptions s LEFT JOIN user_manager.subscription_members m ON m.subscription_id=s.id
		WHERE s.id=$1 AND s.deleted_at IS NULL GROUP BY s.id`, id.String()).Scan(&p.Id, &p.Name, &p.OwnerId, &p.IsSystem, &memberIds, &memberRoles, &p.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find subscription: %w", err)
	}
	p.Members = make([]subscriptions.MembershipPrimitives, 0, len(memberIds))
	for i, userId := range memberIds {
		p.Members = append(p.Members, subscriptions.MembershipPrimitives{UserId: userId, SubscriptionRole: memberRoles[i]})
	}
	return subscriptions.FromPrimitives(p)
}

func (r *PostgresRepository) SoftDelete(ctx context.Context, subscription *subscriptions.Subscription) error {
	p := subscription.ToPrimitives()
	tag, err := r.postgres.Exec(ctx, `UPDATE user_manager.subscriptions SET deleted_at = NOW(), version = version + 1
		WHERE id = $1 AND version = $2 AND deleted_at IS NULL`, p.Id, p.Version)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return persistance.ErrConcurrentModification
	}
	return nil
}

func (r *PostgresRepository) Page(ctx context.Context, subscriptionIDs []ids.SubscriptionId, all bool, page criteria.PageRequest) (criteria.Page[subscriptions.Summary], error) {
	var result criteria.Page[subscriptions.Summary]
	if !all && len(subscriptionIDs) == 0 {
		return result, nil
	}
	where := " FROM user_manager.subscriptions WHERE deleted_at IS NULL"
	var args []any
	if !all {
		rawIDs := make([]string, 0, len(subscriptionIDs))
		for _, id := range subscriptionIDs {
			rawIDs = append(rawIDs, id.String())
		}
		where += " AND id = ANY($1)"
		args = append(args, rawIDs)
		if err := r.postgres.QueryRow(ctx, "SELECT COUNT(*)"+where, args...).Scan(&result.Total); err != nil {
			return result, fmt.Errorf("count authorized subscriptions: %w", err)
		}
	}
	sql, args := pginfra.AppendNamePage("SELECT id, name, is_system"+where, args, &page)
	rows, err := r.postgres.Query(ctx, sql, args...)
	if err != nil {
		return result, fmt.Errorf("list subscriptions: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (subscriptions.Summary, error) {
		var item subscriptions.Summary
		err := row.Scan(&item.Id, &item.Name, &item.IsSystem)
		return item, err
	})
	result.Items = items
	return result, err
}

var _ subscriptions.Repository = (*PostgresRepository)(nil)
