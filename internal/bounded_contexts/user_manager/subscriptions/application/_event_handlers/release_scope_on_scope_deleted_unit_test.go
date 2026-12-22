package _event_handlers_test

import (
	"errors"
	"testing"

	handlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/application/_event_handlers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	backofficeEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/stretchr/testify/require"
)

func TestReleaseScopeOnScopeDeleted(t *testing.T) {
	t.Parallel()
	subscription, scope := ids.NewSubscriptionId().String(), ids.NewScopeId().String()
	resource := ids.NewProtectedResourceId().String()
	tests := []struct {
		name    string
		event   backofficeEvents.ScopeDeleted
		fail    error
		want    []string
		wantErr bool
	}{
		{name: "projects the event", event: backofficeEvents.NewScopeDeleted(scope, resource, subscription), want: []string{"release_scope", subscription, scope}},
		{name: "rejects an invalid subscription id", event: backofficeEvents.NewScopeDeleted(scope, resource, "invalid"), wantErr: true},
		{name: "rejects an invalid resource id", event: backofficeEvents.NewScopeDeleted("invalid", resource, subscription), wantErr: true},
		{name: "returns the projection error", event: backofficeEvents.NewScopeDeleted(scope, resource, subscription), fail: errors.New("db down"), want: []string{"release_scope", subscription, scope}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			projection := &projectionFake{err: tt.fail}
			err := handlers.NewReleaseScopeOnScopeDeleted(projection).Handle(t.Context(), tt.event)
			require.Equal(t, tt.wantErr, err != nil)
			require.Equal(t, tt.want, projection.calls)
		})
	}
}
