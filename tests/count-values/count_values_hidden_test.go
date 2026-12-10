//go:build hidden

package main

import (
	"testing"
	"time"
)

func TestHiddenCountValuesEdgeCases(t *testing.T) {
	checkCountValues(t, nil, nil)
	checkCountValues(t, []int{0, 0, 0}, map[int]int{0: 3})
	checkCountValues(t, []int{-9, 3, 3, -9, 5}, map[int]int{-9: 2, 3: 2, 5: 1})
}

func TestHiddenCountValuesPerformance(t *testing.T) {
	values := make([]int, 60000)
	want := make(map[int]int, 30000)
	for i := range values {
		values[i] = i%30000 - 15000
		want[values[i]] = 2
	}
	start := time.Now()
	checkCountValues(t, values, want)
	if time.Since(start) > 2*time.Second {
		t.Fatal("Count Values exceeded its performance budget; count each value during a single pass")
	}
}
