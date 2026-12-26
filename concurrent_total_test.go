package dmetrics

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// The counters are meant to be shared by goroutines (they are package level
// variables in callers), so their totals must be safe to update concurrently.
// Run with -race to see a failure on a plain total.

const (
	concurrentWorkers = 8
	concurrentPerWork = 1000
)

func runConcurrently(fn func()) {
	var wg sync.WaitGroup
	for i := 0; i < concurrentWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < concurrentPerWork; j++ {
				fn()
			}
		}()
	}
	wg.Wait()
}

func TestAvgDurationCounter_ConcurrentTotal(t *testing.T) {
	c := NewAvgDurationCounter(time.Second, time.Millisecond, "per call")
	runConcurrently(func() { c.AddDuration(time.Millisecond) })
	assert.Equal(t, time.Duration(concurrentWorkers*concurrentPerWork)*time.Millisecond, c.Total())
}

func TestAvgCounter_ConcurrentTotal(t *testing.T) {
	c := NewAvgCounter(time.Second, "events")
	runConcurrently(func() { c.IncBy(2) })
	assert.Equal(t, uint64(2*concurrentWorkers*concurrentPerWork), c.Total())
}

func TestRateCounter_ConcurrentTotal(t *testing.T) {
	c := NewRateCounter(time.Second, "events")
	runConcurrently(func() { c.Inc(); c.IncBy(2) })
	assert.Equal(t, uint64(3*concurrentWorkers*concurrentPerWork), c.Total())
}
