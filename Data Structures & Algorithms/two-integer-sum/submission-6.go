func twoSum(nums []int, target int) []int {
    sumNum := make(map[int]int)

	for i, num := range nums {
		diff := target - num
		j, ok := sumNum[diff]
		if ok && i != j {
			return []int{j, i}
		}
		sumNum[num] = i
	}
	return []int{}
}
