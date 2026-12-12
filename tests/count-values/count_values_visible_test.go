package main

import (
	"maps"
	"slices"
	"testing"
	"time"
)

func checkCountValues(t *testing.T, values []int, want map[int]int) {
	t.Helper()
	before := slices.Clone(values)
	if got := CountValues(values); !maps.Equal(got, want) || !slices.Equal(values, before) {
		t.Fatalf("got %v, want %v with input preserved", got, want)
	}
}

func TestCountValuesExample(t *testing.T) {
	checkCountValues(t, []int{2, -1, 2, 0}, map[int]int{2: 2, -1: 1, 0: 1})
}

func TestCountValuesPerformance(t *testing.T) {
	values := make([]int, 120000)
	want := make(map[int]int, 60000)
	for i := range values {
		values[i] = i%60000 - 30000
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
