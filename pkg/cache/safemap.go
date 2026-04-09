package cache

import (
	"sync"
)

// SafeMap stores values in a concurrency-safe fashion. Key type K must be
// comparable.
type SafeMap[K comparable, V any] struct {
	sync.Map
	sync.Mutex
}

// Put inserts a value into the cache for the given key, overwriting any
// existing value.
func (c *SafeMap[K, V]) Put(id K, value V) {
	c.Store(id, value)
}

// LoadOrStore returns the stored value, inserting value if the key is absent.
// The loaded result reports whether the key was already present. Does not
// serialize concurrent LoadOrStore calls for different keys.
func (c *SafeMap[K, V]) LoadOrStore(id K, value V) (actual V, loaded bool) {
	v, ok := c.Map.LoadOrStore(id, value)
	return v.(V), ok
}

// GetOrCreate returns the value for the given key, creating it with create if
// necessary.
func (c *SafeMap[K, V]) GetOrCreate(id K, create func(K) (V, error)) (V, error) {
	if v, ok := c.Load(id); ok {
		return v.(V), nil
	}

	// Double-checked locking pattern to ensure the create function is only
	// called once per key.
	c.Lock()
	defer c.Unlock()
	if v, ok := c.Load(id); ok {
		return v.(V), nil
	}

	v, err := create(id)
	if err != nil {
		var zero V
		return zero, err
	}
	c.Store(id, v)
	return v, nil
}

// Get returns the value for the given key, or the zero value of V if not
// present.
func (c *SafeMap[K, V]) Get(id K) V {
	v, ok := c.Load(id)
	if !ok {
		var zero V
		return zero
	}
	return v.(V)
}

// FindKey returns the first key whose value satisfies predicate, or the zero
// value of K and false if none match.
func (c *SafeMap[K, V]) FindKey(predicate func(V) bool) (k K, found bool) {
	c.Range(func(key, value any) bool {
		if predicate(value.(V)) {
			k = key.(K)
			found = true
			return false
		}
		return true
	})
	return k, found
}

// Delete removes the value for the given key from the cache.
func (c *SafeMap[K, V]) Delete(id K) {
	c.Map.Delete(id)
}

// CloseAll calls closeFn for each (key, value) and then deletes each pair from
// the cache.
func (c *SafeMap[K, V]) CloseAll(closeFn func(K, V)) {
	c.Lock()
	defer c.Unlock()
	c.Range(func(key, value any) bool {
		closeFn(key.(K), value.(V))
		c.Map.Delete(key)
		return true
	})
}
