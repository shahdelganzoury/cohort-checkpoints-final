## countwindows

### Instructions

Given an integer slice `nums`, a window size `k` and an integer `threshold`, return how many windows of `k` consecutive elements have an **average** that is greater than or equal to `threshold`.

If `k <= 0` or `k` is larger than `len(nums)`, there are no windows: return `0`.

Hint: a window's average is at least `threshold` exactly when its **sum** is at least `k * threshold`, so you never need to divide.

Example 1:

```
Input: nums = [2,2,2,2,5,5,5,8], k = 3, threshold = 4
Output: 3
Explanation: The windows [2,5,5], [5,5,5] and [5,5,8] have averages 4, 5 and 6.
```

Example 2:

```
Input: nums = [11,13,17,23,29,31,7,5,2,3], k = 3, threshold = 5
Output: 6
Explanation: The averages of the 8 windows are 13.67, 17.67, 23, 27.67, 22.33, 14.33, 4.67 and 3.33. Six of them are at least 5.
```

Example 3:

```
Input: nums = [1,2], k = 3, threshold = 1
Output: 0
Explanation: k is larger than the slice, so there are no windows.
```

Constraints:

* `0 <= len(nums) <= 1000000`
* `1 <= nums[i] <= 10000`
* `0 <= threshold <= 10000`
* `-1000000 <= k <= 1000000`
* Follow up: `O(n)` time and `O(1)` extra memory.

### Expected function

```go
func CountWindows(nums []int, k, threshold int) int {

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
	fmt.Println(CountWindows([]int{2, 2, 2, 2, 5, 5, 5, 8}, 3, 4))
	fmt.Println(CountWindows([]int{11, 13, 17, 23, 29, 31, 7, 5, 2, 3}, 3, 5))
	fmt.Println(CountWindows([]int{1, 2}, 3, 1))
	fmt.Println(CountWindows([]int{1, 1, 1}, 2, 0))
	fmt.Println(CountWindows([]int{1, 5, 2}, 1, 2))
	fmt.Println(CountWindows([]int{3, 3, 3}, 3, 4))
}
```

And its output:

```console
$ go run . | cat -e
3$
6$
0$
2$
2$
0$
```
