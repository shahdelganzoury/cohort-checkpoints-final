//go:build hidden

package main

import (
	"slices"
	"strconv"
	"testing"
	"time"
)

func TestHiddenStableUniqueEdgeCases(t *testing.T) {
	checkStableUnique(t, nil, nil)
	checkStableUnique(t, []string{"", "", "أ", "أ"}, []string{"", "أ"})
	checkStableUnique(t, []string{"b", "aa", "b", "a", "aa"}, []string{"b", "aa", "a"})
}

func TestHiddenStableUniquePerformance(t *testing.T) {
	values := make([]string, 80000)
	for i := range values {
		values[i] = strconv.Itoa(i)
	}
	input := append(slices.Clone(values), values...)
	done := make(chan []string, 1)
	go func() {
		done <- StableUnique(input)
	}()
	select {
	case got := <-done:
		if !slices.Equal(got, values) {
			t.Fatal("Stable Unique returned the wrong values")
		}
	case <-time.After(800 * time.Millisecond):
		t.Fatal("Stable Unique exceeded its time budget; track membership with efficient lookups")
	}
}
