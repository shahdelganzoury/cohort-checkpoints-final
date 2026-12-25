## maxwindowsum

### Instructions

Given an integer slice `nums` and an integer `k`, return the largest sum of any `k` consecutive elements.

If `k <= 0` or `k` is larger than `len(nums)`, there is no window: return `0`.

The values can be negative, so the answer can be negative.

Example 1:

```
Input: nums = [2,1,5,1,3,2], k = 3
Output: 9
Explanation: The window [5,1,3] has the largest sum.
```

Example 2:

```
Input: nums = [-3,-1,-2], k = 2
Output: -3
Explanation: The windows are [-3,-1] = -4 and [-1,-2] = -3.
```

Example 3:

```
Input: nums = [4], k = 5
Output: 0
Explanation: k is larger than the slice, so there is no window.
```

Constraints:

* `0 <= len(nums) <= 1000000`
* `-10000 <= nums[i] <= 10000`
* `-1000000 <= k <= 1000000`
* Follow up: `O(n)` time and `O(1)` extra memory. Slide the window instead of adding `k` elements again for every position.

### Expected function

```go
func MaxWindowSum(nums []int, k int) int {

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
	fmt.Println(MaxWindowSum([]int{2, 1, 5, 1, 3, 2}, 3))
	fmt.Println(MaxWindowSum([]int{-3, -1, -2}, 2))
	fmt.Println(MaxWindowSum([]int{4}, 5))
	fmt.Println(MaxWindowSum([]int{7, 7, 7}, 3))
	fmt.Println(MaxWindowSum([]int{1, 2, 3}, 1))
	fmt.Println(MaxWindowSum(nil, 1))
	fmt.Println(MaxWindowSum([]int{1, 2}, 0))
}
```

And its output:

```console
$ go run . | cat -e
9$
-3$
0$
21$
3$
0$
0$
```
