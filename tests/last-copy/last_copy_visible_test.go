package main

import (
	"slices"
	"testing"
	"time"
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

func TestLastCopyPerformance(t *testing.T) {
	values := make([]int, 120000)
	for i := range values {
		values[i] = i
	}
	want := []int{119990, 119991, 119992, 119993, 119994, 119995, 119996, 119997, 119998, 119999}
	done := make(chan []int, 1)
	go func() {
		done <- LastCopy(values, 10)
	}()
	select {
	case got := <-done:
		if !slices.Equal(got, want) {
			t.Fatal("Last Copy returned the wrong suffix")
		}
	case <-time.After(800 * time.Millisecond):
		t.Fatal("Last Copy exceeded its time budget; copy only the requested suffix")
	}
}
