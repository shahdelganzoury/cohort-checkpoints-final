package main

import (
	"maps"
	"testing"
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
