//go:build hidden

package main

import (
	"maps"
	"strconv"
	"testing"
	"time"
)

func TestHiddenEqualCountsEdgeCases(t *testing.T) {
	checkEqualCounts(t, nil, map[string]int{}, true)
	checkEqualCounts(t, map[string]int{"": 0, "a": -1}, map[string]int{"a": -1, "": 0}, true)
	checkEqualCounts(t, map[string]int{"a": 1}, map[string]int{"a": 2}, false)
}

func TestHiddenEqualCountsPerformance(t *testing.T) {
	a := make(map[string]int, 80000)
	for i := 0; i < 80000; i++ {
		a[strconv.Itoa(i)] = i % 3
	}
	b := maps.Clone(a)
	done := make(chan bool, 1)
	go func() {
		done <- EqualCounts(a, b)
	}()
	select {
	case got := <-done:
		if !got {
			t.Fatal("Equal Counts returned false for equal maps")
		}
	case <-time.After(800 * time.Millisecond):
		t.Fatal("Equal Counts exceeded its time budget; compare keys with direct lookups")
	}
}
