func groupAnagrams(strs []string) [][]string {
	res := make(map[[26]int][]string)
	
	for _, lis := range(strs){
		var count [26]int
		for _, ch := range(lis){
			count[ch - 'a']++
		}
		res[count] = append(res[count], lis)
	}

	var result [][]string
	for _, group := range res {
		result = append(result, group)
	}
	return result
}


