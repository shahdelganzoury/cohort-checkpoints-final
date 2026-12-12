package main

import (
	"testing"
	"time"
)

func checkTwoSum(t *testing.T, nums []int, target, first, second int) {
	t.Helper()
	got := TwoSum(nums, target)
	if len(got) != 2 || !(got[0] == first && got[1] == second || got[0] == second && got[1] == first) {
		t.Fatalf("got %v, want indices %d and %d in either order", got, first, second)
	}
}

func TestTwoSumExample(t *testing.T) {
	checkTwoSum(t, []int{8, 1, 6, 4}, 10, 2, 3)
}

func TestTwoSumPerformance(t *testing.T) {
	nums := make([]int, 120000)
	for i := range nums {
		nums[i] = i + 1
	}
	first, second := len(nums)-2, len(nums)-1
	nums[first], nums[second] = -1000000, -2000000
	target := nums[first] + nums[second]

	done := make(chan []int, 1)
	go func() {
		done <- TwoSum(nums, target)
	}()
	select {
	case got := <-done:
		if len(got) != 2 || !((got[0] == first && got[1] == second) || (got[0] == second && got[1] == first)) {
			t.Fatalf("got %v, want indices %d and %d in either order", got, first, second)
		}
	case <-time.After(800 * time.Millisecond):
		t.Fatal("Two Sum exceeded its time budget; find the pair with one pass and a lookup")
	}
}
