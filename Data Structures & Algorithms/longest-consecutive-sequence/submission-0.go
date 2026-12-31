func longestConsecutive(nums []int) int {
	numSet := make(map[int]bool, len(nums))
	
	for _, n := range nums {
		numSet[n] = true
	}

	longest := 0
	for n := range numSet {
		if numSet[n - 1] {
			continue
		}
		length := 1
		for numSet[n+length]{
			length++
		}
		longest = max(longest, length)
	} 
	return longest
}
