//go:build hidden

package main

import (
	"slices"
	"testing"
	"time"
)

func TestHiddenLastCopyEdgeCases(t *testing.T) {
	checkLastCopy(t, []int{7}, -1, nil)
	checkLastCopy(t, []int{6, 8}, 99, []int{6, 8})
	checkLastCopy(t, nil, 3, nil)
}

func TestHiddenLastCopySmallSuffix(t *testing.T) {
	values := make([]int, 100000)
	values[len(values)-1] = 42
	got := LastCopy(values, 1)
	if len(got) != 1 || got[0] != 42 {
		t.Fatalf("got %v, want [42]", got)
	}
	got[0] = 7
	if values[len(values)-1] != 42 {
		t.Fatal("suffix shares input storage")
	}
}

func TestHiddenLastCopyPerformance(t *testing.T) {
	values := make([]int, 150000)
	for i := range values {
		values[i] = i
	}
	want := []int{149990, 149991, 149992, 149993, 149994, 149995, 149996, 149997, 149998, 149999}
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
