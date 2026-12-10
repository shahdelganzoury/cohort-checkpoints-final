//go:build hidden

package main

import (
	"testing"
	"time"
)

func TestHiddenTwoSumEdgeCases(t *testing.T) {
	checkTwoSum(t, []int{3, 3}, 6, 0, 1)
	checkTwoSum(t, []int{-1000000000, 5, 1000000000}, 0, 0, 2)
	checkTwoSum(t, []int{5, 0, 7, -5, 2}, -3, 3, 4)
}

func TestHiddenTwoSumPerformance(t *testing.T) {
	nums := make([]int, 10000)
	start := time.Now()
	for trial := 0; trial < 256; trial++ {
		for i := range nums {
			nums[i] = (i*7919+trial)%10000 + 1
		}
		first, second := 9996+trial%3, 9999
		nums[first], nums[second] = -1000000-trial, -2000000-trial
		checkTwoSum(t, nums, nums[first]+nums[second], first, second)
		if time.Since(start) > 3*time.Second {
			t.Fatal("Two Sum exceeded its performance budget; use a linear-time lookup")
		}
	}
}
