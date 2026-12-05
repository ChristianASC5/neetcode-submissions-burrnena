func twoSum(nums []int, target int) []int {
	seen := make(map[int]int)

    for j, num := range nums {
		compliment := target - num

		i, ok := seen[compliment]

		if ok {
			return []int{i, j}
		}

		seen[num] = j
	}

	return []int{}
}
