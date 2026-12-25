## querieswithfixedlength

### Instructions

Given an integer slice `a` and a list of queries, answer each query `d` by finding the minimum of the maximum values across all windows of `d` consecutive elements.

For each query `d`:
1. Consider every window of `d` consecutive elements in `a`.
2. Find the maximum element in each window.
3. Return the minimum of those maxima.

This is a classic sliding window maximum problem combined with finding the minimum across all window maxima.

Example 1:

```
Input: a = [2,3,4,5,6], queries = [2,3]
Output: [3,4]
Explanation:
  d=2: windows are [2,3],[3,4],[4,5],[5,6] with maxima 3,4,5,6. Minimum is 3.
  d=3: windows are [2,3,4],[3,4,5],[4,5,6] with maxima 4,5,6. Minimum is 4.
```

Example 2:

```
Input: a = [5,5,5], queries = [1,3]
Output: [5,5]
Explanation:
  d=1: windows are [5],[5],[5] with maxima 5,5,5. Minimum is 5.
  d=3: window is [5,5,5] with maximum 5. Minimum is 5.
```

Example 3:

```
Input: a = [33,11,44,11,55], queries = [1,2,3,4,5]
Output: [11,33,44,44,55]
Explanation:
  d=1: windows are [33],[11],[44],[11],[55]. Minimum of maxima is 11.
  d=2: windows are [33,11],[11,44],[44,11],[11,55]. Maxima are 33,44,44,55. Minimum is 33.
  d=3: windows are [33,11,44],[11,44,11],[44,11,55]. Maxima are 44,44,55. Minimum is 44.
  d=4: windows are [33,11,44,11],[11,44,11,55]. Maxima are 44,55. Minimum is 44.
  d=5: window is [33,11,44,11,55]. Maximum is 55. Minimum is 55.
```

Constraints:

* `1 <= len(a) <= 100000`
* `0 <= a[i] < 1000000`
* `1 <= len(queries) <= 100`
* `1 <= d <= len(a)` for each query `d`
* Follow up: `O(n)` time per query using a monotonic deque for sliding window maximum.

### Expected function

```go
func FixedLength(a []int, queries []int) []int {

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
	fmt.Println(FixedLength([]int{2, 3, 4, 5, 6}, []int{2, 3}))
	fmt.Println(FixedLength([]int{5, 5, 5}, []int{1, 3}))
	fmt.Println(FixedLength([]int{33, 11, 44, 11, 55}, []int{1, 2, 3, 4, 5}))
}
```

And its output:

```console
$ go run . | cat -e
[3 4]$
[5 5]$
[11 33 44 44 55]$
```
