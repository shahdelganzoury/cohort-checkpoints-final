# Level 6: Longest Ones

**Difficulty:** Medium  
**Focus:** Shrink only while the zero count exceeds k

## Problem

Given a binary slice `nums` (every value is `0` or `1`) and an integer `k`, return the length of the longest contiguous subarray that contains only `1`s if you may flip at most `k` zeros to `1`.

The flips are imaginary: do not modify `nums`.

## Function

```go
func LongestOnes(nums []int, k int) int
```

## Examples

- `nums = [1,1,1,0,0,0,1,1,1,1,0]`, `k = 2` returns `6` (flip two zeros in `[0,1,1,1,1,0]`)
- `nums = [0,0,1,1,0,0,1,1,1,0,1,1,0,0,0,1,1,1,1]`, `k = 3` returns `10`
- `nums = [0,0,0]`, `k = 0` returns `0` (no flips allowed, no 1s)
- `nums = [1,1,1]`, `k = 0` returns `3`

## Constraints

- `0 <= len(nums) <= 1000000`
- `nums[i]` is `0` or `1`
- `0 <= k <= 1000000`

## Solution

```go
func LongestOnes(nums []int, k int) int {
	left, zeros, best := 0, 0, 0
	for right := 0; right < len(nums); right++ {
		if nums[right] == 0 {
			zeros++
		}
		for zeros > k {
			if nums[left] == 0 {
				zeros--
			}
			left++
		}
		if right-left+1 > best {
			best = right - left + 1
		}
	}
	return best
}
```

**Key idea:** Count zeros in the current window. When zeros exceed k, shrink from the left until the count is within budget. O(n) time, O(1) space.
