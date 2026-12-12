//go:build hidden

package main

import (
	"slices"
	"testing"
	"time"
)

func TestHiddenFilterEvensEdgeCases(t *testing.T) {
	checkFilterEvens(t, nil, nil)
	checkFilterEvens(t, []int{1, -3, 5}, nil)
	checkFilterEvens(t, []int{2, 4, 0, -8}, []int{2, 4, 0, -8})
}

func TestHiddenFilterEvensPerformance(t *testing.T) {
	values := make([]int, 150000)
	want := make([]int, 0, len(values)/2)
	for i := range values {
		values[i] = i - 20
		if values[i]%2 == 0 {
			want = append(want, values[i])
		}
	}
	done := make(chan []int, 1)
	go func() {
		done <- FilterEvens(values)
	}()
	select {
	case got := <-done:
		if !slices.Equal(got, want) {
			t.Fatal("Filter Evens returned the wrong values")
		}
	case <-time.After(800 * time.Millisecond):
		t.Fatal("Filter Evens exceeded its time budget; keep the even values in a single pass")
	}
}
