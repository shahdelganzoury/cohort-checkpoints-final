package main

import (
	"maps"
	"strconv"
	"testing"
	"time"
)

func checkEqualCounts(t *testing.T, a, b map[string]int, want bool) {
	t.Helper()
	originalA, originalB := maps.Clone(a), maps.Clone(b)
	if got := EqualCounts(a, b); got != want || !maps.Equal(a, originalA) || !maps.Equal(b, originalB) {
		t.Fatalf("got %t, want %t with both maps preserved", got, want)
	}
}

func TestEqualCountsExample(t *testing.T) {
	checkEqualCounts(t, map[string]int{"x": 0}, map[string]int{"y": 0}, false)
}

func TestEqualCountsPerformance(t *testing.T) {
	a := make(map[string]int, 60000)
	for i := 0; i < 60000; i++ {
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
