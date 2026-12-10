## twosum

### Instructions

Write a function that takes a slice of `int` and a `target`, and returns the zero-based indexes of two different elements whose sum equals `target`.

- Each input has exactly one valid pair.
- Either index order is accepted.
- `2 <= len(nums) <= 10000`.
- Each element and the target are in the range `-1000000000` to `1000000000`.
- Use expected `O(n)` time and at most `O(n)` extra space.

### Expected function

```go
func TwoSum(nums []int, target int) []int {

}
```

### Usage

Here is a possible program to test your function:

```go
package main

import (
	"fmt"
	"piscine"
)

func main() {
	fmt.Println(piscine.TwoSum([]int{8, 1, 6, 4}, 10))
	fmt.Println(piscine.TwoSum([]int{3, 3}, 6))
}
```

And its output:

```console
$ go run . | cat -e
[2 3]$
[0 1]$
$
```
