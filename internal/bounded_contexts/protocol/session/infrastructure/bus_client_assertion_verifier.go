package infrastructure

import (
	"context"
	"crypto/sha256"
	"sync"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/client_assertion_keys"
	verifyAssertion "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/client_assertion_keys/application/verify_assertion"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

const clientAssertionWindow = 5 * time.Minute

type clientAssertionID struct {
	clientID ids.ClientId
	digest   [sha256.Size]byte
}

// BusClientAssertionVerifier satisfies
// authenticate_client.ClientAssertionVerifier. Security verifies the JWT,
// and the protocol adapter rejects reuse within this process.
type BusClientAssertionVerifier struct {
	queryBus query.Bus

	mu        sync.Mutex
	used      map[clientAssertionID]time.Time
	nextPurge time.Time
}

func NewBusClientAssertionVerifier(queryBus query.Bus) *BusClientAssertionVerifier {
	return &BusClientAssertionVerifier{queryBus: queryBus, used: make(map[clientAssertionID]time.Time)}
}

func (v *BusClientAssertionVerifier) Verify(ctx context.Context, assertion string) (string, error) {
	claims, err := query.DispatchTyped[client_assertion_keys.VerifiedAssertion](ctx, v.queryBus, verifyAssertion.NewQuery(assertion))
	if err != nil {
		return "", err
	}
	if !v.acceptOnce(claims) {
		return "", app_errors.UnauthorizedError(client_assertion_keys.ErrInvalidClientAssertion).
			WithDescription("client assertion was already used or expires outside the five-minute window")
	}
	return claims.ClientID.String(), nil
}

// TODO: Store used client assertion IDs in Redis with an atomic insert and TTL
// so every API instance enforces the same replay protection.
func (v *BusClientAssertionVerifier) acceptOnce(claims client_assertion_keys.VerifiedAssertion) bool {
	id := clientAssertionID{clientID: claims.ClientID, digest: sha256.Sum256([]byte(claims.JWTID))}
	v.mu.Lock()
	defer v.mu.Unlock()

	now := time.Now()
	if !claims.ExpiresAt.After(now) || claims.ExpiresAt.After(now.Add(clientAssertionWindow)) {
		return false
	}
	if !now.Before(v.nextPurge) {
		for id, expiresAt := range v.used {
			if !expiresAt.After(now) {
				delete(v.used, id)
			}
		}
		v.nextPurge = now.Add(time.Minute)
	}
	if v.used[id].After(now) {
		return false
	}
	v.used[id] = now.Add(clientAssertionWindow)
	return true
}
