package dp

import (
	"reflect"
	"sort"
	"testing"
)

func TestLongestPalindrome(t *testing.T) {
	// Define our test cases using an anonymous struct slice
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Standard odd-length palindrome",
			input:    "babad",
			expected: "bab", // "aba" is also valid, but "bab" is found first
		},
		{
			name:     "Standard even-length palindrome",
			input:    "cbbd",
			expected: "bb",
		},
		{
			name:     "Single character string",
			input:    "a",
			expected: "a",
		},
		{
			name:     "Empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "Entire string is a palindrome",
			input:    "racecar",
			expected: "racecar",
		},
		{
			name:     "The baab edge case (Even-length skip check)",
			input:    "bbaab",
			expected: "baab",
		},
		{
			name:     "No palindromes larger than 1 char",
			input:    "abcdef",
			expected: "a", // Returns the first character as the fallback
		},
	}

	// Loop through and run each test case independently
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := LongestPalindrome(tc.input, true)
			if actual != tc.expected {
				t.Errorf("longestPalindrome(%q) = %q; want %q", tc.input, actual, tc.expected)
			}
		})
	}

	// Loop through and run each test case independently
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := LongestPalindrome(tc.input, false)
			if actual != tc.expected {
				t.Errorf("longestPalindrome(%q) = %q; want %q", tc.input, actual, tc.expected)
			}
		})
	}
}

func TestGenerateParenthesis(t *testing.T) {
	// Define table-driven test cases
	tests := []struct {
		name     string
		input    int
		expected []string
	}{
		{
			name:     "n = 1",
			input:    1,
			expected: []string{"()"},
		},
		{
			name:     "n = 2",
			input:    2,
			expected: []string{"(())", "()()"},
		},
		{
			name:     "n = 3",
			input:    3,
			expected: []string{"((()))", "(()())", "(())()", "()(())", "()()()"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Get the actual result from your function
			actual := GenerateParenthesis(tt.input)

			// Sort both slices to ensure order doesn't cause a false failure
			sort.Strings(actual)
			sort.Strings(tt.expected)

			// Deeply compare the actual slice with the expected slice
			if !reflect.DeepEqual(actual, tt.expected) {
				t.Errorf("generateParenthesis(%d) failed.\nGot:      %v\nExpected: %v", 
					tt.input, actual, tt.expected)
			}
		})
	}
}

func TestWordBreak(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		wordDict []string
		want     bool
	}{
		{
			name:     "Standard true case",
			s:        "leetcode",
			wordDict: []string{"leet", "code"},
			want:     true,
		},
		{
			name:     "Reuse dictionary words",
			s:        "applepenapple",
			wordDict: []string{"apple", "pen"},
			want:     true,
		},
		{
			name:     "Standard false case",
			s:        "catsandog",
			wordDict: []string{"cats", "dog", "sand", "and", "cat"},
			want:     false,
		},
		{
			name:     "Single character match",
			s:        "a",
			wordDict: []string{"a"},
			want:     true,
		},
		{
			name:     "Single character mismatch",
			s:        "b",
			wordDict: []string{"a"},
			want:     false,
		},
		{
			name:     "Overlapping words requiring backtracking",
			s:        "aaaaaaa",
			wordDict: []string{"aaaa", "aaa"},
			want:     true,
		},
		{
			name:     "Empty dictionary",
			s:        "abcdef",
			wordDict: []string{},
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wordBreakEPI(tt.s, tt.wordDict)
			if got != tt.want {
				t.Errorf("wordBreak() = %v, want %v for string %q", got, tt.want, tt.s)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wordBreakBFS(tt.s, tt.wordDict)
			if got != tt.want {
				t.Errorf("wordBreak() = %v, want %v for string %q", got, tt.want, tt.s)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wordBreakBottomUpDP(tt.s, tt.wordDict)
			if got != tt.want {
				t.Errorf("wordBreak() = %v, want %v for string %q", got, tt.want, tt.s)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wordBreakTrie(tt.s, tt.wordDict)
			if got != tt.want {
				t.Errorf("wordBreak() = %v, want %v for string %q", got, tt.want, tt.s)
			}
		})
	}
}

func TestWordBreakTwo(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		wordDict []string
		want     []string
	}{
		{
			name:     "Standard multiple results",
			s:        "catsanddog",
			wordDict: []string{"cat", "cats", "and", "sand", "dog"},
			want:     []string{"cat sand dog", "cats and dog"},
		},
		{
			name:     "Pineapple combinations",
			s:        "pineapplepenapple",
			wordDict: []string{"apple", "pen", "applepen", "pine", "pineapple"},
			want:     []string{"pine apple pen apple", "pine applepen apple", "pineapple pen apple"},
		},
		{
			name:     "No valid segmentation",
			s:        "catsandog",
			wordDict: []string{"cats", "dog", "sand", "and", "cat"},
			want:     []string{},
		},
		{
			name:     "Single character repetition",
			s:        "aaaaaaa",
			wordDict: []string{"a", "aa", "aaa"},
			// Will generate many valid combinations
			want: []string{
				"a a a a a a a", "a a a a a aa", "a a a a aa a", "a a a a aaa",
				"a a a aa a a", "a a a aa aa", "a a a aaa a", "a a aa a a a",
				"a a aa a aa", "a a aa aa a", "a a aa aaa", "a a aaa a a",
				"a a aaa aa", "a aa a a a a", "a aa a a aa", "a aa a aa a",
				"a aa a aaa", "a aa aa a a", "a aa aa aa", "a aa aaa a",
				"a aaa a a a", "a aaa a aa", "a aaa aa a", "a aaa aaa",
				"aa a a a a a", "aa a a a aa", "aa a a aa a", "aa a a aaa",
				"aa a aa a a", "aa a aa aa", "aa a aaa a", "aa aa a a a",
				"aa aa a aa", "aa aa aa a", "aa aa aaa", "aa aaa a a",
				"aa aaa aa", "aaa a a a a", "aaa a a aa", "aaa a aa a",
				"aaa a aaa", "aaa aa a a", "aaa aa aa", "aaa aaa a",
    		},
		},
		{
			name:     "Exact match single word",
			s:        "apple",
			wordDict: []string{"apple"},
			want:     []string{"apple"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wordBreakTwoTrie(tt.s, tt.wordDict)

			// Sort both slices to ensure order independence in validation
			sort.Strings(got)
			sort.Strings(tt.want)

			// Handle nil vs empty slice comparison gracefully
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("wordBreak() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWordBreakTwoBottomUpDP(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		wordDict []string
		want     []string
	}{
		{
			name:     "Standard multiple results",
			s:        "catsanddog",
			wordDict: []string{"cat", "cats", "and", "sand", "dog"},
			want:     []string{"cat sand dog", "cats and dog"},
		},
		{
			name:     "Pineapple combinations",
			s:        "pineapplepenapple",
			wordDict: []string{"apple", "pen", "applepen", "pine", "pineapple"},
			want:     []string{"pine apple pen apple", "pine applepen apple", "pineapple pen apple"},
		},
		{
			name:     "No valid segmentation",
			s:        "catsandog",
			wordDict: []string{"cats", "dog", "sand", "and", "cat"},
			want:     []string{},
		},
		{
			name:     "Single character repetition",
			s:        "aaaaaaa",
			wordDict: []string{"a", "aa", "aaa"},
			// Will generate many valid combinations
			want: []string{
				"a a a a a a a", "a a a a a aa", "a a a a aa a", "a a a a aaa",
				"a a a aa a a", "a a a aa aa", "a a a aaa a", "a a aa a a a",
				"a a aa a aa", "a a aa aa a", "a a aa aaa", "a a aaa a a",
				"a a aaa aa", "a aa a a a a", "a aa a a aa", "a aa a aa a",
				"a aa a aaa", "a aa aa a a", "a aa aa aa", "a aa aaa a",
				"a aaa a a a", "a aaa a aa", "a aaa aa a", "a aaa aaa",
				"aa a a a a a", "aa a a a aa", "aa a a aa a", "aa a a aaa",
				"aa a aa a a", "aa a aa aa", "aa a aaa a", "aa aa a a a",
				"aa aa a aa", "aa aa aa a", "aa aa aaa", "aa aaa a a",
				"aa aaa aa", "aaa a a a a", "aaa a a aa", "aaa a aa a",
				"aaa a aaa", "aaa aa a a", "aaa aa aa", "aaa aaa a",
    		},
		},
		{
			name:     "Exact match single word",
			s:        "apple",
			wordDict: []string{"apple"},
			want:     []string{"apple"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wordBreakTwoBottomUpDP(tt.s, tt.wordDict)

			// Sort both slices to ensure order independence in validation
			sort.Strings(got)
			sort.Strings(tt.want)

			// Handle nil vs empty slice comparison gracefully
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("wordBreak() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsMatchDPR(t *testing.T) {
	tests := []struct {
		name    string
		s       string
		p       string
		want    bool
	}{
		{
			name: "Exact match",
			s:    "aa",
			p:    "aa",
			want: true,
		},
		{
			name: "Mismatch length",
			s:    "aa",
			p:    "a",
			want: false,
		},
		{
			name: "Star wildcard sequence matches zero repetitions",
			s:    "ab",
			p:    "a*ab",
			want: true,
		},
		{
			name: "Star wildcard matches multiple repetitions",
			s:    "aab",
			p:    "a*b",
			want: true,
		},
		{
			name: "Dot wildcard matches any single character",
			s:    "ab",
			p:    ".b",
			want: true,
		},
		{
			name: "Dot Star combination matches everything",
			s:    "abdfghijk",
			p:    ".*",
			want: true,
		},
		{
			name: "Complex nested wildcards",
			s:    "mississippi",
			p:    "mis*is*p*.",
			want: false,
		},
		{
			name: "Empty string and empty pattern match",
			s:    "",
			p:    "",
			want: true,
		},
		{
			name: "Empty string with optional pattern",
			s:    "",
			p:    "a*",
			want: true,
		},
	}

	// Test for Recursive brute force solution without memoization -- 
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isMatchR(tt.s, tt.p)
			if got != tt.want {
				t.Errorf("isMatchDPR(%q, %q) = %v; want %v", tt.s, tt.p, got, tt.want)
			}
		})
	}

	// Test for Recursive solution with memoization -- 
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isMatchDPR(tt.s, tt.p)
			if got != tt.want {
				t.Errorf("isMatchDPR(%q, %q) = %v; want %v", tt.s, tt.p, got, tt.want)
			}
		})
	}

	// Test for bottom up dynamic programming solution -- 
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isMatchDP(tt.s, tt.p)
			if got != tt.want {
				t.Errorf("isMatchDPR(%q, %q) = %v; want %v", tt.s, tt.p, got, tt.want)
			}
		})
	}
}

func TestUniquePathsWithObstacles(t *testing.T) {
	tests := []struct {
		name         string
		obstacleGrid [][]int
		expected     int
	}{
		{
			name: "Standard 3x3 Grid with One Obstacle",
			obstacleGrid: [][]int{
				{0, 0, 0},
				{0, 1, 0},
				{0, 0, 0},
			},
			expected: 2,
		},
		{
			name: "Small 2x2 Grid with One Obstacle",
			obstacleGrid: [][]int{
				{0, 1},
				{0, 0},
			},
			expected: 1,
		},
		{
			name: "Obstacle at the Start Position",
			obstacleGrid: [][]int{
				{1, 0},
				{0, 0},
			},
			expected: 0,
		},
		{
			name: "Obstacle at the End Position",
			obstacleGrid: [][]int{
				{0, 0},
				{0, 1},
			},
			expected: 0,
		},
		{
			name: "Completely Blocked Row",
			obstacleGrid: [][]int{
				{0, 0, 0},
				{1, 1, 1},
				{0, 0, 0},
			},
			expected: 0,
		},
		{
			name: "Single Cell Grid - No Obstacle",
			obstacleGrid: [][]int{
				{0},
			},
			expected: 1,
		},
		{
			name: "Single Cell Grid - With Obstacle",
			obstacleGrid: [][]int{
				{1},
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := uniquePathsWithObstaclesDP(tt.obstacleGrid)
			if actual != tt.expected {
				t.Errorf("uniquePathsWithObstacles() = %d; want %d", actual, tt.expected)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := uniquePathsWithObstaclesDPE(tt.obstacleGrid)
			if actual != tt.expected {
				t.Errorf("uniquePathsWithObstacles() = %d; want %d", actual, tt.expected)
			}
		})
	}
}

func TestMinCostClimbingStairs(t *testing.T) {
	tests := []struct {
		name     string
		cost     []int
		expected int
	}{
		{
			name:     "Standard short array",
			cost:     []int{10, 15, 20},
			expected: 15, // Start at 15, climb 2 steps to the top.
		},
		{
			name:     "Longer alternating sequence",
			cost:     []int{1, 100, 1, 1, 1, 100, 1, 1, 100, 1},
			expected: 6, // Step on all the 1s, skip the 100s.
		},
		{
			name:     "Flat costs",
			cost:     []int{0, 0, 0, 0},
			expected: 0,
		},
		{
			name:     "Strictly increasing costs",
			cost:     []int{1, 2, 3, 4, 5},
			expected: 6, // Pointers: index 0 (1) -> index 2 (3) -> index 4 (5 is skipped) = 1 + 3 + 2 = 6
		},
		{
			name:     "Strictly decreasing costs",
			cost:     []int{5, 4, 3, 2, 1},
			expected: 6,
		},
		{
			name:     "Minimum constraints (2 steps)",
			cost:     []int{10, 20},
			expected: 10, // Start at 10, jump straight to the top.
		},
		{
			name:     "Empty array safety check",
			cost:     []int{},
			expected: 0,
		},
		{
			name:     "Single step safety check",
			cost:     []int{5},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := minCostClimbingStairs(tt.cost)
			if actual != tt.expected {
				t.Errorf("minCostClimbingStairs(%v) = %d; want %d", tt.cost, actual, tt.expected)
			}
		})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := minCostR(tt.cost)
			if actual != tt.expected {
				t.Errorf("minCostClimbingStairs(%v) = %d; want %d", tt.cost, actual, tt.expected)
			}
		})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := minCostR2(tt.cost)
			if actual != tt.expected {
				t.Errorf("minCostClimbingStairs(%v) = %d; want %d", tt.cost, actual, tt.expected)
			}
		})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := minCostI(tt.cost)
			if actual != tt.expected {
				t.Errorf("minCostClimbingStairs(%v) = %d; want %d", tt.cost, actual, tt.expected)
			}
		})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := minCostI2(tt.cost)
			if actual != tt.expected {
				t.Errorf("minCostClimbingStairs(%v) = %d; want %d", tt.cost, actual, tt.expected)
			}
		})
	}
}

func TestCanCrossUsing2DArray(t *testing.T) {
	tests := []struct {
		name     string
		stones   []int
		expected bool
	}{
		{
			name:     "Standard reachable path (LeetCode Example 1)",
			stones:   []int{0, 1, 3, 5, 6, 8, 12, 17},
			expected: true,
		},
		{
			name:     "Gap too wide near the end (LeetCode Example 2)",
			stones:   []int{0, 1, 2, 3, 4, 8, 9, 11},
			expected: false,
		},
		{
			name:     "Minimum stones - reachable",
			stones:   []int{0, 1},
			expected: true,
		},
		{
			name:     "Minimum stones - first jump must be 1 (unreachable)",
			stones:   []int{0, 2},
			expected: false,
		},
		{
			name:     "Step down jump size (k - 1) required",
			stones:   []int{0, 1, 3, 6, 10, 13, 15, 16},
			expected: true,
		},
		{
			name:     "Requires skipping intermediate stones",
			stones:   []int{0, 1, 2, 3, 6, 10, 15},
			expected: true,
		},
		{
			name:     "Large stone positions within valid jump progression",
			stones:   []int{0, 1, 3, 6, 10, 15, 21, 28, 36, 45},
			expected: true,
		},
		{
			name:     "Unreachable due to 0-unit jump restriction",
			stones:   []int{0, 1, 1},
			expected: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := canCrossUsing2DArrayO(tc.stones)
			//got := canCrossUsingHashTable(tc.stones)
			if got != tc.expected {
				t.Errorf("canCrossUsing2DArray(%v) = %v; want %v", tc.stones, got, tc.expected)
			}
		})
	}
}

func TestMinCut(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name:     "Standard example",
			input:    "aab",
			expected: 1, // ["aa", "b"]
		},
		{
			name:     "Single character",
			input:    "a",
			expected: 0, // ["a"]
		},
		{
			name:     "Two different characters",
			input:    "ab",
			expected: 1, // ["a", "b"]
		},
		{
			name:     "Already a palindrome (odd length)",
			input:    "racecar",
			expected: 0, // ["racecar"]
		},
		{
			name:     "Already a palindrome (even length)",
			input:    "abba",
			expected: 0, // ["abba"]
		},
		{
			name:     "All unique characters (worst case)",
			input:    "abcd",
			expected: 3, // ["a", "b", "c", "d"]
		},
		{
			name:     "Multiple overlapping palindromes",
			input:    "abacaba",
			expected: 0, // ["abacaba"]
		},
		{
			name:     "Complex split",
			input:    "cdd",
			expected: 1, // ["c", "dd"]
		},
		{
			name:     "Longer mixed string",
			input:    "aabbc",
			expected: 2, // ["aa", "bb", "c"]
		},
		{
			name:     "Another Longer mixed string",
			input:    "121338118",
			expected: 2, // ["aa", "bb", "c"]
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := minCutDPR(tc.input); got != tc.expected {
				t.Errorf("minCut(%q) = %d; want %d", tc.input, got, tc.expected)
			}
			if got := minCutDPI(tc.input); got != tc.expected {
				t.Errorf("minCutDPI(%q) = %d; want %d", tc.input, got, tc.expected)
			}
		})
	}
}


