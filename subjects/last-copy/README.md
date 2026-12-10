## Last Copy

### Instructions

Return an independent copy of the last `n` elements. If `n <= 0`, return an empty result. If `n` exceeds the length, copy the entire input. Nil and empty results both count as empty. Preserve the input. Copy only the elements needed for the result.

Submit the function in a Go file using `package main`.

### Expected function

```go
func LastCopy(values []int, n int) []int
```

### Example

`LastCopy([]int{1, 2, 3, 4}, 2)` returns `[]int{3, 4}`.
