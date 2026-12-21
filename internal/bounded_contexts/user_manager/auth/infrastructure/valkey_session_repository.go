package infrastructure

import (
	"context"
	"fmt"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/infrastructure/helpers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	sharedInfrastructure "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/valkey-io/valkey-go"
)

const valkeySessionPrefix = "gas:backoffice:session:"

type ValkeySessionRepository struct {
	valkey             *sharedInfrastructure.ValkeyRepository[*auth.SessionPrimitives]
	sessionPersistence *helpers.SessionPersistence
}

func NewValkeySessionRepository(client valkey.Client, encrypter persistance.Encrypter) *ValkeySessionRepository {
	return &ValkeySessionRepository{
		valkey:             sharedInfrastructure.NewValkeyRepository[*auth.SessionPrimitives](client),
		sessionPersistence: helpers.NewSessionPersistence(encrypter),
	}
}

func (r *ValkeySessionRepository) Insert(ctx context.Context, session *auth.Session) error {
	p, err := r.sessionPersistence.Encode(session)
	if err != nil {
		return err
	}
	return r.valkey.Insert(ctx, valkeySessionPrefix+p.SessionId, p, p.Version, p.ExpiresAt)
}

func (r *ValkeySessionRepository) Save(ctx context.Context, session *auth.Session) error {
	p, err := r.sessionPersistence.Encode(session)
	if err != nil {
		return err
	}
	return r.valkey.Save(ctx, valkeySessionPrefix+p.SessionId, p, p.Version)
}

func (r *ValkeySessionRepository) SearchById(ctx context.Context, id ids.SessionId) (*auth.Session, error) {
	p, err := r.find(ctx, valkeySessionPrefix+id.String())
	if err != nil || p == nil {
		return nil, err
	}
	return r.sessionPersistence.Decode(p)
}

func (r *ValkeySessionRepository) Matching(ctx context.Context, c criteria.Criteria) ([]*auth.Session, error) {
	if err := r.sessionPersistence.ValidateCriteria(c); err != nil {
		return nil, err
	}
	keys, err := r.valkey.Keys(ctx, valkeySessionPrefix+"*")
	if err != nil {
		return nil, fmt.Errorf("list Valkey sessions: %w", err)
	}
	sessions := make([]*auth.Session, 0)
	for _, key := range keys {
		p, err := r.find(ctx, key)
		if err != nil {
			return nil, err
		}
		if p == nil || !r.sessionPersistence.Matches(p, c) {
			continue
		}
		session, err := r.sessionPersistence.Decode(p)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}
	return sessions, nil
}

func (r *ValkeySessionRepository) SoftDelete(ctx context.Context, id ids.SessionId) error {
	return r.valkey.SoftDelete(ctx, valkeySessionPrefix+id.String())
}

func (r *ValkeySessionRepository) HardDelete(ctx context.Context, id ids.SessionId) error {
	return r.valkey.HardDelete(ctx, valkeySessionPrefix+id.String())
}

func (r *ValkeySessionRepository) find(ctx context.Context, key string) (*auth.SessionPrimitives, error) {
	p, version, err := r.valkey.Find(ctx, key)
	if err != nil || p == nil {
		return p, err
	}
	p.Version = version
	return p, nil
}

var _ auth.SessionRepository = (*ValkeySessionRepository)(nil)
