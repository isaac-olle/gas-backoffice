package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	"github.com/valkey-io/valkey-go"
)

var saveValkeyRecord = valkey.NewLuaScript(`
local current = redis.call('GET', KEYS[1])
if not current or current == '' then return 0 end
if cjson.decode(current).version ~= tonumber(ARGV[1]) then return 0 end
if not redis.call('SET', KEYS[1], ARGV[2], 'XX', 'KEEPTTL') then return 0 end
return 1
`)

var softDeleteValkeyRecord = valkey.NewLuaScript(`
local current = redis.call('GET', KEYS[1])
if not current or current == '' then return 0 end
if not redis.call('SET', KEYS[1], '', 'XX', 'KEEPTTL') then return 0 end
return 1
`)

type ValkeyRepository[T any] struct {
	client valkey.Client
}

type valkeyRecord[T any] struct {
	Version int `json:"version"`
	Value   T   `json:"value"`
}

func NewValkeyRepository[T any](client valkey.Client) *ValkeyRepository[T] {
	return &ValkeyRepository[T]{client: client}
}

func (r *ValkeyRepository[T]) Insert(ctx context.Context, key string, value T, version int, expiresAt time.Time) error {
	data, err := json.Marshal(valkeyRecord[T]{Version: version, Value: value})
	if err != nil {
		return fmt.Errorf("encode Valkey record: %w", err)
	}
	query := r.client.B().Set().Key(key).Value(string(data)).Nx().PxatMillisecondsTimestamp(expiresAt.UnixMilli()).Build()
	err = r.client.Do(ctx, query).Error()
	if valkey.IsValkeyNil(err) {
		return persistance.ErrAlreadyExists
	}
	return err
}

func (r *ValkeyRepository[T]) Save(ctx context.Context, key string, value T, version int) error {
	data, err := json.Marshal(valkeyRecord[T]{Version: version + 1, Value: value})
	if err != nil {
		return fmt.Errorf("encode Valkey record: %w", err)
	}
	args := []string{strconv.Itoa(version), string(data)}
	saved, err := saveValkeyRecord.Exec(ctx, r.client, []string{key}, args).AsInt64()
	if err != nil {
		return err
	}
	if saved == 0 {
		return persistance.ErrConcurrentModification
	}
	return nil
}

func (r *ValkeyRepository[T]) Find(ctx context.Context, key string) (T, int, error) {
	var record valkeyRecord[T]
	raw, err := r.client.Do(ctx, r.client.B().Get().Key(key).Build()).ToString()
	if valkey.IsValkeyNil(err) || (err == nil && raw == "") {
		return record.Value, 0, nil
	}
	if err != nil {
		return record.Value, 0, err
	}
	if err := json.Unmarshal([]byte(raw), &record); err != nil {
		return record.Value, 0, fmt.Errorf("decode Valkey record: %w", err)
	}
	return record.Value, record.Version, nil
}

func (r *ValkeyRepository[T]) Keys(ctx context.Context, pattern string) ([]string, error) {
	keys := make([]string, 0)
	seen := make(map[string]bool)
	for _, node := range r.client.Nodes() {
		var cursor uint64
		for {
			page, err := node.Do(ctx, node.B().Scan().Cursor(cursor).Match(pattern).Build()).AsScanEntry()
			if err != nil {
				return nil, err
			}
			for _, key := range page.Elements {
				if !seen[key] {
					keys = append(keys, key)
					seen[key] = true
				}
			}
			cursor = page.Cursor
			if cursor == 0 {
				break
			}
		}
	}
	return keys, nil
}

func (r *ValkeyRepository[T]) SoftDelete(ctx context.Context, key string) error {
	deleted, err := softDeleteValkeyRecord.Exec(ctx, r.client, []string{key}, nil).AsInt64()
	if err != nil {
		return err
	}
	if deleted == 0 {
		return persistance.ErrAlreadyDeleted
	}
	return nil
}

func (r *ValkeyRepository[T]) HardDelete(ctx context.Context, key string) error {
	return r.client.Do(ctx, r.client.B().Del().Key(key).Build()).Error()
}
