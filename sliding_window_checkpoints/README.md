# Sliding Window Checkpoints

Eight problems ordered from easiest to hardest. Each folder has the problem (`README.md`), a visible test file with the examples, and a hidden test file with corner cases, seeded property tests, a performance audit and a fuzz test.

| Level | Problem | Function | Technique | Focus |
|---|---|---|---|---|
| **1** | [Max Window Sum](./maxwindowsum/README.md) | `func MaxWindowSum(nums []int, k int) int` | Fixed window, running sum | Add the entering element, drop the leaving one |
| **2** | [Count Windows](./countwindows/README.md) | `func CountWindows(nums []int, k, threshold int) int` | Fixed window, running sum | Compare sums, not averages |
| **3** | [Min Subarray Length](./minsubarraylen/README.md) | `func MinSubArrayLen(target int, nums []int) int` | Variable window, shrink while valid | Positive numbers make the window monotonic |
| **4** | [Longest Unique Substring](./longestuniquesubstring/README.md) | `func LengthOfLongestSubstring(s string) int` | Variable window, last-seen index | Jump the left edge past the repeated character; never move it back |
| **5** | [Longest Ones](./longestones/README.md) | `func LongestOnes(nums []int, k int) int` | Variable window, budget of flips | Shrink only while the zero count exceeds k |
| **6** | [Longest Substring With K Distinct](./longestkdistinct/README.md) | `func LongestKDistinct(s string, k int) int` | Variable window, frequency counts | Track how many distinct characters are inside the window |
| **7** | [Minimum Window Substring](./minwindow/README.md) | `func MinWindow(s, t string) string` | Variable window, need/have counts | Expand until valid, then shrink as far as possible |
| **8** | [Sliding Window Maximum](./maxslidingwindow/README.md) | `func MaxSlidingWindow(nums []int, k int) []int` | Fixed window, monotonic deque | Keep candidate indexes in decreasing order of value |
