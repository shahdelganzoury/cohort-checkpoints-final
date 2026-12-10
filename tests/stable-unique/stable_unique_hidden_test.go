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
	values := make([]string, 40000)
	for i := range values {
		values[i] = strconv.Itoa(i)
	}
	input := append(slices.Clone(values), values...)
	start := time.Now()
	checkStableUnique(t, input, values)
	if time.Since(start) > 2*time.Second {
		t.Fatal("Stable Unique exceeded its performance budget; track membership with efficient lookups")
	}
}
