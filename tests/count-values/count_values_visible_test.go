package main

import (
	"maps"
	"slices"
	"testing"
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
