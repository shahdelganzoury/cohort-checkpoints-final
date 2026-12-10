## Stable Unique

### Instructions

Return each distinct string once, in first-occurrence order. Strings are case sensitive and the empty string is a valid value. Preserve the input and give the output its own storage. Nil or empty input may produce nil or an empty slice. Use expected O(n) time in the number of strings, apart from the cost of hashing them.

Submit the function in a Go file using `package main`.

### Expected function

```go
func StableUnique(values []string) []string
```

### Example

`StableUnique([]string{"go", "", "go", "Go"})` returns `[]string{"go", "", "Go"}`.
