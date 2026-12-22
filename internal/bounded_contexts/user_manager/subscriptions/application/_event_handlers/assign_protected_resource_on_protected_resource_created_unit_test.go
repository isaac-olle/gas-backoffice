package _event_handlers_test

import (
	"errors"
	"testing"

	handlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/application/_event_handlers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	backofficeEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/stretchr/testify/require"
)

func TestAssignProtectedResourceOnProtectedResourceCreated(t *testing.T) {
	t.Parallel()
	subscription, resource := ids.NewSubscriptionId().String(), ids.NewProtectedResourceId().String()

	tests := []struct {
		name    string
		event   backofficeEvents.ProtectedResourceCreated
		fail    error
		want    []string
		wantErr bool
	}{
		{name: "projects the event", event: backofficeEvents.NewProtectedResourceCreated(resource, "API", subscription), want: []string{"assign_protected_resource", subscription, resource, "API"}},
		{name: "rejects an invalid subscription id", event: backofficeEvents.NewProtectedResourceCreated(resource, "API", "invalid"), wantErr: true},
		{name: "rejects an invalid resource id", event: backofficeEvents.NewProtectedResourceCreated("invalid", "API", subscription), wantErr: true},
		{name: "returns the projection error", event: backofficeEvents.NewProtectedResourceCreated(resource, "API", subscription), fail: errors.New("db down"), want: []string{"assign_protected_resource", subscription, resource, "API"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			projection := &projectionFake{err: tt.fail}
			err := handlers.NewAssignProtectedResourceOnProtectedResourceCreated(projection).Handle(t.Context(), tt.event)
			require.Equal(t, tt.wantErr, err != nil)
			require.Equal(t, tt.want, projection.calls)
		})
	}
}
