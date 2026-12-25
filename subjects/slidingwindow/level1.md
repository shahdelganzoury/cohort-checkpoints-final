# Level 1: Max Window Sum

**Difficulty:** Easy  
**Focus:** Add the entering element, drop the leaving one

## Problem

Given an integer slice `nums` and an integer `k`, return the largest sum of any `k` consecutive elements.

If `k <= 0` or `k` is larger than `len(nums)`, there is no window: return `0`.

The values can be negative, so the answer can be negative.

## Function

```go
func MaxWindowSum(nums []int, k int) int
```

## Examples

- `nums = [2,1,5,1,3,2]`, `k = 3` returns `9` (window `[5,1,3]`)
- `nums = [-3,-1,-2]`, `k = 2` returns `-3` (window `[-1,-2]`)
- `nums = [4]`, `k = 5` returns `0` (k is larger than the slice)

## Constraints

- `0 <= len(nums) <= 1000000`
- `-10000 <= nums[i] <= 10000`
- `-1000000 <= k <= 1000000`

## Solution

```go
func MaxWindowSum(nums []int, k int) int {
	if k <= 0 || k > len(nums) {
		return 0
	}
	sum := 0
	for i := 0; i < k; i++ {
		sum += nums[i]
	}
	best := sum
	for i := k; i < len(nums); i++ {
		sum += nums[i] - nums[i-k]
		if sum > best {
			best = sum
		}
	}
	return best
}
```

**Key idea:** Slide the window by adding the entering element and subtracting the leaving one. O(n) time, O(1) space.
