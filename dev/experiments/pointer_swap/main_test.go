package main

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
)

const readsPerSwap = 1000

type target struct {
	value int
}

var benchmarkSink atomic.Int64

// These two benchmarks are intentionally high-contention: each operation performs
// 1,000 reads and one swap, and every parallel worker also swaps the pointer.
func BenchmarkAtomicPointerSwap(b *testing.B) {
	var pointer atomic.Pointer[target]
	pointer.Store(&target{value: 1})

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		current := &target{value: 1}
		next := &target{value: 2}
		sum := 0
		for pb.Next() {
			for range readsPerSwap {
				sum += pointer.Load().value
			}
			pointer.Store(next)
			current, next = next, current
		}
		benchmarkSink.Add(int64(sum))
		runtime.KeepAlive(current)
	})
}

func BenchmarkRWMutexSwap(b *testing.B) {
	var mutex sync.RWMutex
	pointer := &target{value: 1}

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		current := &target{value: 1}
		next := &target{value: 2}
		sum := 0
		for pb.Next() {
			for range readsPerSwap {
				mutex.RLock()
				value := pointer.value
				mutex.RUnlock()
				sum += value
			}
			mutex.Lock()
			pointer = next
			mutex.Unlock()
			current, next = next, current
		}
		benchmarkSink.Add(int64(sum))
		runtime.KeepAlive(current)
	})
}

//go:noinline
func atomicPointerLoad(pointer *atomic.Pointer[target]) *target {
	return pointer.Load()
}

//go:noinline
func rwMutexLoad(mutex *sync.RWMutex, pointer **target) *target {
	mutex.RLock()
	value := *pointer
	mutex.RUnlock()
	return value
}

//go:noinline
func atomicPointerStore(pointer *atomic.Pointer[target], value *target) {
	pointer.Store(value)
}

//go:noinline
func rwMutexStore(mutex *sync.RWMutex, pointer **target, value *target) {
	mutex.Lock()
	*pointer = value
	mutex.Unlock()
}

func BenchmarkAtomicPointerLoad(b *testing.B) {
	var pointer atomic.Pointer[target]
	pointer.Store(&target{value: 1})

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		sum := 0
		for pb.Next() {
			sum += atomicPointerLoad(&pointer).value
		}
		benchmarkSink.Add(int64(sum))
	})
}

func BenchmarkRWMutexLoad(b *testing.B) {
	var mutex sync.RWMutex
	pointer := &target{value: 1}

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		sum := 0
		for pb.Next() {
			sum += rwMutexLoad(&mutex, &pointer).value
		}
		benchmarkSink.Add(int64(sum))
	})
}

func BenchmarkAtomicPointerStore(b *testing.B) {
	var pointer atomic.Pointer[target]
	next := &target{value: 2}
	pointer.Store(&target{value: 1})

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			atomicPointerStore(&pointer, next)
		}
	})
}

func BenchmarkRWMutexStore(b *testing.B) {
	var mutex sync.RWMutex
	pointer := &target{value: 1}
	next := &target{value: 2}

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			rwMutexStore(&mutex, &pointer, next)
		}
	})
}
