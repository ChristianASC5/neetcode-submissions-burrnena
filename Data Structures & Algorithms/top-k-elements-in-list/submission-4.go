func topKFrequent(nums []int, k int) []int {
	counts := make(map[int]int)

	for _, num := range nums {
		counts[num]++
	}

	countBuckets := make([][]int, len(nums)+1)

	for num, count := range counts {
		countBuckets[count] = append(countBuckets[count], num)
	}

	output := make([]int, 0, k)

	for i := len(countBuckets) - 1; i > 0; i-- {

		for _, num := range countBuckets[i] {

			output = append(output, num)

			if len(output) == k {
				return output
			}
		}
	}

	return []int{}
}
