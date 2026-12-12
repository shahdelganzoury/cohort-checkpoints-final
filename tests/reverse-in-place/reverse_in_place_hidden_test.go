//go:build hidden

package main

import (
	"runtime"
	"slices"
	"testing"
	"time"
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

func TestHiddenReverseInPlacePerformance(t *testing.T) {
	values := make([]int, 150000)
	want := make([]int, len(values))
	for i := range values {
		values[i] = i
		want[len(values)-1-i] = i
	}
	done := make(chan struct{})
	go func() {
		ReverseInPlace(values)
		close(done)
	}()
	select {
	case <-done:
		if !slices.Equal(values, want) {
			t.Fatal("Reverse In Place returned the wrong order")
		}
	case <-time.After(800 * time.Millisecond):
		t.Fatal("Reverse In Place exceeded its time budget; swap inward in one pass")
	}
}

func TestHiddenReverseInPlaceSpace(t *testing.T) {
	values := make([]int, 4000)
	want := make([]int, len(values))
	for i := range values {
		values[i] = i
		want[len(values)-1-i] = i
	}
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	ReverseInPlace(values)
	runtime.ReadMemStats(&after)
	if !slices.Equal(values, want) {
		t.Fatal("Reverse In Place returned the wrong order")
	}
	if after.TotalAlloc-before.TotalAlloc > 8<<10 {
		t.Fatal("Reverse In Place allocated extra memory; reverse the supplied slice in place")
	}
}
