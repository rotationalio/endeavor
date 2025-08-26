package cache

import "sync"

// TODO: Implement proper LRU caching or use external library.
// This implementation does not have an eviction policy so it will grow indefinitely.
// We could use Hashicorp's lru package if we need a more robust solution in the short
// term.
type LRU struct {
	sync.RWMutex
	objects map[string]Object
}

type Object interface {
	Key() string
	Value() any
	Touch()
	Expired() bool
}

func NewLRU() *LRU {
	return &LRU{
		objects: make(map[string]Object),
	}
}

func (l *LRU) Get(key string) (_ any) {
	l.RLock()
	defer l.RUnlock()
	if obj, ok := l.objects[key]; !ok || obj.Expired() {
		return nil
	} else {
		return obj.Value()
	}
}

func (l *LRU) Add(obj Object) {
	l.Lock()
	defer l.Unlock()
	l.objects[obj.Key()] = obj
	obj.Touch()
}

func (l *LRU) Size() int {
	return len(l.objects)
}
