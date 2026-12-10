package main

import (
	"slices"
	"testing"
)

func checkStableUnique(t *testing.T, values, want []string) {
	t.Helper()
	before := slices.Clone(values)
	got := StableUnique(values)
	if !slices.Equal(got, want) || !slices.Equal(values, before) {
		t.Fatal("incorrect order, content, or input mutation")
	}
	if len(got) > 0 {
		got[0] += "!"
		if !slices.Equal(values, before) {
			t.Fatal("result shares input storage")
		}
	}
}

func TestStableUniqueExample(t *testing.T) {
	checkStableUnique(t, []string{"go", "", "go", "Go"}, []string{"go", "", "Go"})
}
