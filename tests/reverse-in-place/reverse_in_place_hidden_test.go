//go:build hidden

package main

import (
	"testing"
)

func TestHiddenReverseInPlaceEdgeCases(t *testing.T) {
	checkReverseInPlace(t, nil, nil)
	checkReverseInPlace(t, []int{5}, []int{5})
	checkReverseInPlace(t, []int{-1, 0, 3, 3}, []int{3, 3, 0, -1})
}

func TestHiddenReverseInPlaceSubslice(t *testing.T) {
	values := []int{9, 1, 2, 3, 8}
	checkReverseInPlace(t, values[1:4], []int{3, 2, 1})
	if values[0] != 9 || values[4] != 8 {
		t.Fatal("elements outside the subslice changed")
	}
}
