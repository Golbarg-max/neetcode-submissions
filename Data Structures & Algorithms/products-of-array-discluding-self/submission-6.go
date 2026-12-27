func productExceptSelf(nums []int) []int {
	res := make([]int, len(nums))

	prod := 1
	zeroCount := 0
	for i := 0; i < len(nums); i++ {
		if nums[i] == 0 {
			zeroCount++
		}else{
			prod *= nums[i]
		}
	}

	if zeroCount > 1 {
        return res
    }
	
	for i, num := range nums {
		if zeroCount == 0 {
			res[i] = prod/num
		}else{
			if nums[i] == 0 {
				res[i] = prod
			}else{
				res[i] = 0
			}
		}
	}	
	return res
}