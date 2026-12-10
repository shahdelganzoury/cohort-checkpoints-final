## Equal Counts

### Instructions

Return true if both maps contain the same keys and counts. A missing key differs from a present key whose count is zero. Nil and empty maps are equal. Preserve both inputs. Use expected O(n) time and O(1) extra space, where n is the larger map size.

Submit the function in a Go file using `package main`.

### Expected function

```go
func EqualCounts(a, b map[string]int) bool
```

### Example

`EqualCounts(map[string]int{"x": 0}, map[string]int{"y": 0})` returns `false`.
