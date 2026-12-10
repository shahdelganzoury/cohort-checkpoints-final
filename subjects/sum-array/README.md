## sumarray

### Instructions

Write a function that takes a slice of `int` and returns the sum of its elements as an `int`.

- An empty slice or a `nil` slice returns `0`.
- Use `O(n)` time and `O(1)` auxiliary space.

### Expected function

```go
func SumArray(values []int) int {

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
	fmt.Println(piscine.SumArray([]int{4, -2, 7}))
	fmt.Println(piscine.SumArray(nil))
	fmt.Println(piscine.SumArray([]int{-9, -8, 0}))
}
```

And its output:

```console
$ go run . | cat -e
9$
0$
-17$
$
```
