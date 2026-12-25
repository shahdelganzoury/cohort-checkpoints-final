## maxslidingwindow

### Instructions

Given an integer slice `nums` and a window size `k`, return the **maximum of every window** of `k` consecutive elements, from left to right.

The result has `len(nums)-k+1` values. If `k <= 0` or `k` is larger than `len(nums)`, there are no windows: return `nil`.

Example 1:

```
Input: nums = [1,3,-1,-3,5,3,6,7], k = 3
Output: [3,3,5,5,6,7]
Explanation:
Window                Max
[1  3  -1] -3  5  3  6  7     3
 1 [3  -1  -3] 5  3  6  7     3
 1  3 [-1  -3  5] 3  6  7     5
 1  3  -1 [-3  5  3] 6  7     5
 1  3  -1  -3 [5  3  6] 7     6
 1  3  -1  -3  5 [3  6  7]    7
```

Example 2:

```
Input: nums = [1], k = 1
Output: [1]
```

Example 3:

```
Input: nums = [9,11], k = 2
Output: [11]
Explanation: There is a single window.
```

Constraints:

* `0 <= len(nums) <= 100000`
* `-10000 <= nums[i] <= 10000`
* `-100000 <= k <= 100000`
* Follow up: `O(n)` time. Do not scan all `k` elements for every window: keep a deque of indexes whose values are in decreasing order, drop indexes that left the window from the front and smaller values from the back.

### Expected function

```go
func MaxSlidingWindow(nums []int, k int) []int {

}
```

### Usage

Here is a possible program to test your function:

```go
package main

import (
	"fmt"
)

func main() {
	fmt.Println(MaxSlidingWindow([]int{1, 3, -1, -3, 5, 3, 6, 7}, 3))
	fmt.Println(MaxSlidingWindow([]int{1}, 1))
	fmt.Println(MaxSlidingWindow([]int{9, 11}, 2))
	fmt.Println(MaxSlidingWindow([]int{4, 3, 2, 1}, 2))
	fmt.Println(MaxSlidingWindow([]int{1, 2}, 3) == nil)
	fmt.Println(MaxSlidingWindow([]int{1, 2}, 0) == nil)
}
```

And its output:

```console
$ go run . | cat -e
[3 3 5 5 6 7]$
[1]$
[11]$
[4 3 2]$
true$
true$
```
