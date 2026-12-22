package get_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals/application/get"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubRepository struct {
	total int64
	err   error
	reads []get.Counter
}

func (s *stubRepository) Total(_ context.Context, table, groupType, groupID string) (int64, error) {
	s.reads = append(s.reads, get.Counter{TableName: table, GroupType: groupType, GroupID: groupID})
	return s.total, s.err
}

func (s *stubRepository) Increment(context.Context, string, string, string) error { return nil }
func (s *stubRepository) Decrement(context.Context, string, string, string) error { return nil }

func TestGet(t *testing.T) {
	t.Parallel()

	global := get.Counter{TableName: "audit_events", GroupType: "global"}
	grouped := get.Counter{TableName: "clients", GroupType: "subscription", GroupID: "sub-1"}
	tooMany := make([]get.Counter, totals.MaxCounters+1)
	for i := range tooMany {
		tooMany[i] = global
	}

	tests := []struct {
		name      string
		counters  []get.Counter
		repoErr   error
		want      []totals.Total
		wantErr   bool
		wantReads []get.Counter
	}{
		{
			name:      "reads the global counter when group_id is empty",
			counters:  []get.Counter{global},
			want:      []totals.Total{{TableName: "audit_events", GroupType: "global", Total: 42}},
			wantReads: []get.Counter{global},
		},
		{
			name:     "reads several counters in request order",
			counters: []get.Counter{grouped, global},
			want: []totals.Total{
				{TableName: "clients", GroupType: "subscription", GroupId: "sub-1", Total: 42},
				{TableName: "audit_events", GroupType: "global", Total: 42},
			},
			wantReads: []get.Counter{grouped, global},
		},
		{name: "rejects an empty request", counters: nil, wantErr: true},
		{name: "rejects more counters than the maximum", counters: tooMany, wantErr: true},
		{name: "rejects a missing table_name", counters: []get.Counter{{GroupType: "global"}}, wantErr: true},
		{name: "rejects a missing group_type", counters: []get.Counter{{TableName: "audit_events", GroupType: " "}}, wantErr: true},
		{name: "rejects the whole request when one counter is invalid", counters: []get.Counter{global, {}}, wantErr: true},
		{
			name:      "returns an error when a global counter is missing",
			counters:  []get.Counter{{TableName: "unknown", GroupType: "global"}},
			repoErr:   fmt.Errorf("%w: unknown", persistance.ErrTotalNotFound),
			wantErr:   true,
			wantReads: []get.Counter{{TableName: "unknown", GroupType: "global"}},
		},
		{
			name:      "returns an error when the repository fails",
			counters:  []get.Counter{global},
			repoErr:   fmt.Errorf("db"),
			wantErr:   true,
			wantReads: []get.Counter{global},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &stubRepository{total: 42, err: tt.repoErr}

			result, err := get.NewService(repo).Get(context.Background(), get.NewQuery(tt.counters...))

			assert.Equal(t, tt.wantReads, repo.reads)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, result)
		})
	}
}
