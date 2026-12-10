//go:build hidden

package main

import (
	"testing"
)

func TestHiddenLastCopyEdgeCases(t *testing.T) {
	checkLastCopy(t, []int{7}, -1, nil)
	checkLastCopy(t, []int{6, 8}, 99, []int{6, 8})
	checkLastCopy(t, nil, 3, nil)
}

func TestHiddenLastCopySmallSuffix(t *testing.T) {
	values := make([]int, 100000)
	values[len(values)-1] = 42
	got := LastCopy(values, 1)
	if len(got) != 1 || got[0] != 42 {
		t.Fatalf("got %v, want [42]", got)
	}
	got[0] = 7
	if values[len(values)-1] != 42 {
		t.Fatal("suffix shares input storage")
	}
}
