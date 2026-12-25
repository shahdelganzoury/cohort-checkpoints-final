# Level 9: Sliding Window Maximum

**Difficulty:** Hard  
**Focus:** Keep candidate indexes in decreasing order of value

## Problem

Given an integer slice `nums` and a window size `k`, return the maximum of every window of `k` consecutive elements, from left to right.

The result has `len(nums)-k+1` values. If `k <= 0` or `k` is larger than `len(nums)`, there are no windows: return `nil`.

## Function

```go
func MaxSlidingWindow(nums []int, k int) []int
```

## Examples

- `nums = [1,3,-1,-3,5,3,6,7]`, `k = 3` returns `[3,3,5,5,6,7]`
- `nums = [1]`, `k = 1` returns `[1]`
- `nums = [9,11]`, `k = 2` returns `[11]`
- `nums = [4,3,2,1]`, `k = 2` returns `[4,3,2]`
- `nums = [1,2]`, `k = 3` returns `nil` (k > len(nums))

## Constraints

- `0 <= len(nums) <= 100000`
- `-10000 <= nums[i] <= 10000`
- `-100000 <= k <= 100000`

## Solution

```go
func MaxSlidingWindow(nums []int, k int) []int {
	if k <= 0 || k > len(nums) {
		return nil
	}
	var dq []int // deque of indexes; values are decreasing
	var result []int
	for i := 0; i < len(nums); i++ {
		// Remove indexes outside the window
		for len(dq) > 0 && dq[0] <= i-k {
			dq = dq[1:]
		}
		// Remove smaller values from the back
		for len(dq) > 0 && nums[dq[len(dq)-1]] <= nums[i] {
			dq = dq[:len(dq)-1]
		}
		dq = append(dq, i)
		if i >= k-1 {
			result = append(result, nums[dq[0]])
		}
	}
	return result
}
```

**Key idea:** A monotonic deque stores indexes in decreasing order of their values. The front is always the maximum of the current window. Each element enters and leaves the deque once, so total time is O(n).
