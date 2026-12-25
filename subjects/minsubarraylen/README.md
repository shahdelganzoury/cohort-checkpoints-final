## minsubarraylen

### Instructions

Given a positive integer `target` and a slice `nums` of positive integers, return the **minimal length** of a contiguous subarray whose sum is greater than or equal to `target`.

If there is no such subarray, return `0`.

Example 1:

```
Input: target = 7, nums = [2,3,1,2,4,3]
Output: 2
Explanation: The subarray [4,3] has the sum 7 and is the shortest one.
```

Example 2:

```
Input: target = 4, nums = [1,4,4]
Output: 1
Explanation: The single element [4] is enough.
```

Example 3:

```
Input: target = 11, nums = [1,1,1,1,1,1,1,1]
Output: 0
Explanation: The whole slice only adds up to 8.
```

Constraints:

* `1 <= target <= 1000000000`
* `0 <= len(nums) <= 100000`
* `1 <= nums[i] <= 10000`
* Follow up: `O(n)` time and `O(1)` extra memory. Because every number is positive, the sum only grows when the window grows and only shrinks when it shrinks.

### Expected function

```go
func MinSubArrayLen(target int, nums []int) int {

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
	fmt.Println(MinSubArrayLen(7, []int{2, 3, 1, 2, 4, 3}))
	fmt.Println(MinSubArrayLen(4, []int{1, 4, 4}))
	fmt.Println(MinSubArrayLen(11, []int{1, 1, 1, 1, 1, 1, 1, 1}))
	fmt.Println(MinSubArrayLen(15, []int{1, 2, 3, 4, 5}))
	fmt.Println(MinSubArrayLen(3, nil))
}
```

And its output:

```console
$ go run . | cat -e
2$
1$
0$
5$
0$
```
