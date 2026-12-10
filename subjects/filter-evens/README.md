## filterevens

### Instructions

Write a function that takes a slice of `int` and returns the even values, in the same order, as a new slice.

- Include `0`, negative even values, and duplicates.
- Do not change the input slice.
- The result must use its own storage.
- A `nil` result and an empty result both count as empty.
- Use `O(n)` time.

### Expected function

```go
func FilterEvens(values []int) []int {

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
	fmt.Println(piscine.FilterEvens([]int{-2, 3, 0, 4, 4}))
	fmt.Println(piscine.FilterEvens([]int{1, -3, 5}))
	fmt.Println(piscine.FilterEvens(nil))
}
```

And its output:

```console
$ go run . | cat -e
[-2 0 4 4]$
[]$
[]$
$
```
