## networktrafficpeak

### Instructions

Given an integer slice `traffic` representing network traffic at consecutive time intervals, and an integer `k`, return the maximum average of any `k` consecutive intervals as a `float64`.

If `k <= 0` or `k` is larger than `len(traffic)`, there is no window: return `0.0`.

The values can be negative, so the answer can be negative.

Example 1:

```
Input: traffic = [1,12,-5,-6,50,3], k = 4
Output: 12.75
Explanation: The window [12,-5,-6,50] has sum 51, average 12.75.
```

Example 2:

```
Input: traffic = [5], k = 1
Output: 5.0
Explanation: The only window is [5].
```

Example 3:

```
Input: traffic = [-1,-2,-3], k = 2
Output: -1.5
Explanation: The windows are [-1,-2] = -1.5 and [-2,-3] = -2.5. Maximum is -1.5.
```

Example 4:

```
Input: traffic = [1,2,3], k = 5
Output: 0.0
Explanation: k is larger than the slice, so there is no window.
```

Constraints:

* `0 <= len(traffic) <= 1000000`
* `-10000 <= traffic[i] <= 10000`
* `-1000000 <= k <= 1000000`
* Follow up: `O(n)` time and `O(1)` extra memory.

### Expected function

```go
func NetworkTrafficPeak(traffic []int, k int) float64 {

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
	fmt.Println(NetworkTrafficPeak([]int{1, 12, -5, -6, 50, 3}, 4))
	fmt.Println(NetworkTrafficPeak([]int{5}, 1))
	fmt.Println(NetworkTrafficPeak([]int{-1, -2, -3}, 2))
	fmt.Println(NetworkTrafficPeak([]int{1, 2, 3}, 5))
	fmt.Println(NetworkTrafficPeak(nil, 1))
	fmt.Println(NetworkTrafficPeak([]int{1, 2}, 0))
}
```

And its output:

```console
$ go run . | cat -e
12.75$
5$
-1.5$
0$
0$
0$
```
