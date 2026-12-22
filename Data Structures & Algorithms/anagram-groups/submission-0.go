func groupAnagrams(strs []string) [][]string {

	group := make(map[[26]int][]string)

	for _, str:= range strs {
		var count [26]int

		for _, letter := range str {
			count[letter-'a']++
		}

		group[count] = append(group[count], str)
	}

	var result [][]string

	for _, groups := range group{
		result = append(result, groups)
	}

	return result
}
