package _event_handlers_test

import (
	"errors"
	"testing"

	handlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/application/_event_handlers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	backofficeEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/stretchr/testify/require"
)

func TestAssignProtectedResourceOnProtectedResourceNameUpdated(t *testing.T) {
	t.Parallel()
	subscription, resource := ids.NewSubscriptionId().String(), ids.NewProtectedResourceId().String()

	tests := []struct {
		name    string
		event   backofficeEvents.ProtectedResourceNameUpdated
		fail    error
		want    []string
		wantErr bool
	}{
		{name: "projects the event", event: backofficeEvents.NewProtectedResourceNameUpdated(resource, "Renamed", subscription), want: []string{"assign_protected_resource", subscription, resource, "Renamed"}},
		{name: "rejects an invalid subscription id", event: backofficeEvents.NewProtectedResourceNameUpdated(resource, "Renamed", "invalid"), wantErr: true},
		{name: "rejects an invalid resource id", event: backofficeEvents.NewProtectedResourceNameUpdated("invalid", "Renamed", subscription), wantErr: true},
		{name: "returns the projection error", event: backofficeEvents.NewProtectedResourceNameUpdated(resource, "Renamed", subscription), fail: errors.New("db down"), want: []string{"assign_protected_resource", subscription, resource, "Renamed"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			projection := &projectionFake{err: tt.fail}
			err := handlers.NewAssignProtectedResourceOnProtectedResourceNameUpdated(projection).Handle(t.Context(), tt.event)
			require.Equal(t, tt.wantErr, err != nil)
			require.Equal(t, tt.want, projection.calls)
		})
	}
}
