//go:build hidden

package main

import (
	"maps"
	"testing"
	"time"
)

func TestHiddenCountValuesEdgeCases(t *testing.T) {
	checkCountValues(t, nil, nil)
	checkCountValues(t, []int{0, 0, 0}, map[int]int{0: 3})
	checkCountValues(t, []int{-9, 3, 3, -9, 5}, map[int]int{-9: 2, 3: 2, 5: 1})
}

func TestHiddenCountValuesPerformance(t *testing.T) {
	values := make([]int, 150000)
	want := make(map[int]int, 75000)
	for i := range values {
		values[i] = i%75000 - 37500
		want[values[i]] = 2
	}
	done := make(chan map[int]int, 1)
	go func() {
		done <- CountValues(values)
	}()
	select {
	case got := <-done:
		if !maps.Equal(got, want) {
			t.Fatal("Count Values returned the wrong counts")
		}
	case <-time.After(800 * time.Millisecond):
		t.Fatal("Count Values exceeded its time budget; count each value during a single pass")
	}
}
