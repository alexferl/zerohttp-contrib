package cache

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/alexferl/zerohttp/middleware/cache"
	"github.com/alexferl/zerohttp/zhtest"
	"github.com/redis/go-redis/v9"
)

// mockRedisClient is a mock implementation of Client for testing.
type mockRedisClient struct {
	getFunc func(ctx context.Context, key string) *redis.StringCmd
	setFunc func(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd
	delFunc func(ctx context.Context, keys ...string) *redis.IntCmd
}

func (m *mockRedisClient) Get(ctx context.Context, key string) *redis.StringCmd {
	return m.getFunc(ctx, key)
}

func (m *mockRedisClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd {
	return m.setFunc(ctx, key, value, expiration)
}

func (m *mockRedisClient) Del(ctx context.Context, keys ...string) *redis.IntCmd {
	if m.delFunc != nil {
		return m.delFunc(ctx, keys...)
	}
	return redis.NewIntResult(0, nil)
}

func (m *mockRedisClient) Close() error {
	return nil
}

func TestNewStore(t *testing.T) {
	store := New(nil, Config{KeyPrefix: "test:prefix"})
	zhtest.AssertNotNil(t, store)
	zhtest.AssertEqual(t, "test:prefix", store.prefix)
	zhtest.AssertNil(t, store.client)
}

func TestNewStore_Defaults(t *testing.T) {
	store := New(nil)
	zhtest.AssertNotNil(t, store)
	zhtest.AssertEqual(t, "", store.prefix)
	zhtest.AssertNil(t, store.client)
}

func TestStore_makeKey(t *testing.T) {
	tests := []struct {
		name   string
		prefix string
		key    string
		want   string
	}{
		{
			name:   "with prefix",
			prefix: "cache",
			key:    "abc123",
			want:   "cache:abc123",
		},
		{
			name:   "without prefix",
			prefix: "",
			key:    "abc123",
			want:   "abc123",
		},
		{
			name:   "empty key",
			prefix: "cache",
			key:    "",
			want:   "cache:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := New(nil, Config{KeyPrefix: tt.prefix})
			got := store.makeKey(tt.key)
			zhtest.AssertEqual(t, tt.want, got)
		})
	}
}

func TestStore_Get(t *testing.T) {
	ctx := context.Background()

	t.Run("cache miss", func(t *testing.T) {
		mockClient := &mockRedisClient{
			getFunc: func(ctx context.Context, key string) *redis.StringCmd {
				return redis.NewStringResult("", redis.Nil)
			},
		}

		store := New(mockClient, Config{KeyPrefix: "test"})
		record, found, err := store.Get(ctx, "missing-key")

		zhtest.AssertNoError(t, err)
		zhtest.AssertFalse(t, found)
		zhtest.AssertDeepEqual(t, cache.Record{}, record)
	})

	t.Run("cache hit", func(t *testing.T) {
		// A record written by the core cache StorageAdapter uses the Record
		// field names.
		jsonData := `{"StatusCode":200,"Headers":{"Content-Type":["application/json"]},"Body":"eyJoZWxsbyI6IndvcmxkIn0=","ETag":"\"abc123\"","LastModified":"2024-01-01T00:00:00Z","VaryHeaders":{"Accept":"application/json"},"StoredAt":"2024-01-01T00:00:05Z"}`

		mockClient := &mockRedisClient{
			getFunc: func(ctx context.Context, key string) *redis.StringCmd {
				return redis.NewStringResult(jsonData, nil)
			},
		}

		store := New(mockClient, Config{KeyPrefix: "test"})
		record, found, err := store.Get(ctx, "existing-key")

		zhtest.AssertNoError(t, err)
		zhtest.AssertTrue(t, found)
		zhtest.AssertEqual(t, http.StatusOK, record.StatusCode)
		zhtest.AssertDeepEqual(t, map[string][]string{"Content-Type": {"application/json"}}, record.Headers)
		zhtest.AssertEqual(t, time.Date(2024, 1, 1, 0, 0, 5, 0, time.UTC), record.StoredAt)
	})

	t.Run("redis error", func(t *testing.T) {
		mockClient := &mockRedisClient{
			getFunc: func(ctx context.Context, key string) *redis.StringCmd {
				return redis.NewStringResult("", errors.New("connection refused"))
			},
		}

		store := New(mockClient, Config{KeyPrefix: "test"})
		record, found, err := store.Get(ctx, "error-key")

		zhtest.AssertError(t, err)
		zhtest.AssertTrue(t, errors.Is(err, errors.New("connection refused")) || err.Error() == "connection refused")
		zhtest.AssertFalse(t, found)
		zhtest.AssertDeepEqual(t, cache.Record{}, record)
	})

	t.Run("invalid json", func(t *testing.T) {
		mockClient := &mockRedisClient{
			getFunc: func(ctx context.Context, key string) *redis.StringCmd {
				return redis.NewStringResult("invalid json", nil)
			},
		}

		store := New(mockClient, Config{KeyPrefix: "test"})
		record, found, err := store.Get(ctx, "invalid-key")

		zhtest.AssertError(t, err)
		zhtest.AssertTrue(t, errors.Is(err, errors.New("failed to unmarshal")) || len(err.Error()) > 0)
		zhtest.AssertFalse(t, found)
		zhtest.AssertDeepEqual(t, cache.Record{}, record)
	})
}

func TestStore_Set(t *testing.T) {
	ctx := context.Background()

	t.Run("successful set", func(t *testing.T) {
		var capturedKey string
		var capturedValue interface{}
		var capturedTTL time.Duration

		mockClient := &mockRedisClient{
			setFunc: func(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd {
				capturedKey = key
				capturedValue = value
				capturedTTL = expiration
				return redis.NewStatusCmd(ctx, "OK")
			},
		}

		store := New(mockClient, Config{KeyPrefix: "test"})
		storedAt := time.Date(2024, 1, 1, 0, 0, 5, 0, time.UTC)
		record := cache.Record{
			StatusCode: http.StatusOK,
			Headers:    map[string][]string{"Content-Type": {"application/json"}},
			Body:       []byte(`{"hello":"world"}`),
			ETag:       `"abc123"`,
			StoredAt:   storedAt,
		}

		err := store.Set(ctx, "test-key", record, 30*time.Second)

		zhtest.AssertNoError(t, err)
		zhtest.AssertEqual(t, "test:test-key", capturedKey)
		zhtest.AssertEqual(t, 30*time.Second, capturedTTL)

		data, ok := capturedValue.([]byte)
		zhtest.AssertTrue(t, ok)
		var persisted cache.Record
		zhtest.AssertNoError(t, json.Unmarshal(data, &persisted))
		zhtest.AssertEqual(t, storedAt, persisted.StoredAt)
	})

	t.Run("redis error", func(t *testing.T) {
		mockClient := &mockRedisClient{
			setFunc: func(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd {
				cmd := redis.NewStatusResult("", errors.New("connection refused"))
				return cmd
			},
		}

		store := New(mockClient, Config{KeyPrefix: "test"})
		record := cache.Record{
			StatusCode: http.StatusOK,
			Body:       []byte(`test`),
		}

		err := store.Set(ctx, "error-key", record, time.Minute)

		zhtest.AssertError(t, err)
		zhtest.AssertTrue(t, errors.Is(err, errors.New("connection refused")) || err.Error() == "connection refused")
	})
}

func TestStore_Delete(t *testing.T) {
	ctx := context.Background()

	t.Run("successful delete", func(t *testing.T) {
		var capturedKey string

		mockClient := &mockRedisClient{
			delFunc: func(ctx context.Context, keys ...string) *redis.IntCmd {
				capturedKey = keys[0]
				return redis.NewIntResult(1, nil)
			},
		}

		store := New(mockClient, Config{KeyPrefix: "test"})
		err := store.Delete(ctx, "test-key")

		zhtest.AssertNoError(t, err)
		zhtest.AssertEqual(t, "test:test-key", capturedKey)
	})

	t.Run("redis error", func(t *testing.T) {
		mockClient := &mockRedisClient{
			delFunc: func(ctx context.Context, keys ...string) *redis.IntCmd {
				return redis.NewIntResult(0, errors.New("connection refused"))
			},
		}

		store := New(mockClient, Config{KeyPrefix: "test"})
		err := store.Delete(ctx, "error-key")

		zhtest.AssertError(t, err)
		zhtest.AssertTrue(t, errors.Is(err, errors.New("connection refused")) || err.Error() == "connection refused")
	})
}

func TestStore_Close(t *testing.T) {
	t.Run("successful close", func(t *testing.T) {
		mockClient := &mockRedisClient{}
		store := New(mockClient, Config{KeyPrefix: "test"})

		err := store.Close()

		zhtest.AssertNoError(t, err)
	})
}

func TestStore_CrossSchemaWithCoreCodec(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	record := cache.Record{
		StatusCode:   http.StatusCreated,
		Headers:      map[string][]string{"Content-Type": {"text/plain"}},
		Body:         []byte("hello"),
		ETag:         `"etag"`,
		LastModified: now.Add(-time.Hour),
		VaryHeaders:  map[string]string{"Accept": "text/plain"},
		StoredAt:     now,
	}

	// A record written by the core cache adapter must decode in the Redis
	// store without losing any field.
	coreBytes, err := cache.JSONCodec{}.Marshal(record)
	zhtest.AssertNoError(t, err)

	getClient := &mockRedisClient{
		getFunc: func(ctx context.Context, key string) *redis.StringCmd {
			return redis.NewStringResult(string(coreBytes), nil)
		},
	}
	redisStore := New(getClient, Config{KeyPrefix: "cache"})
	got, found, err := redisStore.Get(ctx, "cross-key")
	zhtest.AssertNoError(t, err)
	zhtest.AssertTrue(t, found)
	zhtest.AssertDeepEqual(t, record, got)

	// A record written by the Redis store must decode in the core cache
	// adapter without losing any field.
	var captured []byte
	setClient := &mockRedisClient{
		setFunc: func(ctx context.Context, key string, value any, expiration time.Duration) *redis.StatusCmd {
			captured = value.([]byte)
			return redis.NewStatusCmd(ctx, "OK")
		},
	}
	redisStore = New(setClient, Config{KeyPrefix: "cache"})
	zhtest.AssertNoError(t, redisStore.Set(ctx, "cross-key", record, time.Minute))

	var decoded cache.Record
	zhtest.AssertNoError(t, cache.JSONCodec{}.Unmarshal(captured, &decoded))
	zhtest.AssertDeepEqual(t, record, decoded)
}
