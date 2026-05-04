package cache_test

import (
	"math/rand"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/cache"
)

type mayfly struct {
	expired bool
	touched int
}

func (m *mayfly) Touch() {
	m.touched++
}

func (m *mayfly) Expired() bool {
	return m.expired
}

func TestTTL(t *testing.T) {
	t.Parallel()
	ttl := cache.NewTTL[string, *mayfly](8)
	alpha := &mayfly{expired: false}
	bravo := &mayfly{expired: false}

	// The cache should be empty.
	require.Equal(t, 0, ttl.Len(), "cache should be empty")

	// Put an item into the cache.
	ttl.Put("alpha", alpha)
	require.Equal(t, 1, ttl.Len(), "cache should have 1 item")

	// Get the item from the cache.
	value, ok := ttl.Get("alpha")
	require.True(t, ok, "should have found the item")
	require.False(t, value.Expired(), "item should not be expired")
	require.Equal(t, 1, value.touched, "item should have been touched once")

	// Put another item into the cache.
	ttl.Put("bravo", bravo)
	require.Equal(t, 2, ttl.Len(), "cache should have 2 items")

	// Get the item from the cache.
	value, ok = ttl.Get("bravo")
	require.True(t, ok, "should have found the item")
	require.False(t, value.Expired(), "item should not be expired")
	require.Equal(t, 1, value.touched, "item should have been touched once")

	// Get alpha from the cache
	value, ok = ttl.Get("alpha")
	require.True(t, ok, "should have found the item")
	require.False(t, value.Expired(), "item should not be expired")
	require.Equal(t, 1, value.touched, "item should have been touched once on put")

	// Overwrite alpha as expired.
	alpha.expired = true
	require.Equal(t, 2, ttl.Len(), "cache should have 2 items")

	// Get alpha from the cache
	value, ok = ttl.Get("alpha")
	require.False(t, ok, "should not have found the item")
	require.Nil(t, value, "value should be nil")

	// Overwrite alpha key as bravo value and check that it is touched again.
	ttl.Put("alpha", bravo)
	require.Equal(t, 2, ttl.Len(), "cache should have 2 items")
	value, ok = ttl.Get("alpha")
	require.True(t, ok, "should have found the item")
	require.False(t, value.Expired(), "item should not be expired")
	require.Equal(t, 2, value.touched, "item should have been touched twice")

	// Delete alpha from the cache.
	ttl.Delete("alpha")
	require.Equal(t, 1, ttl.Len(), "cache should have 1 item")
	value, ok = ttl.Get("alpha")
	require.False(t, ok, "should not have found the item")
	require.Nil(t, value, "value should be nil")
}

func TestTTLCacheMiss(t *testing.T) {
	// An item not in the cache should return false.
	t.Parallel()
	ttl := cache.NewTTL[string, *mayfly](8)

	// Populate the cache with some items.
	for i := range 6 {
		ttl.Put(keyOf(i), &mayfly{expired: false})
	}
	require.Equal(t, 6, ttl.Len(), "cache should have 6 items")

	value, ok := ttl.Get("notinthecacheforsure")
	require.False(t, ok, "should not have found the item")
	require.Nil(t, value, "value should be nil")
}

func TestTTLCannotAddExpiredItem(t *testing.T) {
	t.Parallel()
	ttl := cache.NewTTL[string, *mayfly](8)
	alpha := &mayfly{expired: true}

	// Put an expired item into the cache.
	ttl.Put("alpha", alpha)
	require.Equal(t, 0, ttl.Len(), "cache should be empty")

	// Get the item from the cache.
	value, ok := ttl.Get("alpha")
	require.False(t, ok, "should not have found the item")
	require.Nil(t, value, "value should be nil")
	require.Equal(t, 0, alpha.touched, "item should not have been touched")
}

func TestTTLContains(t *testing.T) {
	t.Parallel()
	ttl := cache.NewTTL[string, *mayfly](8)

	// Populate the cache with some items.
	for i := range 6 {
		ttl.Put(keyOf(i), &mayfly{expired: false})
	}
	require.Equal(t, 6, ttl.Len(), "cache should have 6 items")

	// Should not contain key zulu
	require.False(t, ttl.Contains("zulu"), "should not contain key zulu")

	// Should contain key alpha
	require.True(t, ttl.Contains("alpha"), "should contain key alpha")

	// Delete alpha from the cache.
	ttl.Delete("alpha")
	require.Equal(t, 5, ttl.Len(), "cache should have 5 items")
	require.False(t, ttl.Contains("alpha"), "should not contain key alpha")
}

func TestTTLClear(t *testing.T) {
	t.Parallel()
	ttl := cache.NewTTL[string, *mayfly](8)

	// Populate the cache with some items.
	vals := make([]*mayfly, 0, len(keys))
	for _, key := range keys {
		val := &mayfly{expired: false}
		vals = append(vals, val)
		ttl.Put(key, val)
	}
	require.Equal(t, len(keys), ttl.Len(), "cache should have %d items", len(keys))

	// Expire every third item.
	for i := 0; i < len(vals); i += 3 {
		vals[i].expired = true
	}

	// Clear the cache.
	ttl.Clear()
	require.Equal(t, (len(vals)/3)*2, ttl.Len(), "cache should be cleared of expired items")
}

func TestTTLRun(t *testing.T) {
	t.Parallel()
	ttl := cache.NewTTL[string, *mayfly](8)

	// Populate the cache with some items.
	vals := make([]*mayfly, 0, len(keys))
	for _, key := range keys {
		val := &mayfly{expired: false}
		vals = append(vals, val)
		ttl.Put(key, val)
	}
	require.Equal(t, len(keys), ttl.Len(), "cache should have %d items", len(keys))

	// Expire every third item.
	for i := 0; i < len(vals); i += 3 {
		vals[i].expired = true
	}

	// Run the cache clear routine.
	err := ttl.Run(1 * time.Millisecond)
	require.NoError(t, err, "should not have error running cache clear routine")
	defer ttl.Stop()

	// Cannot run the cache clear routine twice without error
	err = ttl.Run(1 * time.Millisecond)
	require.ErrorIs(t, err, cache.ErrAlreadyRunning, "should have error running cache clear routine twice")

	time.Sleep(5 * time.Millisecond)
	require.Equal(t, (len(vals)/3)*2, ttl.Len(), "cache should be cleared of expired items")
}

func TestTTLThreadSafety(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping race detector test in short mode")
		return
	}

	// This test should be run with the race detector enabled.
	ttl := cache.NewTTL[string, *mayfly](8)

	// Run the cache clear routine.
	ttl.Run(10 * time.Millisecond)
	defer ttl.Stop()

	// Create values for all keys
	vals := make([]*mayfly, 0, len(keys))
	for range keys {
		vals = append(vals, &mayfly{expired: false})
	}

	// Get a random item from the cache.
	randmayfly := func() (string, *mayfly) {
		key, i := randitem()
		return key, vals[i%len(vals)]
	}

	// Run 8 go routines that will perform random operations on the cache.
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 128 {
				key, val := randmayfly()
				switch rand.Intn(6) {
				case 0:
					ttl.Len()
				case 1:
					ttl.Get(key)
				case 2:
					ttl.Put(key, val)
				case 3:
					ttl.Delete(key)
				case 4:
					ttl.Contains(key)
				case 5:
					ttl.Clear()
				}

				time.Sleep(randsleep())
			}
		}()
	}
	wg.Wait()

	require.GreaterOrEqual(t, ttl.Len(), 1, "cache should have at least 1 item")
	require.LessOrEqual(t, ttl.Len(), len(keys), "cache should have at most %d items", len(keys))
}
