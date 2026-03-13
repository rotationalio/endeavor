package cache

import (
	"sync"
)

// SafeMap stores values in a concurrency-safe fashion using a mutex
// and double-checked locking for GetOrCreate. Key type K must be comparable.
type SafeMap[K comparable, V any] struct {
	sync.RWMutex
	values map[K]V //TODO: look at https://pkg.go.dev/sync#Map to see if we can use it internally
}

// Initialize initializes the cache. Must be called before use.
func (c *SafeMap[K, V]) Initialize() {
	c.values = make(map[K]V)
}

// Put inserts a value into the cache for the given key, overwriting any existing value.
func (c *SafeMap[K, V]) Put(id K, value V) {
	c.Lock()
	defer c.Unlock()
	c.values[id] = value
}

// GetOrCreate returns the value for the given key, creating it with create if necessary.
func (c *SafeMap[K, V]) GetOrCreate(id K, create func(K) (V, error)) (V, error) {
	var (
		ok bool
		v  V
	)

	c.RLock()
	if v, ok = c.values[id]; ok {
		c.RUnlock()
		return v, nil
	}
	c.RUnlock()

	c.Lock()
	defer c.Unlock()
	if v, ok = c.values[id]; ok {
		return v, nil
	}

	var err error
	if v, err = create(id); err != nil {
		return v, err
	}
	c.values[id] = v
	return v, nil
}

// Get returns the value for the given key, or the zero value of V if not present.
func (c *SafeMap[K, V]) Get(id K) V {
	c.RLock()
	defer c.RUnlock()
	return c.values[id]
}

// FindKey returns the first key whose value satisfies predicate, or the zero value
// of K and false if none match.
func (c *SafeMap[K, V]) FindKey(predicate func(V) bool) (k K, found bool) {
	c.RLock()
	defer c.RUnlock()
	for k, v := range c.values {
		if predicate(v) {
			return k, true
		}
	}

	var zero K
	return zero, false
}

// Delete removes the value for the given key from the cache.
func (c *SafeMap[K, V]) Delete(id K) {
	c.Lock()
	defer c.Unlock()
	delete(c.values, id)
}

// CloseAll calls closeFn for each (key, value) and then clears the cache.
func (c *SafeMap[K, V]) CloseAll(closeFn func(K, V)) {
	c.Lock()
	defer c.Unlock()
	for id, value := range c.values {
		closeFn(id, value)
		delete(c.values, id)
	}
}
