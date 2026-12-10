package main

import (
	"testing"
)

func checkSumArray(t *testing.T, values []int, want int) {
	t.Helper()
	if got := SumArray(values); got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
}

func TestSumArrayExample(t *testing.T) {
	checkSumArray(t, []int{4, -2, 7}, 9)
}
