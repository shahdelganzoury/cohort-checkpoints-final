## Count Values

### Instructions

Return a map from each distinct integer to its count. Include negatives and zero. Preserve the input. Nil and empty maps both count as empty. Use expected O(n) time.

Submit the function in a Go file using `package main`.

### Expected function

```go
func CountValues(values []int) map[int]int
```

### Example

`CountValues([]int{2, -1, 2, 0})` returns `map[int]int{2: 2, -1: 1, 0: 1}`.
