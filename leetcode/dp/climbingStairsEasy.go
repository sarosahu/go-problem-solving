/*
 * Leetcode 70. Climbing Stairs
 * 
You are climbing a staircase. It takes n steps to reach the top.

Each time you can either climb 1 or 2 steps. In how many distinct ways can you climb to the top?

 

Example 1:

Input: n = 2
Output: 2
Explanation: There are two ways to climb to the top.
1. 1 step + 1 step
2. 2 steps
Example 2:

Input: n = 3
Output: 3
Explanation: There are three ways to climb to the top.
1. 1 step + 1 step + 1 step
2. 1 step + 2 steps
3. 2 steps + 1 step
 

Constraints:

1 <= n <= 45
 */
package dp

func climbStairs(n int) int {
    //return climbStairsR(n)
    //return climbStairsMemo(n)
    //return climbStairsI(n)
    return climbStairsII(n)
}

// This results into TLE
func climbStairsR(n int) int {
    if n == 0 || n == 1 {
        return 1
    }
    return climbStairsR(n - 1) + climbStairsR(n - 2)
}

// Memoization method -->
func climbStairsMemo(n int) int {
    res := make([]int, n + 1)
    res[0] = 1
    res[1] = 1
    if n == 0 || n == 1 {
        return res[n]
    }
    return climbStairsMemoR(n, res)
    //return res[n]
}

func climbStairsMemoR(n int, res []int) int {
    if res[n] != 0 {
        return res[n]
    }
    res[n] = climbStairsMemoR(n - 1, res) + climbStairsMemoR(n - 2, res)
    return res[n]
}
// <-- Memoization method

// Iteration method -->
func climbStairsI(n int) int {
    if n == 0 || n == 1 {
        return 1
    }
    res := make([]int, n + 1)
    res[0] = 1
    res[1] = 1
    //res := make([]int, n + 1)

    for i := 2; i <= n; i++ {
        res[i] = res[i - 1] + res[i - 2]
    }
    return res[n]
}
// <-- Iteration method

// More efficient one -->
func climbStairsII(n int) int {
    if n == 0 || n == 1 {
        return 1
    }
    var prev1, prev2 int = 1, 1
    for i := 2; i <= n; i++ {
        curr := prev1 + prev2
        prev2 = prev1
        prev1 = curr
    }
    return prev1
}
// <-- More efficient one