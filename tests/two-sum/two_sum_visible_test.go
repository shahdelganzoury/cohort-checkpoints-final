package main

import (
	"testing"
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
