## longestones

### Instructions

Given a binary slice `nums` (every value is `0` or `1`) and an integer `k`, return the length of the longest contiguous subarray that contains only `1`s **if you may flip at most `k` zeros to `1`**.

The flips are imaginary: do not modify `nums`.

Example 1:

```
Input: nums = [1,1,1,0,0,0,1,1,1,1,0], k = 2
Output: 6
Explanation: Flip the two zeros in the window [0,1,1,1,1,0] (indexes 5 to 10) to get six 1s in a row.
```

Example 2:

```
Input: nums = [0,0,1,1,0,0,1,1,1,0,1,1,0,0,0,1,1,1,1], k = 3
Output: 10
Explanation: The window from index 2 to index 11 is [1,1,0,0,1,1,1,0,1,1]. It holds exactly 3 zeros, which can all be flipped to get ten 1s in a row.
```

Example 3:

```
Input: nums = [0,0,0], k = 0
Output: 0
Explanation: No flips are allowed and there is no 1.
```

Constraints:

* `0 <= len(nums) <= 1000000`
* `nums[i]` is `0` or `1`
* `0 <= k <= 1000000`
* Follow up: `O(n)` time and `O(1)` extra memory. The window never needs to move backwards.

### Expected function

```go
func LongestOnes(nums []int, k int) int {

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
	fmt.Println(LongestOnes([]int{1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 0}, 2))
	fmt.Println(LongestOnes([]int{0, 0, 1, 1, 0, 0, 1, 1, 1, 0, 1, 1, 0, 0, 0, 1, 1, 1, 1}, 3))
	fmt.Println(LongestOnes([]int{0, 0, 0}, 0))
	fmt.Println(LongestOnes([]int{1, 1, 1}, 0))
	fmt.Println(LongestOnes([]int{0, 0, 0}, 5))
	fmt.Println(LongestOnes(nil, 2))
}
```

And its output:

```console
$ go run . | cat -e
6$
10$
0$
3$
3$
0$
```
