package main

import (
	"runtime"
	"testing"
	"time"
)

func checkSumArray(t *testing.T, values []int, want int) {
	t.Helper()
	if got := SumArray(values); got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
}

func TestSumArrayExample(t *testing.T) {
	checkSumArray(t, []int{4, -2, 7}, 9)
}

func TestSumArrayPerformance(t *testing.T) {
	values := make([]int, 120000)
	want := 0
	for i := range values {
		values[i] = i%7 - 3
		want += values[i]
	}
	done := make(chan int, 1)
	go func() {
		done <- SumArray(values)
	}()
	select {
	case got := <-done:
		if got != want {
			t.Fatalf("got %d, want %d", got, want)
		}
	case <-time.After(800 * time.Millisecond):
		t.Fatal("Sum Array exceeded its time budget; add the values once, in a single pass")
	}
}

func TestSumArraySpace(t *testing.T) {
	values := make([]int, 20000)
	for i := range values {
		values[i] = 1
	}
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	got := SumArray(values)
	runtime.ReadMemStats(&after)
	if got != len(values) {
		t.Fatalf("got %d, want %d", got, len(values))
	}
	if after.Mallocs-before.Mallocs > 32 || after.TotalAlloc-before.TotalAlloc > 8<<10 {
		t.Fatal("Sum Array used too much extra memory; add the values in constant extra space")
	}
	if after.StackInuse > before.StackInuse+256<<10 {
		t.Fatal("Sum Array used too much stack; add the values in constant extra space")
	}
}
