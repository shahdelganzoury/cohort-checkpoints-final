## Two Sum

### Instructions

Return the zero-based indices of two distinct elements whose sum equals `target`. Each input has exactly one valid pair. Either index order is accepted. `2 <= len(nums) <= 10000`, and each element and target is in `[-1000000000, 1000000000]`. Use expected O(n) time and at most O(n) extra space. Pair-by-pair quadratic search fails the performance test. Source: [LeetCode 1](https://leetcode.com/problems/two-sum/).

Submit the function in a Go file using `package main`.

### Expected function

```go
func TwoSum(nums []int, target int) []int
```

### Example

`TwoSum([]int{8, 1, 6, 4}, 10)` can return `[]int{2, 3}` or `[]int{3, 2}`.
