package _event_handlers_test

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

// projectionFake records the last operation and fails when err is set.
type projectionFake struct {
	err   error
	calls []string
}

func (p *projectionFake) record(op string, args ...string) error {
	p.calls = append(p.calls, op)
	for _, a := range args {
		p.calls = append(p.calls, a)
	}
	return p.err
}

func (p *projectionFake) AssignClient(_ context.Context, s ids.SubscriptionId, c ids.ClientId, name string) error {
	return p.record("assign_client", s.String(), c.String(), name)
}
func (p *projectionFake) ReleaseClient(_ context.Context, s ids.SubscriptionId, c ids.ClientId) error {
	return p.record("release_client", s.String(), c.String())
}
func (p *projectionFake) AssignProtectedResource(_ context.Context, s ids.SubscriptionId, r ids.ProtectedResourceId, name string) error {
	return p.record("assign_protected_resource", s.String(), r.String(), name)
}
func (p *projectionFake) ReleaseProtectedResource(_ context.Context, s ids.SubscriptionId, r ids.ProtectedResourceId) error {
	return p.record("release_protected_resource", s.String(), r.String())
}
func (p *projectionFake) AssignScope(_ context.Context, s ids.SubscriptionId, sc ids.ScopeId, r ids.ProtectedResourceId, name string) error {
	return p.record("assign_scope", s.String(), sc.String(), r.String(), name)
}
func (p *projectionFake) ReleaseScope(_ context.Context, s ids.SubscriptionId, sc ids.ScopeId) error {
	return p.record("release_scope", s.String(), sc.String())
}
