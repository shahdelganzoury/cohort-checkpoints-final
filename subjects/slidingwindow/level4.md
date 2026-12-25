# Level 4: Min Subarray Length

**Difficulty:** Medium  
**Focus:** Positive numbers make the window monotonic

## Problem

Given a positive integer `target` and a slice `nums` of positive integers, return the minimal length of a contiguous subarray whose sum is greater than or equal to `target`.

If there is no such subarray, return `0`.

## Function

```go
func MinSubArrayLen(target int, nums []int) int
```

## Examples

- `target = 7`, `nums = [2,3,1,2,4,3]` returns `2` (subarray `[4,3]`)
- `target = 4`, `nums = [1,4,4]` returns `1` (single element `[4]`)
- `target = 11`, `nums = [1,1,1,1,1,1,1,1]` returns `0` (sum is only 8)
- `target = 15`, `nums = [1,2,3,4,5]` returns `5` (whole array)

## Constraints

- `1 <= target <= 1000000000`
- `0 <= len(nums) <= 100000`
- `1 <= nums[i] <= 10000`

## Solution

```go
func MinSubArrayLen(target int, nums []int) int {
	left, sum, best := 0, 0, 0
	for right := 0; right < len(nums); right++ {
		sum += nums[right]
		for sum >= target {
			length := right - left + 1
			if best == 0 || length < best {
				best = length
			}
			sum -= nums[left]
			left++
		}
	}
	return best
}
```

**Key idea:** Expand the right edge until the sum reaches the target, then shrink the left edge as much as possible. Because all numbers are positive, shrinking always reduces the sum. O(n) time, O(1) space.
