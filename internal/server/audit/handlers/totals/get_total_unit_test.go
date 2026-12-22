package totals_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals"
	totalGet "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals/application/get"
	handler "github.com/isaac-olle/gas-backoffice/internal/server/audit/handlers/totals"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/handlerstest"
	queryInfra "github.com/isaac-olle/gas-backoffice/internal/shared/buses/query/infrastructure"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubRepository struct {
	value int64
	err   error
	read  []totalGet.Counter
}

func (s *stubRepository) Total(_ context.Context, table, groupType, groupID string) (int64, error) {
	s.read = append(s.read, totalGet.Counter{TableName: table, GroupType: groupType, GroupID: groupID})
	return s.value, s.err
}
func (s *stubRepository) Increment(context.Context, string, string, string) error { return nil }
func (s *stubRepository) Decrement(context.Context, string, string, string) error { return nil }

func newHandler(repo *stubRepository) *handler.GetTotalHandler {
	bus := queryInfra.NewQueryBus()
	bus.Register(totalGet.QueryType, totalGet.NewQueryHandler(totalGet.NewService(repo)))
	return handler.NewGetTotalHandler(bus)
}

func TestGetTotalHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		rawQuery string
		repoErr  error
		wantRead []totalGet.Counter
		wantErr  bool
	}{
		{
			name:     "one global counter without group_id",
			rawQuery: "table_name=audit_events&group_type=global",
			wantRead: []totalGet.Counter{{TableName: "audit_events", GroupType: "global"}},
		},
		{
			name:     "several counters without group_id are all global",
			rawQuery: "table_name=audit_events&group_type=global&table_name=errors&group_type=global",
			wantRead: []totalGet.Counter{{TableName: "audit_events", GroupType: "global"}, {TableName: "errors", GroupType: "global"}},
		},
		{
			name:     "group_id is paired by position and may be empty",
			rawQuery: "table_name=clients&group_type=subscription&group_id=sub-1&table_name=clients&group_type=global&group_id=",
			wantRead: []totalGet.Counter{
				{TableName: "clients", GroupType: "subscription", GroupID: "sub-1"},
				{TableName: "clients", GroupType: "global"},
			},
		},
		{name: "no counters is rejected", rawQuery: "", wantErr: true},
		{name: "missing group_type is rejected", rawQuery: "table_name=clients", wantErr: true},
		{name: "unpaired group_type is rejected", rawQuery: "table_name=clients&group_type=global&group_type=global", wantErr: true},
		{
			name:     "group_id count other than zero or one per counter is rejected",
			rawQuery: "table_name=clients&group_type=global&table_name=users&group_type=author&group_id=a",
			wantErr:  true,
		},
		{
			name:     "repository error is returned",
			rawQuery: "table_name=audit_events&group_type=global",
			repoErr:  errors.New("db"),
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &stubRepository{value: 7, err: tt.repoErr}
			_, c := handlerstest.NewCtx(http.MethodGet, nil)
			c.Request.URL.RawQuery = tt.rawQuery

			result, err := newHandler(repo).Execute(c)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantRead, repo.read)
			response, ok := result.(handler.TotalsResponse)
			require.True(t, ok)
			require.Len(t, response.Items, len(tt.wantRead))
			for i, counter := range tt.wantRead {
				assert.Equal(t, totals.Total{TableName: counter.TableName, GroupType: counter.GroupType, GroupId: counter.GroupID, Total: 7}, response.Items[i])
			}
			require.NoError(t, newHandler(repo).Success(c, result))
			assert.Equal(t, http.StatusOK, c.Writer.Status())
		})
	}
}

func TestGetTotalHandler_Default(t *testing.T) {
	t.Parallel()
	h := handler.NewGetTotalHandler(handlerstest.NewQueryBus(nil, nil))
	_, c := handlerstest.NewCtx(http.MethodGet, nil)
	h.Default(c)
	assert.Equal(t, http.StatusInternalServerError, c.Writer.Status())
}
