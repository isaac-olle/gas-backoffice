package _event_handlers_test

import (
	"errors"
	"testing"

	handlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/application/_event_handlers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	backofficeEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/stretchr/testify/require"
)

func TestReleaseClientOnClientDeleted(t *testing.T) {
	t.Parallel()
	subscription, client := ids.NewSubscriptionId().String(), ids.NewClientId().String()

	tests := []struct {
		name    string
		event   backofficeEvents.ClientDeleted
		fail    error
		want    []string
		wantErr bool
	}{
		{name: "projects the event", event: backofficeEvents.NewClientDeleted(client, subscription), want: []string{"release_client", subscription, client}},
		{name: "rejects an invalid subscription id", event: backofficeEvents.NewClientDeleted(client, "invalid"), wantErr: true},
		{name: "rejects an invalid resource id", event: backofficeEvents.NewClientDeleted("invalid", subscription), wantErr: true},
		{name: "returns the projection error", event: backofficeEvents.NewClientDeleted(client, subscription), fail: errors.New("db down"), want: []string{"release_client", subscription, client}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			projection := &projectionFake{err: tt.fail}
			err := handlers.NewReleaseClientOnClientDeleted(projection).Handle(t.Context(), tt.event)
			require.Equal(t, tt.wantErr, err != nil)
			require.Equal(t, tt.want, projection.calls)
		})
	}
}
