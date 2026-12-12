package main

import (
	"runtime"
	"slices"
	"testing"
	"time"
)

func checkReverseInPlace(t *testing.T, values, want []int) {
	t.Helper()
	ReverseInPlace(values)
	if !slices.Equal(values, want) {
		t.Fatalf("got %v, want %v", values, want)
	}
}

func TestReverseInPlaceExample(t *testing.T) {
	checkReverseInPlace(t, []int{1, 2, 3}, []int{3, 2, 1})
}

func TestReverseInPlacePerformance(t *testing.T) {
	values := make([]int, 80000)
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

func TestReverseInPlaceSpace(t *testing.T) {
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
