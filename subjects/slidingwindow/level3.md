# Level 3: Count Windows

**Difficulty:** Easy  
**Focus:** Compare sums, not averages

## Problem

Given an integer slice `nums`, a window size `k` and an integer `threshold`, return how many windows of `k` consecutive elements have an average that is greater than or equal to `threshold`.

If `k <= 0` or `k` is larger than `len(nums)`, there are no windows: return `0`.

Hint: a window's average is at least `threshold` exactly when its sum is at least `k * threshold`, so you never need to divide.

## Function

```go
func CountWindows(nums []int, k, threshold int) int
```

## Examples

- `nums = [2,2,2,2,5,5,5,8]`, `k = 3`, `threshold = 4` returns `3` (windows `[2,5,5]`, `[5,5,5]`, `[5,5,8]`)
- `nums = [11,13,17,23,29,31,7,5,2,3]`, `k = 3`, `threshold = 5` returns `6`
- `nums = [1,2]`, `k = 3`, `threshold = 1` returns `0` (k is larger than the slice)

## Constraints

- `0 <= len(nums) <= 1000000`
- `1 <= nums[i] <= 10000`
- `0 <= threshold <= 10000`
- `-1000000 <= k <= 1000000`

## Solution

```go
func CountWindows(nums []int, k, threshold int) int {
	if k <= 0 || k > len(nums) {
		return 0
	}
	target := k * threshold
	sum := 0
	for i := 0; i < k; i++ {
		sum += nums[i]
	}
	count := 0
	if sum >= target {
		count++
	}
	for i := k; i < len(nums); i++ {
		sum += nums[i] - nums[i-k]
		if sum >= target {
			count++
		}
	}
	return count
}
```

**Key idea:** Multiply threshold by k to avoid floating point, then slide the window. O(n) time, O(1) space.
