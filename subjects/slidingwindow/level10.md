# Level 10: Queries with Fixed Length

**Difficulty:** Hard  
**Focus:** Minimum of window maximums for multiple query lengths

## Problem

Given an integer slice `a` and a list of queries, answer each query `d` by finding the minimum of the maximum values across all windows of `d` consecutive elements.

For each query `d`:
1. Consider every window of `d` consecutive elements in `a`.
2. Find the maximum element in each window.
3. Return the minimum of those maxima.

## Function

```go
func FixedLength(a []int, queries []int) []int
```

## Examples

- `a = [2,3,4,5,6]`, `queries = [2,3]` returns `[3,4]`
  - `d=2`: windows `[2,3],[3,4],[4,5],[5,6]` have maxima `3,4,5,6`. Minimum is `3`.
  - `d=3`: windows `[2,3,4],[3,4,5],[4,5,6]` have maxima `4,5,6`. Minimum is `4`.
- `a = [5,5,5]`, `queries = [1,3]` returns `[5,5]`
- `a = [33,11,44,11,55]`, `queries = [1,2,3,4,5]` returns `[11,33,44,44,55]`

## Constraints

- `1 <= len(a) <= 100000`
- `0 <= a[i] < 1000000`
- `1 <= len(queries) <= 100`
- `1 <= d <= len(a)` for each query `d`

## Solution

```go
func FixedLength(a []int, queries []int) []int {
	res := make([]int, 0, len(queries))
	for _, d := range queries {
		dq := make([]int, 0, len(a)) // indexes; values decreasing
		best := -1
		for i, x := range a {
			// Remove smaller values from the back
			for len(dq) > 0 && a[dq[len(dq)-1]] <= x {
				dq = dq[:len(dq)-1]
			}
			dq = append(dq, i)
			// Remove indexes outside the window
			if dq[0] <= i-d {
				dq = dq[1:]
			}
			// Window is full at index d-1 and beyond
			if i >= d-1 {
				m := a[dq[0]]
				if best == -1 || m < best {
					best = m
				}
			}
		}
		res = append(res, best)
	}
	return res
}
```

**Key idea:** For each query, use a monotonic deque to find the sliding window maximum in O(n). Track the minimum of all those maxima. Total time is O(n * q).
