//go:build hidden

package main

import (
	"testing"
)

func TestHiddenFilterEvensEdgeCases(t *testing.T) {
	checkFilterEvens(t, nil, nil)
	checkFilterEvens(t, []int{1, -3, 5}, nil)
	checkFilterEvens(t, []int{2, 4, 0, -8}, []int{2, 4, 0, -8})
}
