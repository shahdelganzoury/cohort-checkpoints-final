package main

import (
	"slices"
	"testing"
)

func checkReverseInPlace(t *testing.T, values, want []int) {
	t.Helper()
	ReverseInPlace(values)
	if !slices.Equal(values, want) {
		t.Fatalf("got %v, want %v", values, want)
	}
}

func TestReverseInPlaceExample(t *testing.T) {
	checkReverseInPlace(t, []int{1, 2, 3}, []int{3, 2, 1})
}
