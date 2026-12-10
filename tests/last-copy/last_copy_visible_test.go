package main

import (
	"slices"
	"testing"
)

func checkLastCopy(t *testing.T, values []int, n int, want []int) {
	t.Helper()
	before := slices.Clone(values)
	got := LastCopy(values, n)
	if !slices.Equal(got, want) || !slices.Equal(values, before) {
		t.Fatal("incorrect suffix or input mutation")
	}
	if len(got) > 0 {
		got[0] ^= 1
		if !slices.Equal(values, before) {
			t.Fatal("result shares input storage")
		}
	}
}

func TestLastCopyExample(t *testing.T) {
	checkLastCopy(t, []int{1, 2, 3, 4}, 2, []int{3, 4})
}
