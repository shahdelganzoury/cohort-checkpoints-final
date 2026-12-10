## lastcopy

### Instructions

Write a function that takes a slice of `int` and an `int` `n`, and returns an independent copy of the last `n` elements.

- If `n` is less than or equal to `0`, the function returns an empty result.
- If `n` is greater than the length, the function copies the whole input.
- A `nil` result and an empty result both count as empty.
- Do not change the input slice.
- Copy only the elements that belong in the result.

### Expected function

```go
func LastCopy(values []int, n int) []int {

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
	fmt.Println(piscine.LastCopy([]int{1, 2, 3, 4}, 2))
	fmt.Println(piscine.LastCopy([]int{7}, -1))
	fmt.Println(piscine.LastCopy([]int{6, 8}, 99))
	fmt.Println(piscine.LastCopy(nil, 3))
}
```

And its output:

```console
$ go run . | cat -e
[3 4]$
[]$
[6 8]$
[]$
$
```
