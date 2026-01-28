package persist

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFreeCacheStore(t *testing.T) {
	memoryStore := NewFreeCacheStore(10 * 1024 * 1024)

	ctx := context.Background()
	expectVal := "123"

	assert.Nil(t, memoryStore.Set(ctx, "test", expectVal, 1*time.Second))

	var value string
	assert.Nil(t, memoryStore.Get(ctx, "test", &value))
	assert.Equal(t, expectVal, value)

	time.Sleep(2 * time.Second)
	assert.Equal(t, ErrCacheMiss, memoryStore.Get(ctx, "test", &value))

	memoryStore.Set(ctx, "test", "new_value", 5*time.Second)

	var newValue string
	assert.Nil(t, memoryStore.Get(ctx, "test", &newValue))
	assert.Equal(t, "new_value", newValue)

	memoryStore.Delete(ctx, "test")

	assert.Equal(t, ErrCacheMiss, memoryStore.Get(ctx, "test", &newValue))
}
