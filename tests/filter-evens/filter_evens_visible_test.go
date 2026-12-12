package main

import (
	"slices"
	"testing"
	"time"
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

func TestFilterEvensPerformance(t *testing.T) {
	values := make([]int, 120000)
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
