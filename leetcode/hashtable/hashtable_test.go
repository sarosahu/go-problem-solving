package hashtable

import (
	"fmt"
	"reflect"
	"testing"
)

func TestLengthOfLongestSubstring(t *testing.T) {
    got := LengthOfLongestSubstring("abcdeca")
	fmt.Println("got : ", got)
    want := 5
    if !reflect.DeepEqual(got, want) {
        t.Errorf("got %v, want %v", got, want)
    }
}

func TestLongestConsecutiveSeq(t *testing.T) {
    got := LongestConsecutive([]int{0,3,7,2,5,8,4,6,0,1})
	fmt.Println("got : ", got)
    want := 9
    if !reflect.DeepEqual(got, want) {
        t.Errorf("got %v, want %v", got, want)
    }
}

func TestMinimumRounds(t *testing.T) {
	tests := []struct {
		name     string
		tasks    []int
		expected int
	}{
		{
			name:     "Standard mixed tasks",
			tasks:    []int{2, 2, 3, 3, 2, 4, 4, 4, 4, 4},
			expected: 4, // Three 2s (1) + two 3s (1) + five 4s (2) = 4 rounds
		},
		{
			name:     "Impossible single task",
			tasks:    []int{2, 3, 3},
			expected: -1, // Only one 2 cannot be completed
		},
		{
			name:     "Remainder 1 case (count of 4 and 7)",
			tasks:    []int{1, 1, 1, 1, 5, 5, 5, 5, 5, 5, 5},
			expected: 5, // Four 1s (2+2 = 2 rounds) + seven 5s (3+2+2 = 3 rounds) = 5 rounds
		},
		{
			name:     "Exact multiples of 3",
			tasks:    []int{8, 8, 8, 9, 9, 9, 9, 9, 9},
			expected: 3, // Three 8s (1 round) + six 9s (2 rounds) = 3 rounds
		},
		{
			name:     "Single element array",
			tasks:    []int{10},
			expected: -1,
		},
		{
			name:     "All identical tasks (pair)",
			tasks:    []int{7, 7},
			expected: 1,
		},
		{
			name:     "Empty slice safety check",
			tasks:    []int{},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := minimumRounds(tt.tasks)
			if actual != tt.expected {
				t.Errorf("minimumRounds(%v) = %d; want %d", tt.tasks, actual, tt.expected)
			}
		})
	}
}
