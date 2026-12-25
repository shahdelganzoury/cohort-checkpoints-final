# Level 2: Network Traffic Peak

**Difficulty:** Easy  
**Focus:** Return the maximum average as float64

## Problem

Given an integer slice `traffic` representing network traffic at consecutive time intervals, and an integer `k`, return the maximum average of any `k` consecutive intervals as a `float64`.

If `k <= 0` or `k` is larger than `len(traffic)`, there is no window: return `0.0`.

The values can be negative, so the answer can be negative.

## Function

```go
func NetworkTrafficPeak(traffic []int, k int) float64
```

## Examples

- `traffic = [1,12,-5,-6,50,3]`, `k = 4` returns `12.75` (window `[12,-5,-6,50]` has sum 51)
- `traffic = [5]`, `k = 1` returns `5.0`
- `traffic = [-1,-2,-3]`, `k = 2` returns `-1.5` (window `[-1,-2]`)
- `traffic = [1,2,3]`, `k = 5` returns `0.0` (k is larger than the slice)

## Constraints

- `0 <= len(traffic) <= 1000000`
- `-10000 <= traffic[i] <= 10000`
- `-1000000 <= k <= 1000000`

## Solution

```go
func NetworkTrafficPeak(traffic []int, k int) float64 {
	if k <= 0 || k > len(traffic) {
		return 0.0
	}
	sum := 0
	for i := 0; i < k; i++ {
		sum += traffic[i]
	}
	best := sum
	for i := k; i < len(traffic); i++ {
		sum += traffic[i] - traffic[i-k]
		if sum > best {
			best = sum
		}
	}
	return float64(best) / float64(k)
}
```

**Key idea:** Use sliding window to find the maximum sum, then convert to average at the end. O(n) time, O(1) space.
