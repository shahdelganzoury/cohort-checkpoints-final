//go:build hidden

package main

import (
	"testing"
)

func TestHiddenSumArrayEdgeCases(t *testing.T) {
	checkSumArray(t, nil, 0)
	checkSumArray(t, []int{-9, -8, 0}, -17)
	checkSumArray(t, []int{10, -10, 4, 4}, 8)
}
