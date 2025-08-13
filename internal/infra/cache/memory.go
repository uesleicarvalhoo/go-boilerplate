package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/dgraph-io/ristretto"
	"github.com/pkg/errors"
)

var ErrCache = errors.New("unknow error")

const (
	numCounters = 1e7     // number of keys to track frequency of (10M).
	maxCost     = 1 << 30 // maximum cost of cache (1GB).
	bufferItems = 64      // number of keys per Get buffer.
)

type MemoryCache struct {
	User *ristretto.Cache
}

func NewMemoryCacheUser() (*MemoryCache, error) {
	user, err := ristretto.NewCache(&ristretto.Config{
		NumCounters: numCounters, // number of keys to track frequency of (10M).
		MaxCost:     maxCost,     // maximum cost of cache (1GB).
		BufferItems: bufferItems, // number of keys per Get buffer.
	})

	cache := &MemoryCache{
		User: user,
	}

	return cache, err
}

func (cache *MemoryCache) Set(ctx context.Context, key, value string, expiration time.Duration) error {
	ok := cache.User.SetWithTTL(key, value, 0, expiration)
	cache.User.Wait()

	if !ok {
		return errors.Wrap(ErrCache, "Error on set")
	}

	return nil
}

func (cache *MemoryCache) Get(ctx context.Context, key string) (string, error) {
	data, ok := cache.User.Get(key)
	if !ok {
		return "", errors.Wrap(ErrCache, "Error on get")
	}

	return fmt.Sprintf("%s", data), nil
}

func (cache *MemoryCache) Del(ctx context.Context, key string) error {
	cache.User.Del(key)

	return nil
}
