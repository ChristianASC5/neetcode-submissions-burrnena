func groupAnagrams(strs []string) [][]string {
	groups := make(map[[26]int][]string)

	for _, str := range strs {

		var groupKey [26]int

		for _, r := range str {
			groupKey[r - 'a']++
		}

		groups[groupKey] = append(groups[groupKey], str)
	}

	allGroups := [][]string{}

	for _, members := range groups {

		sublist := []string{}

		for _, member := range members {
			sublist = append(sublist, member)
		}

		allGroups = append(allGroups, sublist)
	}

	return allGroups
}
