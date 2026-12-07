/*
  - 746. Min Cost Climbing Stairs

    You are given an integer array cost where cost[i] is the cost of ith step on a staircase.

Once you pay the cost, you can either climb one or two steps.
You can either start from the step with index 0, or the step with index 1.
Return the minimum cost to reach the top of the staircase, which is the
position just past the last step (index cost.length).
*/
package dp

func minCostClimbingStairs(cost []int) int {
    //return minCostR(cost, len(cost))
    //minCostMap := make(map[int]int)
    //return minCostR2(cost, len(cost), minCostMap)
    //return minCostI(cost)
    return minCostI2(cost)
}

// This results into TLE
func minCostR(cost []int) int {
	return minCostRR(cost, len(cost))
}
func minCostRR(cost []int, n int) int {
    //n := len(cost)
    if n == 0 || n == 1 {
        return 0
    }
    
    return min(minCostRR(cost, n - 1) + cost[n - 1], 
            minCostRR(cost, n - 2) + cost[n - 2])
}

// Same recursion as above, but using memoization(map)
func minCostR2(cost []int) int {
	minCostMap := make(map[int]int)
	return minCostRR2(cost, len(cost), minCostMap)
}
func minCostRR2(cost []int, n int, minCostMap map[int]int) int {
    //n := len(cost)
    if n == 0 || n == 1 {
        return 0
    }
    val, ok := minCostMap[n]
    if ok {
        return val
    }
    
    minCostMap[n] = min(minCostRR2(cost, n - 1, minCostMap) + cost[n - 1], 
            minCostRR2(cost, n - 2, minCostMap) + cost[n - 2])

    return minCostMap[n]
}

// Iterative method
func minCostI(cost []int) int {
    n := len(cost)
	if n < 2 {
		return 0
	}
    res := make([]int, n + 1)
    res[0], res[1] = 0, 0
    for i := 2; i <= n; i++ {
        res[i] = min(res[i - 2] + cost[i - 2], res[i - 1] + cost[i - 1])
    }
    return res[n]
}

// Iterative and space efficient
func minCostI2(cost []int) int {
    n := len(cost)
    if n < 2 {
        return 0
    }
    prev1, prev2 := 0, 0
    for i := 2; i <= n; i++ {
        curr := min(prev1 + cost[i - 1], prev2 + cost[i - 2])
        prev2 = prev1
        prev1 = curr
    }
    return prev1
}
