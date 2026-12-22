package _event_handlers_test

import (
	"errors"
	"testing"

	handlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/application/_event_handlers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	backofficeEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/stretchr/testify/require"
)

func TestAssignClientOnClientCreated(t *testing.T) {
	t.Parallel()
	subscription, client := ids.NewSubscriptionId().String(), ids.NewClientId().String()

	tests := []struct {
		name    string
		event   backofficeEvents.ClientCreated
		fail    error
		want    []string
		wantErr bool
	}{
		{name: "projects the event", event: backofficeEvents.NewClientCreated(client, "Web", subscription), want: []string{"assign_client", subscription, client, "Web"}},
		{name: "rejects an invalid subscription id", event: backofficeEvents.NewClientCreated(client, "Web", "invalid"), wantErr: true},
		{name: "rejects an invalid resource id", event: backofficeEvents.NewClientCreated("invalid", "Web", subscription), wantErr: true},
		{name: "returns the projection error", event: backofficeEvents.NewClientCreated(client, "Web", subscription), fail: errors.New("db down"), want: []string{"assign_client", subscription, client, "Web"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			projection := &projectionFake{err: tt.fail}
			err := handlers.NewAssignClientOnClientCreated(projection).Handle(t.Context(), tt.event)
			require.Equal(t, tt.wantErr, err != nil)
			require.Equal(t, tt.want, projection.calls)
		})
	}
}
