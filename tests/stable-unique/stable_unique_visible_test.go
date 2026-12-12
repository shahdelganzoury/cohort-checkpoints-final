package main

import (
	"slices"
	"strconv"
	"testing"
	"time"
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

func TestStableUniquePerformance(t *testing.T) {
	values := make([]string, 60000)
	for i := range values {
		values[i] = strconv.Itoa(i)
	}
	input := append(slices.Clone(values), values...)
	done := make(chan []string, 1)
	go func() {
		done <- StableUnique(input)
	}()
	select {
	case got := <-done:
		if !slices.Equal(got, values) {
			t.Fatal("Stable Unique returned the wrong values")
		}
	case <-time.After(800 * time.Millisecond):
		t.Fatal("Stable Unique exceeded its time budget; track membership with efficient lookups")
	}
}
