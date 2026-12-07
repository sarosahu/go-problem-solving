package array

func longestConsecutive(nums []int) int {
	numSet := make(map[int]bool, len(nums))
	for _, num := range nums {
		numSet[num] = true
	}

	maxCount := 0
	for num := range numSet {
		if !numSet[num-1] {
			currNum := num
			for numSet[currNum+1] {
				currNum++
			}
			// Calculate length using the difference instead of a counter variable
			maxCount = max(maxCount, currNum-num+1)
		}
	}

	return maxCount
}
