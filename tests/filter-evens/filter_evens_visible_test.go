package main

import (
	"slices"
	"testing"
)

func checkFilterEvens(t *testing.T, values, want []int) {
	t.Helper()
	before := slices.Clone(values)
	got := FilterEvens(values)
	if !slices.Equal(got, want) || !slices.Equal(values, before) {
		t.Fatal("incorrect result or input mutation")
	}
	if len(got) > 0 {
		got[0] ^= 1
		if !slices.Equal(values, before) {
			t.Fatal("result shares input storage")
		}
	}
}

func TestFilterEvensExample(t *testing.T) {
	checkFilterEvens(t, []int{-2, 3, 0, 4, 4}, []int{-2, 0, 4, 4})
}
