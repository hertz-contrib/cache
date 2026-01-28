package persist

import (
	"context"
	"errors"
	"time"

	"github.com/coocood/freecache"
)

type FreeCacheStore struct {
	cache *freecache.Cache
}

func NewFreeCacheStore(size int) *FreeCacheStore {
	return &FreeCacheStore{
		cache: freecache.NewCache(size),
	}
}

func (store *FreeCacheStore) Set(ctx context.Context, key string, value interface{}, expire time.Duration) error {
	payload, err := Serialize(value)
	if err != nil {
		return err
	}
	expireSeconds := int(expire.Seconds())
	if expireSeconds == 0 {
		expireSeconds = 1
	}
	return store.cache.Set([]byte(key), payload, expireSeconds)
}

func (store *FreeCacheStore) Get(ctx context.Context, key string, value interface{}) error {
	payload, err := store.cache.Get([]byte(key))
	if err != nil {
		if errors.Is(err, freecache.ErrNotFound) {
			return ErrCacheMiss
		}
		return err
	}
	return Deserialize(payload, value)
}

func (store *FreeCacheStore) Delete(ctx context.Context, key string) error {
	store.cache.Del([]byte(key))
	return nil
}
