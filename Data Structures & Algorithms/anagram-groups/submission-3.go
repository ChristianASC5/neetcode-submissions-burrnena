func groupAnagrams(strs []string) [][]string {
	groups := make(map[[26]int][]string)

	for _, str := range strs {

		var groupKey [26]int

		for _, r := range str {
			groupKey[r - 'a']++
		}

		groups[groupKey] = append(groups[groupKey], str)
	}

	output := [][]string{}

	for _, group := range groups {

		output = append(output, group)
	}

	return output
}
