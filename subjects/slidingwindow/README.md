# Sliding Window Checkpoints

Ten sliding window problems ordered from easiest to hardest. Each level has its own file with the problem, function signature, examples, constraints and a Go solution.

## Levels

| Level | Problem | Function | Technique | Focus |
|---|---|---|---|---|
| **1** | [Max Window Sum](./level1.md) | `func MaxWindowSum(nums []int, k int) int` | Fixed window, running sum | Add the entering element, drop the leaving one |
| **2** | [Network Traffic Peak](./level2.md) | `func NetworkTrafficPeak(traffic []int, k int) float64` | Fixed window, running sum | Return the maximum average as float64 |
| **3** | [Count Windows](./level3.md) | `func CountWindows(nums []int, k, threshold int) int` | Fixed window, running sum | Compare sums, not averages |
| **4** | [Min Subarray Length](./level4.md) | `func MinSubArrayLen(target int, nums []int) int` | Variable window, shrink while valid | Positive numbers make the window monotonic |
| **5** | [Longest Unique Substring](./level5.md) | `func LengthOfLongestSubstring(s string) int` | Variable window, last-seen index | Jump the left edge past the repeated character; never move it back |
| **6** | [Longest Ones](./level6.md) | `func LongestOnes(nums []int, k int) int` | Variable window, budget of flips | Shrink only while the zero count exceeds k |
| **7** | [Longest Substring With K Distinct](./level7.md) | `func LongestKDistinct(s string, k int) int` | Variable window, frequency counts | Track how many distinct characters are inside the window |
| **8** | [Minimum Window Substring](./level8.md) | `func MinWindow(s, t string) string` | Variable window, need/have counts | Expand until valid, then shrink as far as possible |
| **9** | [Sliding Window Maximum](./level9.md) | `func MaxSlidingWindow(nums []int, k int) []int` | Fixed window, monotonic deque | Keep candidate indexes in decreasing order of value |
| **10** | [Queries with Fixed Length](./level10.md) | `func FixedLength(a []int, queries []int) []int` | Fixed window + monotonic deque | Minimum of window maximums for multiple query lengths |
