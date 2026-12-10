## countvalues

### Instructions

Write a function that takes a slice of `int` and returns a `map[int]int` from each distinct value to the number of times it appears.

- Include negative numbers and `0`.
- Do not change the input slice.
- A `nil` slice and an empty slice both count as empty.
- Use expected `O(n)` time.

### Expected function

```go
func CountValues(values []int) map[int]int {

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
	fmt.Println(piscine.CountValues([]int{2, -1, 2, 0}))
	fmt.Println(piscine.CountValues([]int{0, 0, 0}))
	fmt.Println(piscine.CountValues(nil))
}
```

And its output:

```console
$ go run . | cat -e
map[-1:1 0:1 2:2]$
map[0:3]$
map[]$
$
```
