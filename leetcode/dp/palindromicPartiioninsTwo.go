/*
*

  - 132. Palindrome Partitioning II

  - Given a string s, partition s such that every substring of the partition is a palindrome.

  - Return the minimum cuts needed for a palindrome partitioning of s.
    *

    Example 1:

Input: s = "aab"
Output: 1
Explanation: The palindrome partitioning ["aa","b"] could be produced using 1 cut.
Example 2:

Input: s = "a"
Output: 0
Example 3:

Input: s = "ab"
Output: 1

Constraints:

1 <= s.length <= 2000
s consists of lowercase English letters only.
*/
package dp

// { Iterative solution
// Time: O(n^2), space : O(n)
func minCutDPI(s string) int {
    n := len(s)
    // cutsDp[i] represents the minimum cuts needed for prefix s[0...i]
    cutsDp := make([]int, n)
    for i := range n {
        cutsDp[i] = i
    }

    var findMinCuts func(startIdx, endIdx int)
    findMinCuts = func(startIdx, endIdx int) {
        for start, end := startIdx, endIdx; 
            start >= 0 && end < n && s[start] == s[end]; start, end = start-1, end+1 {
            var minCutsAtEndIdx int
            if start == 0 {
                minCutsAtEndIdx = 0
            } else {
               minCutsAtEndIdx = cutsDp[start - 1] + 1 
            }
            cutsDp[end] = min(cutsDp[end], minCutsAtEndIdx)
        }
    }

    for mid := 0; mid < n; mid++ {
        findMinCuts(mid, mid) // Odd-length palindromes
        findMinCuts(mid, mid + 1) //Even-length palindromes
    }
    return cutsDp[n - 1]
}
// }

// { Recusive memoization solution
// Time: O(n^2)
func minCutDPR(s string) int {
    n := len(s)
    // 1. Precompute palindromes interatively in O(n^2)
    isPal := make([][]bool, n)
    for i := range n {
        isPal[i] = make([]bool, n)
    }
    buildPalindrome(s, isPal)
    // 2. Initialize memoization with -1
	// memo[i] represents the minimum number of cuts needed to partition 
	// the suffix substring s[i...n-1] (from index i all the way to the end of the string) into palindromes.
    memo := make([]int, n)
    for i := range memo {
        memo[i] = -1
    }

    var minCutHelper func(start, end int) int
    minCutHelper = func(start, end int) int {
        if start == end || isPal[start][end] {
            return 0
        }
        if memo[start] != -1 {
            return memo[start]
        }
        minCuts := end - start
        for currEnd := start; currEnd <= end; currEnd++ {
            if isPal[start][currEnd] {
                minCuts = min(minCuts, 1 + minCutHelper(currEnd + 1, end))
            }
        }
        memo[start] = minCuts
        return minCuts
    }
    return minCutHelper(0, n - 1)
}

func buildPalindrome(s string, isPal [][]bool) {
    n := len(isPal)
    for end := 0; end < n; end++ {
        for start := 0; start <= end; start++ {
            if s[start] == s[end] && 
               (end - start <= 2 || isPal[start + 1][end - 1]) {
                isPal[start][end] = true
            }
        }
    }
}
// }