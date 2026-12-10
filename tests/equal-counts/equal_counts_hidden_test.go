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
	a := make(map[string]int, 30000)
	for i := 0; i < 30000; i++ {
		a[strconv.Itoa(i)] = i % 3
	}
	b := maps.Clone(a)
	start := time.Now()
	checkEqualCounts(t, a, b, true)
	if time.Since(start) > 2*time.Second {
		t.Fatal("Equal Counts exceeded its performance budget; compare keys with direct lookups")
	}
}
